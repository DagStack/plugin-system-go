// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0002-hook-invocation.mdx`.
//
// ADR-0002 normatively defines the five dispatch classes (singleton,
// broadcast-collect, broadcast-notify, chain, capability). The Go TabItem
// shows three illustrative snippets:
//
// 1. Singleton — `NewDispatchSingleton[Embedder]` resolves a typed plugin.
// 2. Broadcast-collect — `NewDispatchBroadcastCollect` walks every
//    metric_exporter and surfaces per-plugin errors via CollectResult.Err.
// 3. Capability — `NewDispatchCapability` with a matcher closure that
//    asserts MatchPlugin and forwards `pluginCtx, "language", "python"`.
//
// All three snippets reference application-level kind contracts (Embedder,
// MetricExporter, Embed). The behavioural surface is already covered by
// `concepts_dispatch_test.go` (singleton, collect, capability). This test
// is a smoke check that the *binding-level* identifiers the snippets
// reference (`NewDispatchSingleton`, `NewDispatchBroadcastCollect`,
// `NewDispatchCapability`, `CollectResult`, `MatchPlugin`,
// `ErrNoCapabilityMatch`) actually exist in the Go binding.

package docs_examples_test

import (
	"context"
	"errors"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// TestADR0002SingletonSnippetSymbols smoke-tests that the symbols the
// singleton snippet references (`NewDispatchSingleton[T]`) exist and that
// invoking Resolve on an empty registry returns an error — matching the
// snippet's `if err != nil { return err }` guard.
func TestADR0002SingletonSnippetSymbols(t *testing.T) {
	type docsEmbedderInterface interface {
		Embed(ctx context.Context, texts []string) ([][]float64, error)
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	disp := pluginsystem.NewDispatchSingleton[docsEmbedderInterface](reg, "embedder")
	_, err := disp.Resolve()
	if err == nil {
		t.Error("Resolve on an empty registry must error — snippet's nil-guard exercises this branch")
	}
}

// TestADR0002BroadcastCollectSnippetSymbols smoke-tests
// NewDispatchBroadcastCollect + CollectResult — the snippet stores Err on
// each result and walks them in a for-range.
func TestADR0002BroadcastCollectSnippetSymbols(t *testing.T) {
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	exporters := pluginsystem.NewDispatchBroadcastCollect(reg, "metric_exporter")
	results := exporters.Dispatch(context.Background(), func(_ context.Context, _ pluginsystem.Plugin) (any, error) {
		return nil, nil
	})
	// Empty registry — no plugins of the kind, so no results.
	if len(results) != 0 {
		t.Errorf("len(results) = %d on empty registry, want 0", len(results))
	}

	// CollectResult must expose PluginName, Value, Err — matches the
	// snippet's `if r.Err != nil { slog.Warn(...) }`.
	var _ struct {
		PluginName string
		Value      any
		Err        error
	} = pluginsystem.CollectResult{}
}

// TestADR0002CapabilitySnippetSymbols smoke-tests NewDispatchCapability +
// the no-match path returning ErrNoCapabilityMatch (the snippet calls out
// `errors.Is(err, pluginsystem.ErrNoCapabilityMatch)` as the no-match
// signal).
func TestADR0002CapabilitySnippetSymbols(t *testing.T) {
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	cap := pluginsystem.NewDispatchCapability(reg, "embedder")
	_, err := cap.Resolve(func(_ pluginsystem.Plugin) bool { return false })
	if !errors.Is(err, pluginsystem.ErrNoCapabilityMatch) {
		t.Errorf("Resolve no-match err = %v, want ErrNoCapabilityMatch", err)
	}
}
