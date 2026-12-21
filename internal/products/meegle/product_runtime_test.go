// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package meegle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/larksuite/meegle-cli/internal/products/meegle/mcpclient"
	"github.com/larksuite/meegle-cli/internal/products/meegle/types"
	"github.com/larksuite/meegle-cli/pkg/framework/executor"
	"github.com/larksuite/meegle-cli/pkg/framework/pipeline"
	"github.com/larksuite/meegle-cli/pkg/framework/registry"
)

type assemblyRuntime struct {
	calls *[]string
	fail  error
}

func (r *assemblyRuntime) Validate(*pipeline.PipelineContext) error {
	*r.calls = append(*r.calls, "validate")
	return r.fail
}
func (r *assemblyRuntime) PrepareSession(ctx context.Context, _ *pipeline.PipelineContext) error {
	*r.calls = append(*r.calls, "session")
	return ctx.Err()
}
func (r *assemblyRuntime) Execute(_ context.Context, state *pipeline.PipelineContext) error {
	*r.calls = append(*r.calls, "execute")
	state.Result = &executor.RawResult{Data: map[string]any{"runtime": "explicit"}}
	return nil
}

func explicitRuntimeConfig(kind string) ProductConfig {
	return ProductConfig{Name: "sample-cli", BusinessClient: mcpclient.New("https://unused.invalid"), FileClient: &http.Client{},
		Registry: registryRuntimeSetup{kind: kind}}
}

type registryRuntimeSetup struct{ kind string }

func (s registryRuntimeSetup) Setup(context.Context) (*registry.CommandTree, error) {
	return &registry.CommandTree{Nodes: []*registry.CommandNode{{Name: "sample", HandlerRef: "sample", Help: registry.HelpText{Brief: "Sample command"}, Meta: registry.NodeMeta{Tags: map[string]string{TagExecutorKind: s.kind}}}}}, nil
}
func (registryRuntimeSetup) MappedCommands() []types.MappedCommand { return nil }

func TestProductExplicitCLIAPIRuntimeAndLifecycle(t *testing.T) {
	var calls []string
	runtime := &assemblyRuntime{calls: &calls}
	cfg := explicitRuntimeConfig(ExecutorKindCLIAPI)
	cfg.CLIAPIRuntime = runtime
	cfg.ContextDecorator = func(ctx context.Context) context.Context { calls = append(calls, "context"); return ctx }
	cfg.BeforeExecute = func(context.Context) error { calls = append(calls, "startup"); return nil }
	cfg.AfterExecute = func(_ context.Context, err error) error { calls = append(calls, "shutdown"); return err }
	app, err := NewProductApp(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = app.ExecuteWithIO(context.Background(), []string{"sample", "--format", "json"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"context", "startup", "validate", "session", "execute", "shutdown"}) {
		t.Fatalf("calls=%v", calls)
	}
}

func TestProductOptionalRuntimeFailures(t *testing.T) {
	var typedNil *assemblyRuntime
	cfg := explicitRuntimeConfig(ExecutorKindMCP)
	cfg.CLIAPIRuntime = typedNil
	if _, err := NewProductApp(context.Background(), cfg); err == nil {
		t.Fatal("CLI API typed nil accepted")
	}
	if _, err := NewProductApp(context.Background(), explicitRuntimeConfig(ExecutorKindCLIAPI)); err == nil {
		t.Fatal("unconfigured CLI API accepted")
	}
	for _, failure := range []string{"startup", "validation", "shutdown"} {
		t.Run(failure, func(t *testing.T) {
			var calls []string
			runtime := &assemblyRuntime{calls: &calls}
			cfg := explicitRuntimeConfig(ExecutorKindCLIAPI)
			cfg.CLIAPIRuntime = runtime
			cause := errors.New("callback rejected")
			cfg.BeforeExecute = func(context.Context) error {
				if failure == "startup" {
					return cause
				}
				return nil
			}
			cfg.AfterExecute = func(_ context.Context, runErr error) error {
				calls = append(calls, "shutdown")
				if failure == "shutdown" {
					return cause
				}
				return runErr
			}
			if failure == "validation" {
				runtime.fail = cause
			}
			app, err := NewProductApp(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			err = app.ExecuteWithIO(context.Background(), []string{"sample"}, &output, &output)
			if !errors.Is(err, cause) {
				t.Fatalf("err=%v", err)
			}
			if calls[len(calls)-1] != "shutdown" {
				t.Fatalf("cleanup=%v", calls)
			}
		})
	}
}

func TestProductDefaultMCPUsesInjectedClient(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var request struct {
			Method string `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Method != "tools/call" || request.Params.Name != "sample" || r.Header.Get("Authorization") != "Bearer injected" {
			t.Errorf("unexpected request: %+v headers=%v", request, r.Header)
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"source\":\"injected\"}"}]}}`))
	}))
	defer server.Close()
	cfg := explicitRuntimeConfig(ExecutorKindMCP)
	cfg.BusinessClient = mcpclient.New(server.URL, mcpclient.WithHTTPClient(server.Client()), mcpclient.WithToken(func() (string, error) { return "injected", nil }))
	cfg.Identity.Host = "unused.invalid"
	app, err := NewProductApp(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err = app.ExecuteWithIO(context.Background(), []string{"sample", "--format", "json"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 1 || !bytes.Contains(output.Bytes(), []byte(`"source": "injected"`)) {
		t.Fatalf("requests=%d output=%s", requests.Load(), output.String())
	}
}
