// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const serviceName = "meegle-cli"

var credentialCommandContext = exec.CommandContext

// errSecItemNotFound is the macOS Security framework's exit code for
// `security find-generic-password` when the item is not present. We treat it
// as a normal "no token stored yet" signal and surface it to the caller as
// (nil, nil); other exit codes (sandboxed environment, locked keychain, etc.)
// are returned as real errors so FallbackStore can switch to the file store.
const errSecItemNotFound = 44

// maxSecurityCommandLen is the longest line, with its line break, that
// `security -i` reads as one command: its 4096-byte buffer holds a final NUL.
const maxSecurityCommandLen = 4095

var keychainTimeout = 30 * time.Second

type KeychainStore struct{ account string }

func NewKeychainStore(profile string) *KeychainStore {
	return &KeychainStore{account: profile}
}

func (s *KeychainStore) Load() (*TokenData, error) {
	return s.LoadContext(context.Background())
}

func (s *KeychainStore) LoadContext(ctx context.Context) (*TokenData, error) {
	out, err := credentialCommandContext(ctx, "security", "find-generic-password", "-s", serviceName, "-a", s.account, "-w").Output()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == errSecItemNotFound {
			return nil, nil
		}
		return nil, err
	}
	var data TokenData
	if err := json.Unmarshal(out, &data); err != nil {
		return nil, nil
	}
	return &data, nil
}

func (s *KeychainStore) Save(data *TokenData) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	command, err := addPasswordCommand(s.account, string(b))
	if err != nil {
		// The caller falls back to the file store. Drop any older item, or the
		// next Load would find it here first and return outdated credentials.
		_ = s.Clear()
		return err
	}
	// `security` waits on a dialog, without a time limit, when the keychain is
	// missing or locked. Give up so FallbackStore can use the file store.
	ctx, cancel := context.WithTimeout(context.Background(), keychainTimeout)
	defer cancel()
	cmd := credentialCommandContext(ctx, "security", "-i")
	cmd.Stdin = strings.NewReader(command)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("save to keychain: %w", ctx.Err())
		}
		return err
	}
	return nil
}

// addPasswordCommand builds the one-line `security -i` command that stores
// secret. -U updates an existing item atomically, so do not delete it first: a
// concurrent reader must never observe a temporary "no credentials" gap.
//
// `security -i` splits its input into lines, and a line over its buffer size
// into several commands, so anything that would not stay one command is refused.
func addPasswordCommand(account, secret string) (string, error) {
	command := fmt.Sprintf("add-generic-password -s %s -a %s -w %s -U\n",
		quoteSecurityArg(serviceName), quoteSecurityArg(account), quoteSecurityArg(secret))
	if strings.ContainsAny(account+secret, "\n\r\x00") {
		return "", errors.New("save to keychain: line breaks are not supported")
	}
	if len(command) > maxSecurityCommandLen {
		return "", errors.New("save to keychain: credentials are too long")
	}
	return command, nil
}

func quoteSecurityArg(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}

func (s *KeychainStore) Clear() error {
	ctx, cancel := context.WithTimeout(context.Background(), keychainTimeout)
	defer cancel()
	_ = credentialCommandContext(ctx, "security", "delete-generic-password", "-s", serviceName, "-a", s.account).Run()
	return nil
}

type SecretToolStore struct{ account string }

func NewSecretToolStore(profile string) *SecretToolStore {
	return &SecretToolStore{account: profile}
}

func (s *SecretToolStore) Load() (*TokenData, error) {
	return s.LoadContext(context.Background())
}

func (s *SecretToolStore) LoadContext(ctx context.Context) (*TokenData, error) {
	command := credentialCommandContext(ctx, "secret-tool", "lookup", "service", serviceName, "account", s.account)
	var stderr strings.Builder
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if isSecretToolLookupNotFoundWithStderr(out, []byte(stderr.String()), err) {
			return nil, nil
		}
		return nil, err
	}
	var data TokenData
	if err := json.Unmarshal(out, &data); err != nil {
		return nil, nil
	}
	return &data, nil
}

// isSecretToolLookupNotFound reports whether the result of
// `secret-tool lookup` should be treated as "item absent from keyring"
// rather than a real failure. libsecret's tool exits 1 in *both* cases:
// the `value == NULL && error == NULL` path (item not present) writes
// nothing to either stream, while genuine failures (no dbus session,
// org.freedesktop.secrets unavailable, locked keyring, etc.) always
// write a diagnostic line to stderr first. Distinguishing on empty
// stderr keeps FallbackStore's sticky-failure bit from flipping on the
// very first Load of a fresh user, when the keyring is reachable but
// has no meegle-cli entry yet.
func isSecretToolLookupNotFound(out []byte, err error) bool {
	return isSecretToolLookupNotFoundWithStderr(out, nil, err)
}

func isSecretToolLookupNotFoundWithStderr(out, stderr []byte, err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	return exitErr.ExitCode() == 1 && len(out) == 0 && len(stderr) == 0 && len(exitErr.Stderr) == 0
}

func (s *SecretToolStore) Save(data *TokenData) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	cmd := exec.Command("secret-tool", "store", "--label=meegle-cli", "service", serviceName, "account", s.account)
	cmd.Stdin = strings.NewReader(string(b))
	return cmd.Run()
}

func (s *SecretToolStore) Clear() error {
	_ = exec.Command("secret-tool", "clear", "service", serviceName, "account", s.account).Run()
	return nil
}
