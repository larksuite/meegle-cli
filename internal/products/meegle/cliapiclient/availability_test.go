// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package cliapiclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	meerrors "github.com/larksuite/meegle-cli/internal/products/meegle/errors"
)

func TestClientConfigPreservesUnavailableReasonAndRefreshesIdentity(t *testing.T) {
	token := "expired"
	requests, refreshes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.RequestURI() != configPath || r.ContentLength > 0 {
			t.Errorf("unexpected config request: %s %s body=%d", r.Method, r.URL, r.ContentLength)
		}
		if len(r.Header.Values("Accept")) != 1 || r.Header.Get("Accept") != "application/json" || r.Header.Get("User-Agent") != "availability-test" || r.Header.Get("X-Test-Context") != "test" {
			t.Errorf("missing managed or context headers: %v", r.Header)
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("custom auth must replace Authorization")
		}
		if r.Header.Get("X-Meegle-Auth") == "expired" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("X-Meegle-Auth") != "fresh" {
			t.Error("refreshed credential missing")
		}
		w.Header().Set("X-Tt-Logid", "readonly-log")
		_, _ = w.Write([]byte(`{"code":0,"data":{"handoff_suggestion":{"available":false,"reject_code":"SERVICE_UNSUPPORTED","reject_msg":"This service is no longer supported.","limits":{"max_query_bytes":100,"max_related_context_items":2}}}}`))
	}))
	defer server.Close()
	client := New(Config{BaseURL: server.URL, Token: func() (string, error) { return token, nil }, Refresh: func() error { refreshes++; token = "fresh"; return nil }, AuthHeader: "X-Meegle-Auth", UserAgent: "availability-test", Headers: http.Header{"Accept": {"bad"}, "Authorization": {"obsolete"}, "X-Test-Context": {"test"}}})
	result, err := client.Config(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if requests != 2 || refreshes != 1 || result.HandoffSuggestion.Available || result.HandoffSuggestion.RejectMsg != "This service is no longer supported." || result.HandoffSuggestion.RejectCode != "SERVICE_UNSUPPORTED" || result.HandoffSuggestion.Limits.MaxQueryBytes != 100 || result.LogID != "readonly-log" || result.HandoffSuggestion.LogID != "readonly-log" {
		t.Fatalf("unexpected result=%#v requests=%d refreshes=%d", result, requests, refreshes)
	}
}

func TestClientConfigRejectsFailedResponses(t *testing.T) {
	for _, tt := range []struct {
		name, body, code string
		status           int
	}{
		{"http", "", "HANDOFF_API_HTTP_ERROR", 403},
		{"malformed", "{", "HANDOFF_API_INVALID_RESPONSE", 200},
		{"business", `{"code":123,"msg":"denied"}`, "HANDOFF_API_INVALID_RESPONSE", 200},
		{"base response", `{"BaseResp":{"StatusCode":123,"StatusMessage":"denied"}}`, "HANDOFF_API_INVALID_RESPONSE", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Tt-Logid", "failure-log")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			_, err := New(Config{BaseURL: server.URL, MaxRetries: -1}).Config(context.Background())
			var result *meerrors.MeegleError
			if !errors.As(err, &result) || result.Code != tt.code || meerrors.BackendLogID(err) != "failure-log" {
				t.Fatalf("error=%#v", err)
			}
		})
	}
}

func TestClientConfigCredentialFailureDoesNotCallServer(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	defer server.Close()
	_, err := New(Config{BaseURL: server.URL, Token: func() (string, error) { return "", errors.New("credential unavailable") }}).Config(context.Background())
	if err == nil || !strings.Contains(err.Error(), "credential unavailable") || calls != 0 {
		t.Fatalf("error=%v calls=%d", err, calls)
	}
}

func TestClientConfigRefreshFailureDoesNotRetryWithoutIdentity(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusUnauthorized) }))
	defer server.Close()
	_, err := New(Config{BaseURL: server.URL, Refresh: func() error { return errors.New("refresh failed") }}).Config(context.Background())
	var result *meerrors.MeegleError
	if !errors.As(err, &result) || result.Code != "AUTH_EXPIRED" || calls != 1 {
		t.Fatalf("error=%v calls=%d", err, calls)
	}
}
