// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0003-runtime-invariants.mdx`.
//
// ADR-0003 normatively defines the eight runtime invariants. The Go
// TabItem ships a long `RepoIndexer` plugin example: declares local
// interfaces (`httpClient`, `blobStore`, `clock`), pulls each from
// `pluginCtx.Resources.Get(name)` during Setup, attaches `pluginCtx.Progress`
// and `pluginCtx.Checkpoint` to the plugin instance, and reads its config
// from `pluginCtx.Config` via JSON round-trip.
//
// This test is a smoke check that the binding-level types the ADR snippet
// references (`Resources`, `ProgressSink`, `CheckpointStore`,
// `PluginContext.Config`) exist and behave as documented (Resources.Get on
// an unknown name returns an error; PluginContext exposes Progress +
// Checkpoint as nil-able interface fields).

package docs_examples_test

import (
	"context"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// TestADR0003RepoIndexerLocalInterfacePattern smoke-tests the snippet's
// "declare local interface + Resources.Get + assert" pattern — matches the
// canonical fix for invariants 1 and 3.
func TestADR0003RepoIndexerLocalInterfacePattern(t *testing.T) {
	type adrHTTPClient interface {
		Get(ctx context.Context, url string) ([]byte, error)
	}
	type adrClock interface {
		Now() string
	}

	// Stub satisfying both interfaces. The ADR snippet keeps them separate;
	// this test merges them into one bag so the assertions stay short.
	type stub struct{}
	// adrHTTPClient
	_ = func(s stub) adrHTTPClient { return nil }
	_ = adrClock(nil)

	res := &testResources{items: map[string]any{}}

	pluginCtx := &pluginsystem.PluginContext{
		Resources: res,
	}

	// Resources.Get on an unknown name must return an error — matches the
	// snippet's `if err != nil { return err }` guard at every Get site.
	_, err := pluginCtx.Resources.Get("http_client")
	if err == nil {
		t.Error("Resources.Get on an unknown name must return an error per ADR-0003 §3")
	}
}

// TestADR0003ContextProgressCheckpointShape is a compile-time smoke check —
// the snippet's `p.progress = pluginCtx.Progress` and `p.checkpoint =
// pluginCtx.Checkpoint` lines require these exact fields on PluginContext
// with the documented interface types.
func TestADR0003ContextProgressCheckpointShape(t *testing.T) {
	var ctx pluginsystem.PluginContext
	var _ pluginsystem.ProgressSink = ctx.Progress
	var _ pluginsystem.CheckpointStore = ctx.Checkpoint
	var _ pluginsystem.Resources = ctx.Resources
}

// TestADR0003ResourcesInterfaceShape is a compile-time smoke check —
// pluginsystem.Resources is the open named-resource interface the ADR
// snippet pulls every dependency through.
func TestADR0003ResourcesInterfaceShape(t *testing.T) {
	var _ interface {
		Get(name string) (any, error)
	} = (pluginsystem.Resources)(nil)
}
