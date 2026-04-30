// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dispatchers/broadcast-collect.mdx`.
//
// The page documents the broadcast-collect dispatcher in the context of a
// custom `tool_provider` kind. The Go TabItems reference a kind contract
// (`type ToolProvider interface { ListTools(ctx) ([]Tool, error) }`) plus a
// `Tool` value type — both are application-level surfaces.
//
// The behavioural contract (Dispatch returns []CollectResult, ordering is
// priority-desc, errors are per-plugin) is already covered by
// `concepts_dispatch_test.go::TestBroadcastCollectDispatch`. This page's
// snippets layer the kind-contract type assertion on top — that needs a
// full custom-kind setup, deferred to a Phase 1 follow-up.
//
// The verbatim snippets are preserved between markers.

package docs_examples_test

import (
	"testing"
)

// TestBroadcastCollectGuideListTools preserves the page's "Step 3 / Collect
// tools from all of them" Go snippet — `NewDispatchBroadcastCollect` plus a
// typed handler that asserts `p.Unwrap().(ToolProvider).ListTools(ctx)`.
func TestBroadcastCollectGuideListTools(t *testing.T) {
	t.Skip("Snippet uses a custom kind whose hookspec (ToolProvider, Tool) is registered by the consumer application; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (broadcast-collect / list_tools) -----------------
	// import (
	//     "context"
	//     "log/slog"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// collect := pluginsystem.NewDispatchBroadcastCollect(reg, "tool_provider")
	// results := collect.Dispatch(ctx, func(ctx context.Context, p pluginsystem.Plugin) (any, error) {
	//     return p.Unwrap().(ToolProvider).ListTools(ctx)
	// })
	//
	// var allTools []Tool
	// for _, r := range results {
	//     if r.Err != nil {
	//         slog.Warn("tool_provider failed", "name", r.PluginName, "err", r.Err)
	//         continue
	//     }
	//     allTools = append(allTools, r.Value.([]Tool)...)
	// }
	// --- snippet end ----------------------------------------------------
}

// TestBroadcastCollectGuideFilesystemPlugin preserves the page's "Step 2 /
// filesystem plugin" Go snippet — declares the `FilesystemToolProvider`
// kind implementation and its `ListTools` method.
func TestBroadcastCollectGuideFilesystemPlugin(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (FilesystemToolProvider implementing ToolProvider with []Tool); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (broadcast-collect / filesystem plugin) ----------
	// package fs
	//
	// import "context"
	//
	// type FilesystemToolProvider struct{}
	//
	// func (p *FilesystemToolProvider) ListTools(ctx context.Context) ([]Tool, error) {
	//     return []Tool{
	//         {Name: "read_file", Description: "Read a file"},
	//         {Name: "write_file", Description: "Write a file"},
	//     }, nil
	// }
	// --- snippet end ----------------------------------------------------
}
