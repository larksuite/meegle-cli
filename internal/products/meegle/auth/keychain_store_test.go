// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package auth

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestDefaultTokenStoreFactory_ReturnsFallbackStore guards the regression
// from issue #3: defaultTokenStoreFactory must not hand back a bare
// KeychainStore / SecretToolStore — sandboxed and headless environments need
// the FallbackStore wrapper so a Save that hits the OS-native store and
// fails can transparently land in the encrypted file store instead.
func TestDefaultTokenStoreFactory_ReturnsFallbackStore(t *testing.T) {
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
	default:
		t.Skipf("no native credential store wired up for %s", runtime.GOOS)
	}

	store := defaultTokenStoreFactory("test-fallback-wrapper")
	if _, ok := store.(*FallbackStore); !ok {
		t.Errorf("expected *FallbackStore on %s, got %T", runtime.GOOS, store)
	}
}

// runShExitOne shells out to `sh -c` so the returned err is a real
// *exec.ExitError populated by os/exec, including ExitError.Stderr — the
// thing isSecretToolLookupNotFound keys off of. Tests skip on platforms
// without sh.
func runShExitOne(t *testing.T, script string) ([]byte, error) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skipf("sh not available on %s: %v", runtime.GOOS, err)
	}
	return exec.Command("sh", "-c", script).Output()
}

// TestIsSecretToolLookupNotFound_EmptyStderrIsNotFound mirrors libsecret's
// `value == NULL && error == NULL` path: exit 1, no stdout, no stderr.
// FallbackStore must not flip its sticky-failure bit in this case.
func TestIsSecretToolLookupNotFound_EmptyStderrIsNotFound(t *testing.T) {
	out, err := runShExitOne(t, "exit 1")
	if !isSecretToolLookupNotFound(out, err) {
		t.Errorf("exit 1 with empty stdout/stderr should be classified as not-found, got out=%q err=%v", out, err)
	}
}

// TestIsSecretToolLookupNotFound_NonEmptyStderrIsRealError mirrors
// libsecret's `error != NULL` path (e.g. dbus unreachable): exit 1 with a
// diagnostic line on stderr. Must surface as a real error so FallbackStore
// switches to the file store.
func TestIsSecretToolLookupNotFound_NonEmptyStderrIsRealError(t *testing.T) {
	out, err := runShExitOne(t, "echo 'secret-tool: org.freedesktop.DBus.Error.ServiceUnknown' >&2; exit 1")
	if isSecretToolLookupNotFound(out, err) {
		t.Errorf("exit 1 with stderr should be a real error, got classified as not-found (out=%q)", out)
	}
}

// TestIsSecretToolLookupNotFound_NonExitErrorIsRealError covers the case
// where exec returns something that isn't *exec.ExitError at all (e.g.
// binary missing). Must not be silently treated as not-found.
func TestIsSecretToolLookupNotFound_NonExitErrorIsRealError(t *testing.T) {
	if isSecretToolLookupNotFound(nil, errors.New("exec: not started")) {
		t.Errorf("non-ExitError must not be classified as not-found")
	}
}

// fakeSecurity replaces the `security` binary with a shell script and returns
// the file that receives the arguments and the input of every call.
func fakeSecurity(t *testing.T, script string) string {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skipf("sh not available on %s: %v", runtime.GOOS, err)
	}
	log := filepath.Join(t.TempDir(), "calls")
	original := credentialCommandContext
	t.Cleanup(func() { credentialCommandContext = original })
	credentialCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		full := append([]string{"-c", script, name}, args...)
		cmd := exec.CommandContext(ctx, "sh", full...)
		cmd.Env = append(os.Environ(), "CALLS="+log)
		return cmd
	}
	return log
}

func TestKeychainStoreSave_SendsCommandThroughStdin(t *testing.T) {
	log := fakeSecurity(t, `printf 'args: %s\n' "$*" >"$CALLS"; cat >>"$CALLS"`)
	if err := NewKeychainStore(`team "a"\b`).Save(&TokenData{AccessToken: "secret-token"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "args: -i\n" +
		`add-generic-password -s "meegle-cli" -a "team \"a\"\\b" -w "{\"access_token\":\"secret-token\"}" -U` + "\n"
	if string(got) != want {
		t.Errorf("security call:\n%s\nwant:\n%s", got, want)
	}
}

func TestKeychainStoreSave_TimesOutIntoFallback(t *testing.T) {
	fakeSecurity(t, `exec sleep 30`)
	originalTimeout := keychainTimeout
	keychainTimeout = 200 * time.Millisecond
	t.Cleanup(func() { keychainTimeout = originalTimeout })

	fallback := &fakeStore{}
	start := time.Now()
	if err := NewFallbackStore(NewKeychainStore("default"), fallback).Save(&TokenData{AccessToken: "a"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Save took %v, want it to stop at the timeout", elapsed)
	}
	if fallback.saved == nil || fallback.saved.AccessToken != "a" {
		t.Errorf("fallback data = %+v, want the saved credentials", fallback.saved)
	}
}

func TestKeychainStoreSave_TooLongDropsOlderItem(t *testing.T) {
	log := fakeSecurity(t, `printf '%s\n' "$*" >>"$CALLS"`)
	if err := NewKeychainStore("default").Save(&TokenData{AccessToken: strings.Repeat("x", maxSecurityCommandLen)}); err == nil {
		t.Fatal("Save succeeded, want an error so the file store is used")
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if want := "delete-generic-password -s meegle-cli -a default\n"; string(got) != want {
		t.Errorf("security calls:\n%s\nwant:\n%s", got, want)
	}
}

func TestAddPasswordCommand_RefusesInputThatIsNotOneCommand(t *testing.T) {
	for name, tc := range map[string]struct{ account, secret string }{
		"line break in account": {"a\nhelp", "{}"},
		"NUL in account":        {"a\x00b", "{}"},
		"too long":              {"default", strings.Repeat("x", maxSecurityCommandLen)},
	} {
		if command, err := addPasswordCommand(tc.account, tc.secret); err == nil {
			t.Errorf("%s: got %d byte command, want an error", name, len(command))
		}
	}
	overhead, err := addPasswordCommand("default", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := addPasswordCommand("default", strings.Repeat("x", maxSecurityCommandLen-len(overhead))); err != nil {
		t.Errorf("command of exactly the maximum length: %v", err)
	}
}
