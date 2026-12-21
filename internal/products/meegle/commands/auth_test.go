// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package commands

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	meegle "github.com/larksuite/meegle-cli/internal/products/meegle"
	"github.com/larksuite/meegle-cli/internal/products/meegle/auth"
	meerrors "github.com/larksuite/meegle-cli/internal/products/meegle/errors"
	"github.com/larksuite/meegle-cli/internal/products/meegle/mcpclient"
)

// jsonRPCEnvelope is a minimal local mirror of the unexported envelope inside
// the mcpclient package — duplicated here because the field set is small and
// stable, and we do not want to export internal RPC types just for tests.
type jsonRPCEnvelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
}

// listToolsHandler returns an HTTP handler that responds to tools/list with
// the canonical empty-tools envelope. Used by the "server accepts the token"
// case where we only care that the call returns nil error.
func listToolsHandler(t *testing.T) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req jsonRPCEnvelope
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		resp := jsonRPCEnvelope{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  json.RawMessage(`{"tools":[]}`),
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
}

// TestVerifyMCPClient_TokenValid pins that a 200 from tools/list resolves to
// the empty success reason — the only state that yields authenticated:true.
func TestVerifyMCPClient_TokenValid(t *testing.T) {
	server := httptest.NewServer(listToolsHandler(t))
	defer server.Close()

	client := mcpclient.New(server.URL)
	if reason := verifyMCPClient(context.Background(), client); reason != "" {
		t.Errorf("expected empty reason on 200, got %q", reason)
	}
}

// TestVerifyMCPClient_TokenRejected pins that a 401 maps to the
// token-rejected reason — exit code 1 territory, user needs auth login.
func TestVerifyMCPClient_TokenRejected(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := mcpclient.New(server.URL)
	reason := verifyMCPClient(context.Background(), client)
	if reason != statusReasonTokenRejected {
		t.Errorf("expected %q, got %q", statusReasonTokenRejected, reason)
	}
}

// TestVerifyMCPClient_TokenRejectedAfterRefreshFailure pins the store-token
// path: mcpclient refreshes after 401, then returns AUTH_EXPIRED when refresh
// fails. auth status must still classify that as exit-code-1 auth rejection,
// not retryable server-unreachable.
func TestVerifyMCPClient_TokenRejectedAfterRefreshFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := mcpclient.New(server.URL, mcpclient.WithRefreshFunc(func() error {
		return stderrors.New("refresh failed")
	}))
	reason := verifyMCPClient(context.Background(), client)
	if reason != statusReasonTokenRejected {
		t.Errorf("expected %q, got %q", statusReasonTokenRejected, reason)
	}
}

// TestVerifyMCPClient_ServerUnreachable_5xx pins that a 5xx (server up but
// failing) maps to the retryable "server unreachable" reason — exit code 2
// territory, cron should retry rather than re-login.
func TestVerifyMCPClient_ServerUnreachable_5xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := mcpclient.New(server.URL)
	reason := verifyMCPClient(context.Background(), client)
	if !strings.HasPrefix(reason, statusReasonServerUnreachable) {
		t.Errorf("expected reason to start with %q, got %q", statusReasonServerUnreachable, reason)
	}
}

// TestVerifyMCPClient_ServerUnreachable_ConnRefused pins that a dead host
// (no listener) still resolves to the retryable category, not the rejected
// category — connection refused is a network-layer signal, not an auth one.
func TestVerifyMCPClient_ServerUnreachable_ConnRefused(t *testing.T) {
	server := httptest.NewServer(listToolsHandler(t))
	url := server.URL
	server.Close() // shut down before the request to provoke connection refused

	client := mcpclient.New(url)
	reason := verifyMCPClient(context.Background(), client)
	if !strings.HasPrefix(reason, statusReasonServerUnreachable) {
		t.Errorf("expected reason to start with %q, got %q", statusReasonServerUnreachable, reason)
	}
	if reason == statusReasonTokenRejected {
		t.Errorf("network failure must not be misclassified as token rejection")
	}
}

// TestStatusExitCode covers the full reason → exit code mapping in one
// place. The map is small enough that table-driven is overkill in size but
// captures the contract cleanly for future reviewers.
func TestStatusExitCode(t *testing.T) {
	cases := []struct {
		name string
		r    StatusResult
		want int
	}{
		{"authenticated", StatusResult{Authenticated: true}, 0},
		{"no local token", StatusResult{Reason: statusReasonNoLocalToken}, 1},
		{"token rejected", StatusResult{Reason: statusReasonTokenRejected}, 1},
		{"server unreachable", StatusResult{Reason: statusReasonServerUnreachable + ": dial tcp: connection refused"}, 2},
		{"server unreachable 5xx", StatusResult{Reason: statusReasonServerUnreachable + ": server returned error (500)"}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := statusExitCode(&tc.r); got != tc.want {
				t.Errorf("statusExitCode(%+v) = %d, want %d", tc.r, got, tc.want)
			}
		})
	}
}

func TestBuildStatusResult_ReusesCLIIdentitySnapshot(t *testing.T) {
	want := meegle.ResolvedIdentity{
		Host: "snapshot.example.com", Token: "snapshot-token", Source: meegle.SourceExtension,
	}
	ctx := meegle.WithCLIIdentity(context.Background(), want)
	verifyCalls := 0
	result, err := buildStatusResult(ctx, "profile-that-does-not-need-loading", func(_ context.Context, got meegle.ResolvedIdentity) string {
		verifyCalls++
		if got.Token != want.Token || got.Host != want.Host {
			t.Fatalf("verifier identity = %+v, want startup snapshot %+v", got, want)
		}
		return ""
	})
	if err != nil {
		t.Fatalf("buildStatusResult() error = %v", err)
	}
	if verifyCalls != 1 || !result.Authenticated {
		t.Fatalf("verifyCalls = %d, result = %+v", verifyCalls, result)
	}
}

// TestAutoDeviceCodeReason pins the headless/SSH fallback matrix for the
// default interactive login: display-less Linux and SSH sessions on
// Linux/macOS fall back to Device Code, graphical local desktops and
// Windows keep the browser flow.
func TestAutoDeviceCodeReason(t *testing.T) {
	cases := []struct {
		name   string
		goos   string
		env    map[string]string
		reason bool
	}{
		{
			name:   "linux without display",
			goos:   "linux",
			env:    map[string]string{},
			reason: true,
		},
		{
			name: "linux with DISPLAY",
			goos: "linux",
			env:  map[string]string{"DISPLAY": ":0"},
		},
		{
			name: "linux with WAYLAND_DISPLAY",
			goos: "linux",
			env:  map[string]string{"WAYLAND_DISPLAY": "wayland-0"},
		},
		{
			name:   "linux over ssh with display",
			goos:   "linux",
			env:    map[string]string{"DISPLAY": ":10", "SSH_CONNECTION": "1.2.3.4 1 5.6.7.8 22"},
			reason: true,
		},
		{
			name:   "macos over ssh",
			goos:   "darwin",
			env:    map[string]string{"SSH_TTY": "/dev/ttys001"},
			reason: true,
		},
		{
			name: "macos local",
			goos: "darwin",
			env:  map[string]string{},
		},
		{
			name: "windows remote desktop",
			goos: "windows",
			env:  map[string]string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			getenv := func(k string) string { return tc.env[k] }
			got := autoDeviceCodeReason(tc.goos, getenv)
			if tc.reason && got == "" {
				t.Errorf("autoDeviceCodeReason(%s, %v) = \"\", want a fallback reason", tc.goos, tc.env)
			}
			if !tc.reason && got != "" {
				t.Errorf("autoDeviceCodeReason(%s, %v) = %q, want empty (browser flow)", tc.goos, tc.env, got)
			}
		})
	}
}

// TestRunInteractiveLogin_NoTTYKeepsBrowserRejection pins that the headless
// fallback never weakens the pre-existing guard: without a TTY the default
// flow still refuses with INTERACTIVE_BROWSER_REQUIRED before any browser or
// device flow is attempted.
func TestRunInteractiveLogin_NoTTYKeepsBrowserRejection(t *testing.T) {
	const childEnv = "MEEGLE_TEST_NO_TTY_LOGIN"
	if os.Getenv(childEnv) != "1" {
		child := exec.Command(os.Args[0], "-test.run=^TestRunInteractiveLogin_NoTTYKeepsBrowserRejection$")
		child.Env = append(os.Environ(), childEnv+"=1", "HOME="+t.TempDir(),
			"PATH="+t.TempDir(), "MEEGLE_TELEMETRY=disabled", "SSH_CONNECTION=1.2.3.4 1 5.6.7.8 22")
		if output, err := child.CombinedOutput(); err != nil {
			t.Fatalf("isolated non-TTY login test: %v\n%s", err, output)
		}
		return
	}
	ctx := auth.WithHTTPClient(context.Background(), &http.Client{Transport: loginRoundTripper(func(*http.Request) (*http.Response, error) {
		return nil, stderrors.New("unexpected auth request without TTY")
	})})
	err := runInteractiveLogin(ctx, "profile", "", meegleConfig{Host: "example.com"}, nil, false)
	if err == nil {
		t.Fatal("runInteractiveLogin without TTY must fail, got nil")
	}
	var clientErr *meerrors.MeegleError
	if !stderrors.As(err, &clientErr) || clientErr.Code != "INTERACTIVE_BROWSER_REQUIRED" {
		t.Fatalf("error = %v, want INTERACTIVE_BROWSER_REQUIRED MeegleError", err)
	}
}

type loginRoundTripper func(*http.Request) (*http.Response, error)

func (f loginRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Exercise the login entry with a real TTY and a scoped transport. Probes stop
// before browser launch or token storage, so no host credentials are accessed.
func TestRunInteractiveLogin_DeviceCodeSelection(t *testing.T) {
	const childEnv = "MEEGLE_TEST_LOGIN_SCENARIO"
	if scenario := os.Getenv(childEnv); scenario != "" {
		testDeviceCodeSelection(t, scenario)
		return
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("automatic Device Code selection applies to Linux and macOS")
	}
	script, err := exec.LookPath("script")
	if err != nil {
		t.Fatal("PTY test requires script:", err)
	}
	for _, scenario := range []string{"automatic unsupported", "explicit unsupported", "device request failure"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			args := []string{"-q", "/dev/null", os.Args[0], "-test.run=^TestRunInteractiveLogin_DeviceCodeSelection$"}
			if runtime.GOOS == "linux" {
				command := "'" + strings.ReplaceAll(os.Args[0], "'", "'\"'\"'") + "' -test.run=^TestRunInteractiveLogin_DeviceCodeSelection$"
				args = []string{"-q", "-e", "-c", command, "/dev/null"}
			}
			child := exec.CommandContext(ctx, script, args...)
			child.Env = append(os.Environ(), childEnv+"="+scenario, "HOME="+t.TempDir(),
				"MEEGLE_TELEMETRY=disabled", "SSH_CONNECTION=1.2.3.4 1 5.6.7.8 22", "DISPLAY=:0")
			if output, err := child.CombinedOutput(); err != nil {
				t.Fatalf("TTY login probe: %v\n%s", err, output)
			}
		})
	}
}

func testDeviceCodeSelection(t *testing.T, scenario string) {
	t.Helper()
	browserReached := stderrors.New("browser registration reached")
	deviceFailed := stderrors.New("device request failed")
	var paths []string
	client := &http.Client{Transport: loginRoundTripper(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("X-Test-Route") != "route" {
			t.Fatal("login request lost profile headers")
		}
		body := `{"client_id":"fixture-client"}`
		switch r.URL.Path {
		case "/.well-known/oauth-authorization-server":
			meta := map[string]string{"issuer": "https://example.com", "authorization_endpoint": "https://example.com/authorize",
				"token_endpoint": "https://example.com/token", "registration_endpoint": "https://example.com/register"}
			if scenario == "device request failure" {
				meta["device_authorization_endpoint"] = "https://example.com/device"
			}
			encoded, err := json.Marshal(meta)
			if err != nil {
				t.Fatal(err)
			}
			body = string(encoded)
		case "/register":
			var registration struct {
				RedirectURIs []string `json:"redirect_uris"`
			}
			if err := json.NewDecoder(r.Body).Decode(&registration); err != nil {
				t.Fatal(err)
			}
			if len(registration.RedirectURIs) > 0 {
				return nil, browserReached
			}
		case "/device":
			return nil, deviceFailed
		default:
			t.Fatalf("unexpected auth request: %s", r.URL)
		}
		recorder := httptest.NewRecorder()
		_, _ = recorder.WriteString(body)
		return recorder.Result(), nil
	})}
	ctx := auth.WithHTTPClient(context.Background(), client)
	err := runInteractiveLogin(ctx, "profile", "", meegleConfig{Host: "example.com"}, http.Header{"X-Test-Route": {"route"}}, scenario == "explicit unsupported")
	wantPaths := "/.well-known/oauth-authorization-server"
	switch scenario {
	case "automatic unsupported":
		if !stderrors.Is(err, browserReached) {
			t.Fatalf("error = %v, want browser registration probe", err)
		}
		wantPaths += ",/.well-known/oauth-authorization-server,/register"
	case "explicit unsupported":
		var loginErr *meerrors.MeegleError
		if !stderrors.As(err, &loginErr) || loginErr.Code != "DEVICE_FLOW_UNSUPPORTED" {
			t.Fatalf("error = %v, want DEVICE_FLOW_UNSUPPORTED", err)
		}
	case "device request failure":
		if !stderrors.Is(err, deviceFailed) {
			t.Fatalf("error = %v, want device request failure", err)
		}
		wantPaths += ",/register,/device"
	}
	if got := strings.Join(paths, ","); got != wantPaths {
		t.Fatalf("auth requests = %s, want %s", got, wantPaths)
	}
}
