// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dispatchers/capability.mdx`.
//
// The page documents the capability dispatcher around a `chunker` kind. The
// Go TabItems reference a custom `Chunker` interface with `Supports` /
// `Chunk` methods plus `ChunkInput` / `ChunkOutput` value types — all
// application-level surfaces.
//
// The behavioural contract (Resolve walks plugins in priority-desc order,
// returns the first whose matcher closure returns true, surfaces
// ErrNoCapabilityMatch on no-match) is already covered by
// `concepts_dispatch_test.go::TestCapabilityResolve` and
// `TestCapabilityNoMatch`. This page's snippets layer the kind-specific
// type assertion on top — that needs a full custom-kind setup, deferred
// to a Phase 1 follow-up.
//
// The verbatim snippets are preserved between markers.

package docs_examples_test

import (
	"testing"
)

// TestCapabilityGuideTreeSitterPlugin preserves the page's "Specialised
// plugins / tree-sitter" Go snippet — declares the `TreeSitterChunker`
// plugin with `Supports(language string) bool` and `Chunk(ctx, ChunkInput)
// (ChunkOutput, error)` methods.
func TestCapabilityGuideTreeSitterPlugin(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (Chunker with ChunkInput / ChunkOutput, Parser type); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (capability / tree-sitter plugin) ----------------
	// package treesitter
	//
	// import "context"
	//
	// type TreeSitterChunker struct {
	//     supported map[string]struct{}
	//     parser    Parser
	// }
	//
	// func (p *TreeSitterChunker) Supports(language string) bool {
	//     _, ok := p.supported[language]
	//     return ok
	// }
	//
	// func (p *TreeSitterChunker) Chunk(ctx context.Context, input ChunkInput) (ChunkOutput, error) {
	//     tree := p.parser.Parse(nil, []byte(input.Content))
	//     chunks := walkTopLevel(tree.RootNode())
	//     return ChunkOutput{Chunks: chunks}, nil
	// }
	// --- snippet end ----------------------------------------------------
}

// TestCapabilityGuideResolveByLanguage preserves the page's "Calling the
// dispatcher" Go snippet — `NewDispatchCapability` with a matcher closure
// that dispatches to the plugin whose `Supports(input.Language)` returns
// true.
func TestCapabilityGuideResolveByLanguage(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (Chunker with ChunkInput / ChunkOutput); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (capability / resolve by language) ---------------
	// import (
	//     "context"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// capDisp := pluginsystem.NewDispatchCapability(reg, "chunker")
	//
	// input := ChunkInput{Language: "go", Content: "func Hello() { ... }"}
	// plugin, err := capDisp.Resolve(func(p pluginsystem.Plugin) bool {
	//     return p.Unwrap().(Chunker).Supports(input.Language)
	// })
	// if err != nil {
	//     return err
	// }
	// result, err := plugin.Unwrap().(Chunker).Chunk(ctx, input)
	// --- snippet end ----------------------------------------------------
}
