// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package meegle

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/larksuite/meegle-cli/internal/products/meegle/cliapiclient"
	"github.com/larksuite/meegle-cli/pkg/framework/pipeline"
	"github.com/larksuite/meegle-cli/pkg/framework/registry"
	"github.com/larksuite/meegle-cli/pkg/runtime/cliapp"
)

func TestAvailabilityCLIReadsConfigAndPreservesServerDecision(t *testing.T) {
	for _, available := range []bool{true, false} {
		t.Run(map[bool]string{true: "available", false: "unavailable"}[available], func(t *testing.T) {
			setupTestDir(t)
			t.Setenv(aiHandoffEnv, "")
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodGet || r.URL.RequestURI() != "/goapi/v5/meeglecli/config" || r.Header.Get("Authorization") != "Bearer session-token" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.Header().Set("X-Tt-Logid", "availability-log")
				_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"handoff_suggestion": map[string]any{"available": available, "reject_msg": "This service is no longer supported.", "reject_code": "SERVICE_UNSUPPORTED", "mode": "off", "limits": map[string]any{"max_query_bytes": 100, "max_related_context_items": 2}}}})
			}))
			defer server.Close()
			setup := NewDynamicRegistrySetup(nil, nil)
			identity := &ResolvedIdentity{Host: strings.TrimPrefix(server.URL, "https://"), Token: "session-token"}
			app, err := cliapp.New(cliapp.WithAppName("meegle"), cliapp.WithSetup(registry.NewCompositeSetup(setup, NewMeegleLocalSetup())), cliapp.WithPipelineFactory(newPipelineFactory(setup, identity, server.Client())))
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				result, err := app.Invoke(context.Background(), []string{"ai-handoff", "availability", "--format", "json"})
				if err != nil {
					t.Fatal(err)
				}
				payload, _ := json.Marshal(result.Data)
				var got cliapiclient.Availability
				if err := json.Unmarshal(payload, &got); err != nil {
					t.Fatal(err)
				}
				if got.Available != available || got.RejectMsg != "This service is no longer supported." || got.RejectCode != "SERVICE_UNSUPPORTED" || got.Mode != "off" || got.Limits.MaxQueryBytes != 100 || got.Limits.MaxRelatedContextItems != 2 || (i == 0 && result.Metadata["logid"] != "availability-log") {
					t.Fatalf("result=%s meta=%v iteration=%d", payload, result.Metadata, i)
				}
			}
			if calls.Load() != 1 {
				t.Fatalf("fresh profile cache did not prevent refetch: %d", calls.Load())
			}
		})
	}
}

func TestAvailabilityRejectsEmptySourceResponse(t *testing.T) {
	t.Setenv(aiHandoffEnv, "")
	runtime := &CLIAPIRuntime{ConfigProviderFactory: func(*pipeline.PipelineContext) *CLIConfigProvider {
		return NewCLIConfigProvider(&fakeCLIConfigSource{}, nil)
	}}
	state := runtimeTestState(ExecutorKindCLIAPI)
	state.Parsed.Node.HandlerRef = handlerHandoffAvailability
	if err := runtime.Execute(context.Background(), state); err == nil {
		t.Fatal("nil source result must fail")
	}
}

func TestAvailabilityCLIRequiresIdentityBeforeHTTP(t *testing.T) {
	setupTestDir(t)
	t.Setenv(aiHandoffEnv, "")
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer server.Close()
	for _, identity := range []*ResolvedIdentity{{Host: strings.TrimPrefix(server.URL, "https://")}, {Token: "session-token"}} {
		setup := NewDynamicRegistrySetup(nil, nil)
		app, err := cliapp.New(cliapp.WithAppName("meegle"), cliapp.WithSetup(registry.NewCompositeSetup(setup, NewMeegleLocalSetup())), cliapp.WithPipelineFactory(newPipelineFactory(setup, identity, server.Client())))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Invoke(context.Background(), []string{"ai-handoff", "availability"}); err == nil {
			t.Fatal("availability accepted missing identity")
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("missing identity sent %d HTTP requests", calls.Load())
	}
}
