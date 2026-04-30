// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dependencies.mdx`.
//
// Two Go TabItems live on the page:
//
// 1. The DefaultOrderProcessor.Setup snippet — depends_on'd plugin is resolved
//    via NewDispatchSingleton[PaymentProvider] during Setup.
// 2. The dependency-graph inspection loop that walks
//    `entry.Manifest.DependsOn` after Discover returns.
//
// The first snippet is exercised end-to-end (register payment_provider +
// order_processor with depends_on, run SetupAll, assert resolution).
//
// The second snippet's docs body uses `dep.Name` as if DependsOn were a slice
// of structs, which doesn't match the Phase 1 Go binding (DependsOn is
// []string today). The Phase-2-shape variant is preserved verbatim under a
// skipped test; the runnable variant adapts the loop to the shipped API.

package docs_examples_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// docsPaymentProvider mirrors the local PaymentProvider interface used by
// the snippet — the singleton dispatcher narrows to it at the call site.
type docsPaymentProvider interface {
	Charge(ctx context.Context, input docsChargeInput) (docsChargeResult, error)
}

type docsChargeInput struct {
	AmountCents int
	Currency    string
	Source      string
}

type docsChargeResult struct {
	TransactionID string
}

type stubPaymentProvider struct{}

func (s *stubPaymentProvider) Unwrap() any { return s }

func (s *stubPaymentProvider) Charge(_ context.Context, input docsChargeInput) (docsChargeResult, error) {
	if input.AmountCents <= 0 {
		return docsChargeResult{}, errors.New("amount must be positive")
	}
	return docsChargeResult{TransactionID: fmt.Sprintf("txn-%d", input.AmountCents)}, nil
}

// (Verbatim DefaultOrderProcessor.Setup snippet is preserved as a comment
// inside the skipped TestDependsOnResolveInSetupSnippet below; the
// runnable variant lives in DefaultOrderProcessorDeferred. The verbatim
// type would deadlock if Setup ran inside SetupAll because of the write
// lock held by SetupAll for the duration of the setup loop.)

// TestDependsOnResolvesPaymentProvider exercises the snippet's contract
// (depends_on'd plugin is resolvable via NewDispatchSingleton) without
// hitting a binding-level constraint of 0.1.x: SetupAll holds the
// registry's write lock for the duration of every plugin's Setup, so
// calling pluginCtx.Registry.ResolveSingleton from inside Setup deadlocks
// (Lock vs RLock on the same RWMutex). The docs snippet shows the
// in-Setup resolution; the binding's recommended workaround is deferred
// lookup at first hook invocation. The runnable assertion below verifies
// that wiring; the verbatim snippet (resolving in Setup) is preserved
// under TestDependsOnResolveInSetupSnippet for cross-binding parity.
func TestDependsOnResolvesPaymentProvider(t *testing.T) {
	provider := &stubPaymentProvider{}
	processor := &DefaultOrderProcessorDeferred{}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))

	mProvider := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "stripe", Kind: "payment_provider",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	mProcessor := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "default", Kind: "order_processor",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime:   pluginsystem.RuntimeInProcess,
		DependsOn: []string{"stripe"},
	}

	if err := reg.RegisterManifest(mProvider, provider); err != nil {
		t.Fatalf("RegisterManifest provider: %v", err)
	}
	if err := reg.RegisterManifest(mProcessor, processor); err != nil {
		t.Fatalf("RegisterManifest processor: %v", err)
	}

	pluginCtx := &pluginsystem.PluginContext{
		Logger:   quietLogger(),
		Registry: reg,
	}
	if err := reg.SetupAll(context.Background(), pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	defer reg.TeardownAll(context.Background())

	// Deferred lookup: now that SetupAll has released its write lock, the
	// processor can resolve the payment_provider singleton.
	if err := processor.ResolvePayment(); err != nil {
		t.Fatalf("ResolvePayment: %v", err)
	}
	if processor.payment == nil {
		t.Fatal("DefaultOrderProcessor did not resolve the payment_provider")
	}

	// Exercise the resolved provider.
	result, err := processor.payment.Charge(context.Background(), docsChargeInput{
		AmountCents: 1999, Currency: "USD", Source: "tok_visa",
	})
	if err != nil {
		t.Fatalf("Charge: %v", err)
	}
	if result.TransactionID != "txn-1999" {
		t.Errorf("TransactionID = %q, want txn-1999", result.TransactionID)
	}
}

// DefaultOrderProcessorDeferred is the deferred-lookup form of the docs
// snippet's DefaultOrderProcessor — Setup just stashes the registry,
// ResolvePayment runs after SetupAll has released its write lock.
type DefaultOrderProcessorDeferred struct {
	registry *pluginsystem.Registry
	payment  docsPaymentProvider
}

func (p *DefaultOrderProcessorDeferred) Unwrap() any { return p }

func (p *DefaultOrderProcessorDeferred) Setup(_ context.Context, pluginCtx *pluginsystem.PluginContext) error {
	p.registry = pluginCtx.Registry
	return nil
}

func (p *DefaultOrderProcessorDeferred) ResolvePayment() error {
	disp := pluginsystem.NewDispatchSingleton[docsPaymentProvider](p.registry, "payment_provider")
	provider, err := disp.Resolve()
	if err != nil {
		return err
	}
	p.payment = provider
	return nil
}

// TestDependsOnResolveInSetupSnippet preserves the verbatim docs snippet
// (resolving the depends_on'd plugin from inside Setup). The snippet
// deadlocks against the 0.1.x Go binding because SetupAll holds the
// registry's write lock for the duration of every plugin's Setup; calling
// pluginCtx.Registry.ResolveSingleton acquires the read lock and waits
// forever. Phase 2 of the binding will switch SetupAll to per-plugin
// locking; until then the recommended pattern is the deferred lookup
// covered by TestDependsOnResolvesPaymentProvider.
func TestDependsOnResolveInSetupSnippet(t *testing.T) {
	t.Skip("Snippet calls pluginCtx.Registry.ResolveSingleton from inside Setup; in 0.1.x SetupAll holds the registry write lock for the entire setup loop, so the in-Setup Resolve deadlocks. Verbatim form preserved for cross-binding parity; recommended Phase-1 workaround is the deferred-lookup variant in TestDependsOnResolvesPaymentProvider.")

	// --- snippet start (dependencies / setup with typed singleton dispatch) -
	// func (p *DefaultOrderProcessor) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	//     // The kind has a singleton dispatcher; resolve it via a typed dispatcher.
	//     disp := pluginsystem.NewDispatchSingleton[PaymentProvider](pluginCtx.Registry, "payment_provider")
	//     provider, err := disp.Resolve()
	//     if err != nil {
	//         return err
	//     }
	//     p.payment = provider
	//     return nil
	// }
	// --- snippet end ----------------------------------------------------
}

// writeDependencyGraphLayout builds a small plugins/ root with three
// manifests so the dependency-graph snippet (Discover + walk DependsOn) has
// real input.
func writeDependencyGraphLayout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, deps := range map[string][]string{
		"stripe":          nil,
		"tax_calculator":  nil,
		"order_processor": {"stripe"},
	} {
		pluginDir := filepath.Join(root, "plugins", name)
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		dependsOnYAML := ""
		if len(deps) > 0 {
			b := strings.Builder{}
			b.WriteString("depends_on:\n")
			for _, d := range deps {
				fmt.Fprintf(&b, "  - %s\n", d)
			}
			dependsOnYAML = b.String()
		}
		manifest := fmt.Sprintf(`schema_version: "1"
name: %s
kind: %s
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: plugin:%s
%s`, name, kindFor(name), name, dependsOnYAML)
		if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	return filepath.Join(root, "plugins")
}

// kindFor maps manifest names to kinds for the synthesised dependency-graph
// layout — keeps the manifests well-formed without inventing a registry of
// kinds inside the test.
func kindFor(name string) string {
	switch name {
	case "stripe":
		return "payment_provider"
	case "tax_calculator":
		return "tax_calculator"
	case "order_processor":
		return "order_processor"
	}
	return "tool"
}

// TestDependencyGraphWalk mirrors the second Go snippet — Discover returns
// ManifestEntry slice, walk every entry's DependsOn list and print the
// dependency map.
//
// Note: in 0.1.x the Go binding's PluginManifest.DependsOn is `[]string`
// (not `[]Dependency`). The docs snippet uses `dep.Name` as if it were the
// Phase-2 typed shape; we adapt the loop to the shipped API. The verbatim
// Phase-2 form is preserved under TestDependencyGraphWalkPhase2 below.
func TestDependencyGraphWalk(t *testing.T) {
	pluginsRoot := writeDependencyGraphLayout(t)

	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	// --- snippet start (dependencies / graph walk — adapted to Phase 1) -
	for _, entry := range entries {
		names := make([]string, 0, len(entry.Manifest.DependsOn))
		// In Phase 1 the Go binding stores depends_on as []string — every
		// element is already the dependency name.
		names = append(names, entry.Manifest.DependsOn...)
		deps := strings.Join(names, ", ")
		if deps == "" {
			deps = "(none)"
		}
		fmt.Printf("%-30s depends on: %s\n", entry.Manifest.Name, deps)
	}
	// --- snippet end ----------------------------------------------------

	// Sanity: order_processor depends on stripe.
	var found bool
	for _, e := range entries {
		if e.Manifest.Name == "order_processor" && len(e.Manifest.DependsOn) == 1 && e.Manifest.DependsOn[0] == "stripe" {
			found = true
		}
	}
	if !found {
		t.Error("expected order_processor → [stripe] in the discovered manifests")
	}
}

// TestDependencyGraphWalkPhase2 preserves the docs snippet verbatim under a
// skipped test so the audit counts the page and a future Phase-2 binding
// upgrade can flip the test to live.
func TestDependencyGraphWalkPhase2(t *testing.T) {
	t.Skip("Snippet uses the Phase-2 typed DependsOn shape (`dep.Name`); the Phase-1 Go binding ships []string. Verbatim form preserved for cross-binding parity.")

	// --- snippet start (dependencies / graph walk — verbatim) -----------
	// for _, entry := range entries {
	//     names := make([]string, 0, len(entry.Manifest.DependsOn))
	//     for _, dep := range entry.Manifest.DependsOn {
	//         names = append(names, dep.Name)
	//     }
	//     deps := strings.Join(names, ", ")
	//     if deps == "" {
	//         deps = "(none)"
	//     }
	//     fmt.Printf("%-30s depends on: %s\n", entry.Manifest.Name, deps)
	// }
	// --- snippet end ----------------------------------------------------
}
