// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package errors

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestIsUnauthorizedRecognizesExplicitRejectionOnly(t *testing.T) {
	for _, row := range []struct {
		err  error
		want bool
	}{
		{nil, false}, {(*MeegleError)(nil), false},
		{NewClientError("AUTH_REJECTED", "rejected"), true},
		{NewClientError("AUTH_EXPIRED", "expired"), true},
		{NewServerError("SERVER_HTTP_ERROR", "unauthorized").WithHTTPStatus(401), true},
		{NewServerError("SERVER_HTTP_ERROR", "forbidden").WithHTTPStatus(403), false},
		{NewServerError("SERVER_CALL_FAILED", "permission denied"), false},
	} {
		if got := IsUnauthorized(row.err); got != row.want {
			t.Fatalf("err=%v unauthorized=%v want=%v", row.err, got, row.want)
		}
	}
}

func TestMeegleErrorPreservesWrappedCause(t *testing.T) {
	cause := errors.New("provider unavailable")
	err := NewClientError("CLIENT_EXTENSION_INSTALL_FAILED", "extension startup failed").WithCause(cause)
	if !errors.Is(err, cause) {
		t.Fatalf("errors.Is(%v, cause) = false", err)
	}
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		t.Fatalf("marshal: %v", marshalErr)
	}
	if strings.Contains(string(data), "provider unavailable") {
		t.Fatalf("private cause leaked into JSON payload: %s", data)
	}
}

func TestClientError(t *testing.T) {
	err := NewClientError("INVALID_PARAMS", "invalid parameter format")
	if err.ExitCode != 1 {
		t.Errorf("expected exit code 1, got %d", err.ExitCode)
	}
	if err.Error() != "invalid parameter format" {
		t.Errorf("unexpected message: %s", err.Error())
	}

	data, _ := json.Marshal(err)
	var m map[string]string
	json.Unmarshal(data, &m)
	if m["error"] != "INVALID_PARAMS" {
		t.Errorf("expected error code INVALID_PARAMS, got %s", m["error"])
	}
}

func TestServerError(t *testing.T) {
	err := NewServerError("SERVER_CALL_FAILED", "server returned error")
	if err.ExitCode != 2 {
		t.Errorf("expected exit code 2, got %d", err.ExitCode)
	}
}

func TestErrorWithSuggestion(t *testing.T) {
	err := NewClientError("AUTH_EXPIRED", "authentication expired").WithSuggestion("meegle auth login")
	data, _ := json.Marshal(err)
	var m map[string]string
	json.Unmarshal(data, &m)
	if m["suggestion"] != "meegle auth login" {
		t.Errorf("expected suggestion, got %s", m["suggestion"])
	}
}

func TestErrorWithoutSuggestion(t *testing.T) {
	err := NewClientError("FAIL", "failed")
	data, _ := json.Marshal(err)
	s := string(data)
	if strings.Contains(s, "suggestion") {
		t.Error("suggestion should be omitted when empty")
	}
}

func TestErrorPayload_ClientErrorIncludesSuggestion(t *testing.T) {
	err := NewClientError("AUTH_EXPIRED", "authentication expired").
		WithSuggestion("meegle auth login")
	rec := err.ErrorPayload()
	if rec["code"] != "AUTH_EXPIRED" {
		t.Fatalf("code=%v", rec["code"])
	}
	if rec["message"] != "authentication expired" {
		t.Fatalf("message=%v", rec["message"])
	}
	if rec["retryable"] != false {
		t.Fatalf("client error must not be retryable: %v", rec["retryable"])
	}
	if rec["suggestion"] != "meegle auth login" {
		t.Fatalf("suggestion lost: %v", rec["suggestion"])
	}
}

func TestErrorPayload_ServerErrorIsRetryable(t *testing.T) {
	rec := NewServerError("BACKEND_5XX", "upstream 503").ErrorPayload()
	if rec["retryable"] != true {
		t.Fatalf("server error must be retryable, got %v", rec["retryable"])
	}
	if _, has := rec["suggestion"]; has {
		t.Fatalf("no suggestion expected, got %v", rec["suggestion"])
	}
}

func TestErrorPayload_NilReceiver(t *testing.T) {
	var e *MeegleError
	if rec := e.ErrorPayload(); rec != nil {
		t.Fatalf("nil receiver should return nil map, got %v", rec)
	}
}

func TestErrorPayload_ExplicitRetryAdvice(t *testing.T) {
	for _, retryable := range []bool{false, true} {
		err := NewServerError("SERVER_CALL_FAILED", "backend failure").WithRetryable(retryable).
			WithLogID("trace-123").WithCause(errors.New("private cause"))
		if got := err.ErrorPayload()["retryable"]; got != retryable {
			t.Fatalf("retryable = %v, want %v", got, retryable)
		}
		if err.ExitCode != 2 || err.Code != "SERVER_CALL_FAILED" || BackendLogID(err) != "trace-123" {
			t.Fatalf("error contract changed: %#v", err)
		}
		data, marshalErr := json.Marshal(err)
		if marshalErr != nil || strings.Contains(string(data), "private cause") || strings.Contains(string(data), "retryable") {
			t.Fatalf("legacy JSON changed: %s, %v", data, marshalErr)
		}
	}
	var err *MeegleError
	if err.IsRetryable() {
		t.Fatal("nil error must not recommend retrying")
	}
}

func TestErrorMetadataIncludesLogID(t *testing.T) {
	err := NewServerError("BACKEND_5XX", "upstream failed").WithLogID(" trace-123 ")
	metadata := err.ErrorMetadata()
	if metadata["logid"] != "trace-123" {
		t.Fatalf("logid = %v, want trace-123", metadata["logid"])
	}
}
