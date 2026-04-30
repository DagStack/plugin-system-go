// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0005-horizontal-hooks.mdx`.
//
// ADR-0005 normatively defines the horizontal-extensions surface
// (`chain_wrap.kinds = ["*"]`, `priority >= 1000`). The Go TabItem ships a
// `GovernanceMiddleware` plugin with `Setup`, `Before`, `After` methods —
// the snippet's `:::info` admonition explicitly calls out:
//
//   "The chain_wrap layer that delivers `kind / name / hook` is part of the
//   ADR-0005 horizontal-extensions surface — it is not yet implemented in
//   pluginsystem 0.1.x and lands together with the chain-wrap registry in
//   Phase 2."
//
// The snippet is therefore preserved between markers under a skipped test
// — it documents *future* binding behaviour, not what 0.1.x ships. The
// runnable smoke check covers the bits the binding *does* expose today
// (PluginContext.Metadata is a map[string]any open extensibility slot).

package docs_examples_test

import (
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// TestADR0005MetadataExtensibilitySlot smoke-tests the binding-level claim
// in the snippet — `pluginCtx.Metadata["tenant_id"]` and
// `pluginCtx.Metadata["actor"]` are read by the Before hook. The
// PluginContext must therefore expose a Metadata map[string]any field for
// horizontal middleware to thread through.
func TestADR0005MetadataExtensibilitySlot(t *testing.T) {
	pluginCtx := &pluginsystem.PluginContext{
		Metadata: map[string]any{
			"tenant_id": "acme-corp",
			"actor":     map[string]string{"id": "user-1"},
		},
	}
	if got, _ := pluginCtx.Metadata["tenant_id"].(string); got != "acme-corp" {
		t.Errorf("Metadata[tenant_id] = %q, want acme-corp", got)
	}
}

// TestADR0005GovernanceMiddlewareSnippet preserves the verbatim
// GovernanceMiddleware snippet under a skip — the snippet's `Before` /
// `After` chain-wrap entry points are a Phase 2 surface the page itself
// flags (`:::info` admonition).
func TestADR0005GovernanceMiddlewareSnippet(t *testing.T) {
	t.Skip("Snippet documents the Phase-2 chain-wrap surface (Before/After hooks delivering kind/name/hook); the Go binding 0.1.x does not yet ship the chain-wrap registry — see the page's `:::info` admonition. Verbatim form preserved for cross-binding parity.")

	// --- snippet start (adr-0005 / governance middleware) ---------------
	// package governance
	//
	// import (
	//     "context"
	//     "errors"
	//     "fmt"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// var ErrPermissionDenied = errors.New("governance: permission denied")
	//
	// type GovernanceMiddleware struct {
	//     policy Policy
	// }
	//
	// func (p *GovernanceMiddleware) Unwrap() any { return p }
	//
	// func (p *GovernanceMiddleware) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	//     p.policy = loadPolicy()
	//     return nil
	// }
	//
	// func (p *GovernanceMiddleware) Before(
	//     pluginCtx *pluginsystem.PluginContext,
	//     kind, name, hook string,
	//     args map[string]any,
	// ) (map[string]any, error) {
	//     tenantID, _ := pluginCtx.Metadata["tenant_id"].(string)
	//     actor, _ := pluginCtx.Metadata["actor"].(Actor)
	//     if tenantID == "" || actor.ID == "" {
	//         return args, nil
	//     }
	//     if !p.policy.Allow(actor, tenantID, kind, name, hook) {
	//         return nil, fmt.Errorf("%w: actor=%s tenant=%s kind=%s hook=%s",
	//             ErrPermissionDenied, actor.ID, tenantID, kind, hook)
	//     }
	//     return args, nil
	// }
	//
	// func (p *GovernanceMiddleware) After(
	//     pluginCtx *pluginsystem.PluginContext,
	//     kind, name, hook string,
	//     result any,
	// ) error {
	//     return p.auditLog(pluginCtx, kind, name, hook, result)
	// }
	// --- snippet end ----------------------------------------------------
}
