// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/concepts/dispatch.mdx`.
//
// Mirrors the four dispatch classes (Singleton via ResolveSingleton,
// BroadcastNotify, BroadcastCollect, Chain, Capability) using small in-memory
// plugins.

package docs_examples_test

import (
	"context"
	"errors"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// counterTool is a minimal tool plugin that counts the number of times its
// underlying domain method has been called. Used to verify dispatcher
// invocation patterns.
type counterTool struct {
	id    string
	count int
}

func (c *counterTool) Unwrap() any { return c }

func (c *counterTool) Tick() string {
	c.count++
	return c.id
}

// makeRegistryWithTwoTools registers two `tool`-kind plugins ("alpha"
// priority 10, "beta" priority 5) and returns the registry plus the
// underlying tool instances so tests can assert which plugin was called.
func makeRegistryWithTwoTools(t *testing.T) (*pluginsystem.Registry, *counterTool, *counterTool) {
	t.Helper()

	alpha := &counterTool{id: "alpha"}
	beta := &counterTool{id: "beta"}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))

	mAlpha := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "alpha", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess, Priority: 10,
	}
	mBeta := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "beta", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess, Priority: 5,
	}

	if err := reg.RegisterManifest(mAlpha, alpha); err != nil {
		t.Fatalf("RegisterManifest alpha: %v", err)
	}
	if err := reg.RegisterManifest(mBeta, beta); err != nil {
		t.Fatalf("RegisterManifest beta: %v", err)
	}
	return reg, alpha, beta
}

// TestSingletonViaResolveSingleton mirrors the singleton snippet —
// `reg.ResolveSingleton("kind")` returns the active plugin for a kind
// that has exactly one registered plugin (Phase 0 behaviour; Phase 1
// will add priority/config arbitration when there are several).
func TestSingletonViaResolveSingleton(t *testing.T) {
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	tool := &counterTool{id: "alpha"}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "alpha", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	if err := reg.RegisterManifest(manifest, tool); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	// --- snippet start (dispatch / singleton) ---------------------------
	plugin, err := reg.ResolveSingleton("tool")
	if err != nil {
		t.Fatalf("ResolveSingleton: %v", err)
	}
	id := plugin.Unwrap().(*counterTool).Tick()
	// --- snippet end ----------------------------------------------------

	if id != tool.id {
		t.Errorf("active tool id = %q, want %q", id, tool.id)
	}
	if tool.count != 1 {
		t.Errorf("tool.count = %d, want 1", tool.count)
	}
}

// TestBroadcastNotifyDispatch mirrors the broadcast-notify snippet — fire
// every plugin of a kind, drop returned errors via the dispatcher's logger.
func TestBroadcastNotifyDispatch(t *testing.T) {
	reg, alpha, beta := makeRegistryWithTwoTools(t)

	ctx := context.Background()

	// --- snippet start (dispatch / broadcast-notify) -------------------
	notify := pluginsystem.NewDispatchBroadcastNotify(reg, "tool")
	notify.Dispatch(ctx, func(_ context.Context, p pluginsystem.Plugin) error {
		p.Unwrap().(*counterTool).Tick()
		return nil
	})
	// --- snippet end ----------------------------------------------------

	if alpha.count != 1 {
		t.Errorf("alpha.count = %d, want 1 (broadcast must hit every plugin)", alpha.count)
	}
	if beta.count != 1 {
		t.Errorf("beta.count = %d, want 1 (broadcast must hit every plugin)", beta.count)
	}
}

// TestBroadcastCollectDispatch mirrors the broadcast-collect snippet —
// fan-out then collect the per-plugin results.
func TestBroadcastCollectDispatch(t *testing.T) {
	reg, _, _ := makeRegistryWithTwoTools(t)

	ctx := context.Background()

	// --- snippet start (dispatch / broadcast-collect) ------------------
	collect := pluginsystem.NewDispatchBroadcastCollect(reg, "tool")
	results := collect.Dispatch(ctx, func(_ context.Context, p pluginsystem.Plugin) (any, error) {
		return p.Unwrap().(*counterTool).Tick(), nil
	})
	// --- snippet end ----------------------------------------------------

	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2 (one per plugin)", len(results))
	}
	// Order is priority desc — alpha (10) before beta (5).
	if got := results[0].PluginName; got != "alpha" {
		t.Errorf("results[0].PluginName = %q, want alpha", got)
	}
	if got := results[1].PluginName; got != "beta" {
		t.Errorf("results[1].PluginName = %q, want beta", got)
	}
	for _, r := range results {
		if r.Err != nil {
			t.Errorf("plugin %q failed: %v", r.PluginName, r.Err)
		}
	}
}

// TestChainDispatch mirrors the chain snippet — middleware: out[N] becomes
// in[N+1]. Uses ChainHandler signature `(ctx, plugin, value) (any, error)`.
func TestChainDispatch(t *testing.T) {
	reg, _, _ := makeRegistryWithTwoTools(t)

	ctx := context.Background()

	// --- snippet start (dispatch / chain) ------------------------------
	chain := pluginsystem.NewDispatchChain(reg, "tool")
	final, err := chain.Dispatch(ctx, "raw", func(_ context.Context, p pluginsystem.Plugin, v any) (any, error) {
		return v.(string) + "-" + p.Unwrap().(*counterTool).id, nil
	})
	// --- snippet end ----------------------------------------------------

	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	// alpha (priority 10) runs first, then beta (priority 5):
	want := "raw-alpha-beta"
	if final != want {
		t.Errorf("final = %q, want %q", final, want)
	}
}

// TestChainStopChain mirrors the STOP_CHAIN snippet — a plugin returning
// pluginsystem.StopChain short-circuits the chain at that step.
func TestChainStopChain(t *testing.T) {
	reg, _, _ := makeRegistryWithTwoTools(t)

	ctx := context.Background()

	// --- snippet start (dispatch / chain / stop) -----------------------
	chain := pluginsystem.NewDispatchChain(reg, "tool")
	final, err := chain.Dispatch(ctx, "raw", func(_ context.Context, p pluginsystem.Plugin, v any) (any, error) {
		// alpha returns StopChain — beta is never reached.
		if p.Unwrap().(*counterTool).id == "alpha" {
			return pluginsystem.StopChain, nil
		}
		return v.(string) + "-" + p.Unwrap().(*counterTool).id, nil
	})
	// --- snippet end ----------------------------------------------------

	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	// StopChain returns the value from before the stopping plugin —
	// in this case the initial value "raw" because alpha (the first
	// to run) returned StopChain immediately.
	if final != "raw" {
		t.Errorf("final = %q, want %q (StopChain returns the value before the stopping plugin)", final, "raw")
	}
}

// TestCapabilityResolve mirrors the capability snippet — first-match by
// matcher returns the corresponding plugin.
func TestCapabilityResolve(t *testing.T) {
	reg, _, beta := makeRegistryWithTwoTools(t)

	// --- snippet start (dispatch / capability) -------------------------
	cap := pluginsystem.NewDispatchCapability(reg, "tool")
	plugin, err := cap.Resolve(func(p pluginsystem.Plugin) bool {
		// Match the second-priority plugin.
		return p.Unwrap().(*counterTool).id == "beta"
	})
	// --- snippet end ----------------------------------------------------

	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if plugin.Unwrap() != beta {
		t.Errorf("Resolve returned %v, want beta", plugin.Unwrap())
	}
}

// TestCapabilityNoMatch mirrors the "no plugin matches" branch — a
// capability resolver with no match returns ErrNoCapabilityMatch.
func TestCapabilityNoMatch(t *testing.T) {
	reg, _, _ := makeRegistryWithTwoTools(t)

	// --- snippet start (dispatch / capability / no match) --------------
	cap := pluginsystem.NewDispatchCapability(reg, "tool")
	_, err := cap.Resolve(func(_ pluginsystem.Plugin) bool { return false })
	if !errors.Is(err, pluginsystem.ErrNoCapabilityMatch) {
		t.Fatalf("expected ErrNoCapabilityMatch, got %v", err)
	}
	// --- snippet end ----------------------------------------------------
}
