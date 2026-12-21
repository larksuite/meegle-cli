// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package httptransport

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRoutingRejectsInvalidConfig(t *testing.T) {
	for _, headers := range []map[string]string{
		{"Bad Name": "demo"},
		{"X-Route": "bad\r\nvalue"},
		{"aUtHoRiZaTiOn": "demo"},
		{"cOoKiE": "demo"},
		{"x-session-key": "demo"},
		{"X-Route": "one", "x-route": "two"},
	} {
		_, err := NewRouting(headers, []string{"https://service.example"}, "X-Session-Key")
		if err == nil {
			t.Errorf("accepted invalid headers: %v", headers)
		}
	}
	for _, target := range []string{"http://service.example", "https://", "https://user@service.example"} {
		if _, err := NewRouting(map[string]string{"X-Route": "demo"}, []string{target}); err == nil {
			t.Errorf("accepted invalid destination: %q", target)
		}
	}
	if got := (Routing{}).WrapClient(http.DefaultClient); got != http.DefaultClient {
		t.Fatal("an empty policy should reuse the client as-is")
	}
}

func TestRoutingClientTargetsAndRedirects(t *testing.T) {
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get("X-Route")+"|"+r.Header.Get("X-Legacy"))
	})
	outside := httptest.NewTLSServer(echo)
	t.Cleanup(outside.Close)
	secondAllowed := httptest.NewTLSServer(echo)
	t.Cleanup(secondAllowed.Close)
	plain := httptest.NewServer(echo)
	t.Cleanup(plain.Close)

	mux := http.NewServeMux()
	mux.Handle("/", echo)
	mux.HandleFunc("/same", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/final", http.StatusFound)
	})
	mux.HandleFunc("/cross", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, secondAllowed.URL, http.StatusFound)
	})
	mux.HandleFunc("/downgrade", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	})
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	headers := map[string]string{"x-route": "preview"}
	routing, err := NewRouting(headers, []string{server.URL, secondAllowed.URL})
	if err != nil {
		t.Fatal(err)
	}
	headers["x-route"] = "mutated"

	base := server.Client()
	base.Timeout = 2 * time.Second
	base.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Path == "/stop" {
			return http.ErrUseLastResponse
		}
		return nil
	}
	mux.HandleFunc("/stay", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/stop", http.StatusFound)
	})
	client := routing.WrapClient(base)
	if client.Timeout != base.Timeout || client.Jar != base.Jar {
		t.Fatal("wrapping changed the client timeout or cookie jar")
	}
	t.Cleanup(client.CloseIdleConnections)

	for _, tc := range []struct {
		name, url, host, explicit, want string
	}{
		{name: "direct", url: server.URL, want: "preview|legacy"},
		{name: "same origin", url: server.URL + "/same", want: "preview|legacy"},
		{name: "cross origin", url: server.URL + "/cross", want: "|legacy"},
		{name: "second allowed origin", url: secondAllowed.URL, want: "preview|legacy"},
		{name: "different HTTPS port", url: outside.URL, want: "|legacy"},
		{name: "HTTP direct", url: plain.URL, want: "|legacy"},
		{name: "HTTPS downgrade", url: server.URL + "/downgrade", want: "|legacy"},
		{name: "virtual host override", url: server.URL, host: "other.example", want: "|legacy"},
		{name: "explicit header", url: server.URL, explicit: "caller", want: "caller|legacy"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req, err := http.NewRequest(http.MethodGet, tc.url, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tc.host
			req.Header.Set("X-Legacy", "legacy")
			if tc.explicit != "" {
				req.Header.Set("X-Route", tc.explicit)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil || string(body) != tc.want {
				t.Fatalf("observed %q, err %v; want %q", body, err, tc.want)
			}
			if req.Header.Get("X-Route") != tc.explicit {
				t.Fatal("routing mutated the caller's headers")
			}
		})
	}
	resp, err := client.Get(server.URL + "/stay")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("existing redirect policy changed: status %d", resp.StatusCode)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request error = %v", err)
	}
}

func TestRoutingFingerprintUsesEffectiveHeaders(t *testing.T) {
	headers := map[string]string{"X-Route": "preview-a"}
	a, err := NewRouting(headers, []string{"https://service.example"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewRouting(map[string]string{"x-route": " preview-b "}, []string{"https://service.example:443"})
	if err != nil {
		t.Fatal(err)
	}
	target := "https://SERVICE.example/commands"
	first, second := a.Fingerprint(target, nil), b.Fingerprint(target, nil)
	if first == "" || second == "" || first == second || strings.Contains(first, "preview") {
		t.Fatalf("unexpected fingerprints: %q, %q", first, second)
	}
	explicit := http.Header{"X-Route": {"preview-b"}}
	if got := a.Fingerprint(target, explicit); got != second {
		t.Fatalf("fingerprint for equivalent effective header = %q, want %q", got, second)
	}
	if got := a.Fingerprint("https://other.example", nil); got != "" {
		t.Fatalf("fingerprint for unrelated origin = %q", got)
	}
}
