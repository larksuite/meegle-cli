// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	meerrors "github.com/larksuite/meegle-cli/internal/products/meegle/errors"
	frameworkerrors "github.com/larksuite/meegle-cli/pkg/framework/errors"
	frameworkoutput "github.com/larksuite/meegle-cli/pkg/framework/output"
)

func TestRequestSenderBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		sender    func(*http.Request) (*http.Response, error)
		wantError bool
	}{
		{"nil-response", func(*http.Request) (*http.Response, error) { return nil, nil }, true},
		{"nil-body", func(*http.Request) (*http.Response, error) { return &http.Response{StatusCode: 200}, nil }, true},
		{"panic", func(*http.Request) (*http.Response, error) { panic("must-not-print") }, true},
		{"typed-nil", func(*http.Request) (*http.Response, error) { var err *senderError; return nil, err }, true},
		{"valid", func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","result":{"tools":[]}}`))}, nil
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New("https://example.invalid", WithRequestSender(tc.sender)).ListTools(context.Background())
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v", err)
			}
			if err != nil && strings.Contains(err.Error(), "must-not-print") {
				t.Fatal("panic leaked")
			}
		})
	}
	closed := &senderBody{Reader: strings.NewReader("")}
	_, err := New("https://example.invalid", WithRequestSender(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: closed}, errors.New("delivery failed")
	})).ListTools(context.Background())
	if err == nil || !closed.closed {
		t.Fatalf("cleanup: %v closed=%v", err, closed.closed)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	_, err = New("https://example.invalid", WithRequestSender(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })).ListTools(ctx)
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("cancel: %v calls=%d", err, calls)
	}
}

func TestRequestSenderPanicCauses(t *testing.T) {
	sentinel := errors.New("must-not-print")
	var typedNil *senderError
	for _, tc := range []struct {
		name  string
		cause error
	}{
		{"error", sentinel},
		{"wrapped-error", fmt.Errorf("must-not-print: %w", sentinel)},
		{"canceled", context.Canceled},
		{"deadline", context.DeadlineExceeded},
		{"typed-nil", typedNil},
		{"panicking-error-method", &senderError{}},
		{"payload-error", meerrors.NewClientError("must-not-print", "must-not-print").WithSuggestion("must-not-print").WithLogID("must-not-print")},
		{"framework-error", &frameworkerrors.CLIError{Category: frameworkerrors.CategoryServer, Code: "must-not-print", Message: "must-not-print", Detail: "must-not-print"}},
		{"redirect-error", &crossOriginRedirectError{from: "must-not-print", to: "must-not-print"}},
		{"wrapped-redirect-error", fmt.Errorf("must-not-print: %w", &crossOriginRedirectError{from: "must-not-print", to: "must-not-print"})},
	} {
		for _, method := range []string{"tools/list", "tools/call"} {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				calls := 0
				client := New("https://example.invalid", WithRequestSender(func(*http.Request) (*http.Response, error) {
					calls++
					panic(tc.cause)
				}))
				_, err := client.Call(context.Background(), method, nil)
				if err == nil || calls != 1 {
					t.Fatalf("error=%v calls=%d", err, calls)
				}
				if !errors.Is(err, tc.cause) {
					t.Fatal("panic cause was not preserved")
				}
				if tc.name == "wrapped-error" && !errors.Is(err, sentinel) {
					t.Fatal("wrapped panic cause was not preserved")
				}
				if tc.name == "typed-nil" || tc.name == "panicking-error-method" {
					var cause *senderError
					if !errors.As(err, &cause) || cause != tc.cause.(*senderError) {
						t.Fatal("typed panic cause was not preserved")
					}
				}
				if tc.name == "framework-error" {
					var cause *frameworkerrors.CLIError
					if !errors.As(err, &cause) || cause != tc.cause.(*frameworkerrors.CLIError) {
						t.Fatal("framework panic cause was not preserved")
					}
				}
				if tc.name != "deadline" {
					record := frameworkoutput.BuildErrorRecord(err)
					if record["code"] != "UNKNOWN" || record["message"] != "http request: request sender panicked" || record["retryable"] != false {
						t.Fatalf("panic error record: %v", record)
					}
					if err.Error() != "http request: request sender panicked" || meerrors.FormatText(err) != err.Error() {
						t.Fatalf("panic text: %v", err)
					}
				}
				payload, marshalErr := json.Marshal(frameworkoutput.BuildErrorEnvelope(err, nil))
				if marshalErr != nil {
					t.Fatalf("marshal error envelope: %v", marshalErr)
				}
				output := err.Error() + meerrors.FormatText(err) + string(payload)
				if strings.Contains(output, "must-not-print") || strings.Contains(output, "typed nil error called") {
					t.Fatal("panic details leaked")
				}
				if tc.name == "deadline" {
					var timeout *meerrors.MeegleError
					if !errors.As(err, &timeout) || timeout.Code != "SERVER_TIMEOUT" {
						t.Fatalf("timeout classification: %v", err)
					}
					if method == "tools/call" && timeout.IsRetryable() {
						t.Fatal("tool timeout is retryable")
					}
				}
			})
		}
	}
}

type senderError struct{}

func (*senderError) Error() string { panic("typed nil error called") }

type senderBody struct {
	io.Reader
	closed bool
}

func (b *senderBody) Close() error { b.closed = true; return nil }
