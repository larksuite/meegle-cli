// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	meerrors "github.com/larksuite/meegle-cli/internal/products/meegle/errors"
)

func TestToolErrorMapperIsOptionalAndCannotDiscardFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "forbidden", http.StatusForbidden) }))
	defer server.Close()
	for _, mode := range []string{"default", "mapped", "nil-result", "panic"} {
		t.Run(mode, func(t *testing.T) {
			var original error
			var calls int
			var options []Option
			if mode != "default" {
				options = append(options, WithToolErrorMapper(func(err error) *meerrors.MeegleError {
					calls++
					original = err
					switch mode {
					case "mapped":
						return meerrors.NewClientError("AUTH_REJECTED", "managed identity rejected")
					case "panic":
						panic("private mapper detail")
					default:
						return nil
					}
				}))
			}
			_, err := New(server.URL, options...).CallTool(context.Background(), "sample", nil)
			var structured *meerrors.MeegleError
			if !errors.As(err, &structured) {
				t.Fatalf("failure discarded: %v", err)
			}
			want := "SERVER_HTTP_ERROR"
			if mode == "mapped" {
				want = "AUTH_REJECTED"
			}
			if mode == "panic" {
				want = "CLIENT_MISCONFIGURED"
			}
			if structured.Code != want {
				t.Fatalf("code=%s want=%s", structured.Code, want)
			}
			if mode != "default" && calls != 1 {
				t.Fatalf("mapper calls=%d", calls)
			}
			if mode == "nil-result" && err != original {
				t.Fatal("nil mapper result replaced original failure")
			}
			if mode == "panic" && (!errors.Is(err, original) || strings.Contains(err.Error(), "private mapper detail")) {
				t.Fatalf("mapper panic lost cause/leaked detail: %v", err)
			}
		})
	}
}

func TestToolErrorMapperRunsAfterToolResultDecoding(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(fmt.Sprint(failure), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"isError": failure, "content": []any{map[string]any{"type": "text", "text": "permission denied"}}}})
			}))
			defer server.Close()
			calls := 0
			client := New(server.URL, WithToolErrorMapper(func(error) *meerrors.MeegleError {
				calls++
				return meerrors.NewClientError("AUTH_REJECTED", "mapped tool result")
			}))
			response, err := client.CallTool(context.Background(), "sample", nil)
			if failure {
				var structured *meerrors.MeegleError
				if response != nil || !errors.As(err, &structured) || structured.Code != "AUTH_REJECTED" || calls != 1 {
					t.Fatalf("response=%v err=%v calls=%d", response, err, calls)
				}
			} else if err != nil || response == nil || calls != 0 {
				t.Fatalf("response=%v err=%v calls=%d", response, err, calls)
			}
		})
	}
}

func TestToolErrorMapperPreservesCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("canceled request reached server") }))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := New(server.URL, WithToolErrorMapper(func(error) *meerrors.MeegleError { return nil }))
	_, err := client.CallTool(ctx, "sample", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
}
