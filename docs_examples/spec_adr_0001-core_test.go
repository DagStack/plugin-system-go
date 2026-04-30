// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0001-core.mdx`.
//
// ADR-0001 defines the architectural core: PluginContext + Plugin interface
// + Setup/Teardown lifecycle. The Go TabItem ships a canonical "echo"
// plugin matching the discovery snippet — Unwrap() / Setup(ctx, pluginCtx) /
// Invoke / Teardown.
//
// This is a smoke test — register the snippet's plugin shape against a
// minimal manifest, assert SetupAll runs the plugin's Setup, the plugin's
// underlying domain method is callable, and TeardownAll runs cleanly. The
// behavioural depth is in `intro_test.go` and `concepts_registry_test.go`.

package docs_examples_test

import (
	"context"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// EchoPlugin mirrors the ADR-0001 "echo" snippet. The snippet's Unwrap
// returns nil — we keep that verbatim and let the test assert on
// EchoPlugin's own state instead of routing through Unwrap.
type EchoPlugin struct {
	// --- snippet start (adr-0001 / echo plugin field) ------------------
	ctx *pluginsystem.PluginContext
	// --- snippet end ----------------------------------------------------
	teardownCalls int
}

// --- snippet start (adr-0001 / echo plugin lifecycle) ------------------
// Unwrap satisfies pluginsystem.Plugin — the registry uses it to surface
// the underlying domain object to consumers. Returning nil is fine when
// the plugin instance itself is the addressable surface.
func (p *EchoPlugin) Unwrap() any { return nil }

// Setup is invoked once during Registry.SetupAll in topo-order.
func (p *EchoPlugin) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	p.ctx = pluginCtx
	return nil
}

func (p *EchoPlugin) Invoke(payload string) (string, error) {
	return payload, nil
}

func (p *EchoPlugin) Teardown(ctx context.Context) error { return nil }

// --- snippet end --------------------------------------------------------

// TestADR0001EchoPluginLifecycle smoke-tests the snippet — the plugin's
// Setup runs, Invoke echoes, Teardown is reachable.
func TestADR0001EchoPluginLifecycle(t *testing.T) {
	plugin := &EchoPlugin{}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "echo", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := reg.RegisterManifest(manifest, plugin); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	ctx := context.Background()
	pluginCtx := &pluginsystem.PluginContext{Logger: quietLogger(), Registry: reg}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}

	if plugin.ctx == nil {
		t.Error("Setup did not populate plugin.ctx — SetupAll must call Setup")
	}

	out, err := plugin.Invoke("hello")
	if err != nil {
		t.Fatalf("Invoke: %v", err)
	}
	if out != "hello" {
		t.Errorf("Invoke returned %q, want %q", out, "hello")
	}

	if err := reg.TeardownAll(ctx); err != nil {
		t.Fatalf("TeardownAll: %v", err)
	}
}

// TestADR0001PluginInterfaceShape is a compile-time smoke test — the
// snippet's plugin satisfies pluginsystem.Plugin via Unwrap, the
// SetupPlugin extension via Setup, and TeardownPlugin via Teardown.
func TestADR0001PluginInterfaceShape(t *testing.T) {
	var _ pluginsystem.Plugin = (*EchoPlugin)(nil)
	var _ pluginsystem.SetupPlugin = (*EchoPlugin)(nil)
	var _ pluginsystem.TeardownPlugin = (*EchoPlugin)(nil)
}
