// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dispatchers/chain.mdx`.
//
// The page documents the chain dispatcher around a `query_rewriter` kind.
// The Go TabItems reference a custom `Query` type (`Text`, `TenantID`) and
// a `QueryRewriter` interface — both application-level surfaces.
//
// The behavioural contract (priority-desc walk, value threading, StopChain
// short-circuit) is already covered by
// `concepts_dispatch_test.go::TestChainDispatch` and `TestChainStopChain`.
// This page's snippets layer the kind-specific type assertion on top — that
// needs full custom-kind setup, deferred to a Phase 1 follow-up.
//
// The verbatim snippets are preserved between markers.

package docs_examples_test

import (
	"testing"
)

// TestChainGuideNormalizerPlugin preserves the page's "Three plugins in the
// chain / normalizer" Go snippet — declares the `Normalizer` plugin with a
// `Rewrite(ctx, Query) (Query, error)` method that lowercases / trims the
// query text.
func TestChainGuideNormalizerPlugin(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (QueryRewriter with Query type); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (chain / normalizer plugin) ----------------------
	// package normalizer
	//
	// import (
	//     "context"
	//     "regexp"
	//     "strings"
	// )
	//
	// var spaceRe = regexp.MustCompile(`\s+`)
	//
	// type Normalizer struct{}
	//
	// func (p *Normalizer) Rewrite(ctx context.Context, q Query) (Query, error) {
	//     q.Text = spaceRe.ReplaceAllString(strings.TrimSpace(strings.ToLower(q.Text)), " ")
	//     return q, nil
	// }
	// --- snippet end ----------------------------------------------------
}

// TestChainGuideRunChain preserves the page's "Running the chain" Go
// snippet — `NewDispatchChain` plus a typed handler that asserts
// `p.Unwrap().(QueryRewriter).Rewrite(ctx, v.(Query))`.
func TestChainGuideRunChain(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (QueryRewriter with Query type); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (chain / run chain) ------------------------------
	// import (
	//     "context"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// chain := pluginsystem.NewDispatchChain(reg, "query_rewriter")
	// final, err := chain.Dispatch(ctx, Query{
	//     Text:     "  How to LAUNCH dagstack?  ",
	//     TenantID: "acme-corp",
	// }, func(ctx context.Context, p pluginsystem.Plugin, v any) (any, error) {
	//     return p.Unwrap().(QueryRewriter).Rewrite(ctx, v.(Query))
	// })
	// if err != nil {
	//     return err
	// }
	// rewritten := final.(Query)
	// --- snippet end ----------------------------------------------------
}

// TestChainGuideBlacklistStopChain preserves the page's "Aborting the chain"
// Go snippet — a Blacklist plugin returning `pluginsystem.StopChain` to
// short-circuit the chain.
func TestChainGuideBlacklistStopChain(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (QueryRewriter with Query type) plus a chain-typed Rewrite returning any; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (chain / blacklist stop) -------------------------
	// package blacklist
	//
	// import (
	//     "context"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// type Blacklist struct{}
	//
	// // The signature returns `any` so the chain dispatcher can short-circuit on
	// // `pluginsystem.StopChain`. The closure passed to `chain.Dispatch` returns
	// // this value verbatim — the dispatcher detects the sentinel via
	// // `pluginsystem.IsStopChain` and stops the chain.
	// func (p *Blacklist) Rewrite(ctx context.Context, q Query) (any, error) {
	//     if containsBanned(q.Text) {
	//         return pluginsystem.StopChain, nil
	//     }
	//     return q, nil
	// }
	// --- snippet end ----------------------------------------------------
}
