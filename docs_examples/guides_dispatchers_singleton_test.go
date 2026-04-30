// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dispatchers/singleton.mdx`.
//
// The page mounts a fully-fledged singleton walkthrough:
// declare a `payment_provider` kind with a `charge` hook → write two
// implementations (stripe / internal) → resolve the active one through
// `NewDispatchSingleton[PaymentProvider]`. The Go TabItems also reference a
// kind contract (`type PaymentProvider interface { Charge(...) }`) and a
// kind-specific YAML hookspec — both are application-level surfaces that
// the consumer registers, not the binding itself.
//
// The skip is therefore the principled mirror of the page: the *behaviour*
// of singleton resolution by priority is already covered by
// `concepts_dispatch_test.go::TestSingletonViaResolveSingleton`. This page's
// snippets demonstrate the application-side kind contract on top of that
// behaviour, which needs a full kind-contract harness.
//
// The verbatim snippets are preserved between markers so a future testing
// infrastructure follow-up can flip the test to live without re-reading the
// MDX page.

package docs_examples_test

import (
	"testing"
)

// TestSingletonGuideStripeKindContract preserves the page's
// "Step 2 / Stripe / plugin.go" Go snippet. The snippet declares
// `type StripeProvider struct{}` plus `Setup` / `Charge` against the
// application's `PaymentProvider` interface and `ChargeInput` /
// `ChargeOutput` types.
func TestSingletonGuideStripeKindContract(t *testing.T) {
	t.Skip("Snippet uses a custom kind whose hookspec (PaymentProvider, ChargeInput, ChargeOutput) is registered by the consumer application; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (singleton / stripe plugin) ----------------------
	// package stripe
	//
	// import (
	//     "context"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// type StripeProvider struct{}
	//
	// func (p *StripeProvider) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	//     return nil
	// }
	//
	// func (p *StripeProvider) Charge(ctx context.Context, input ChargeInput) (ChargeOutput, error) {
	//     // ...
	//     return ChargeOutput{}, nil
	// }
	// --- snippet end ----------------------------------------------------
}

// TestSingletonGuideTypedDispatcherCall preserves the "Step 4 / The call"
// Go snippet — `NewDispatchSingleton[PaymentProvider]` plus a typed Charge
// invocation against the resolved interface.
func TestSingletonGuideTypedDispatcherCall(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (PaymentProvider with Charge) registered by the consumer application; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (singleton / typed dispatch) ---------------------
	// import (
	//     "context"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// disp := pluginsystem.NewDispatchSingleton[PaymentProvider](reg, "payment_provider")
	// payment, err := disp.Resolve()
	// if err != nil {
	//     return err
	// }
	// resp, err := payment.Charge(context.Background(), ChargeInput{
	//     AmountCents: 1999,
	//     Currency:    "USD",
	//     Source:      "tok_visa",
	// })
	// --- snippet end ----------------------------------------------------
}

// TestSingletonGuideExplicitName preserves the "Picking a specific plugin
// explicitly" Go snippet — `reg.ResolveSingleton(kind)` returns the active
// plugin without going through the typed dispatcher.
func TestSingletonGuideExplicitName(t *testing.T) {
	t.Skip("Snippet uses a custom PaymentProvider interface registered by the consumer application; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (singleton / explicit name) ----------------------
	// plugin, err := reg.ResolveSingleton("payment_provider")
	// // plugin.Unwrap() returns the bound instance; cast to the kind contract.
	// payment := plugin.Unwrap().(PaymentProvider)
	// --- snippet end ----------------------------------------------------
}
