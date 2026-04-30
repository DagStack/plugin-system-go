// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0004-hookspec.mdx`.
//
// ADR-0004 normatively defines the hookspec / kind-contract mechanism. The
// Go TabItem ships an *emitted* artefact:
//
//   // Automatically generated from kinds/tool/v1.yaml
//   // Do not edit by hand.
//   package tool
//
//   type ExecuteInput struct { ... }
//   type ExecuteOutput struct { ... }
//   type ToolPlugin interface {
//       GetSchema() ([]map[string]any, error)
//       Execute(input ExecuteInput) (ExecuteOutput, error)
//   }
//
// This is a *generated* file in a downstream consumer (`plugin-system-go/
// generated/kinds/tool/v1/tool.go`); the binding itself does not ship a
// kind-specific package. The snippet shows what the codegen *should*
// produce — the codegen lives in the spec repo, not in this binding.
//
// The smoke test mirrors the snippet's *shape* — declares an analogous
// `ToolPlugin` kind contract in the test package and verifies the
// declared shape compiles and round-trips through the binding's Plugin
// interface.

package docs_examples_test

import (
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// --- snippet start (adr-0004 / emitted tool kind contract) -------------
// (mirrors the *shape* of the emitted artefact; the codegen lives in the
// spec repo, not in this binding.)

type adr0004ExecuteInput struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type adr0004ExecuteOutput struct {
	Result    any `json:"result"`
	ElapsedMs int `json:"elapsed_ms"`
}

type adr0004ToolPlugin interface {
	// broadcast_collect
	GetSchema() ([]map[string]any, error)

	// singleton
	Execute(input adr0004ExecuteInput) (adr0004ExecuteOutput, error)
}

// --- snippet end --------------------------------------------------------

// adr0004ConcreteTool implements the kind contract above plus
// pluginsystem.Plugin so the binding can register it.
type adr0004ConcreteTool struct{}

func (t *adr0004ConcreteTool) Unwrap() any { return t }

func (t *adr0004ConcreteTool) GetSchema() ([]map[string]any, error) {
	return []map[string]any{{"name": "echo", "schema": "string"}}, nil
}

func (t *adr0004ConcreteTool) Execute(input adr0004ExecuteInput) (adr0004ExecuteOutput, error) {
	return adr0004ExecuteOutput{Result: input.Name, ElapsedMs: 1}, nil
}

// TestADR0004HookspecKindContract smoke-tests the snippet's emitted-shape
// — a concrete plugin satisfies both the kind contract and the Plugin
// interface, and the typed dispatcher narrows to the kind contract.
func TestADR0004HookspecKindContract(t *testing.T) {
	var _ adr0004ToolPlugin = (*adr0004ConcreteTool)(nil)
	var _ pluginsystem.Plugin = (*adr0004ConcreteTool)(nil)

	tool := &adr0004ConcreteTool{}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "echo", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := reg.RegisterManifest(manifest, tool); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	disp := pluginsystem.NewDispatchSingleton[adr0004ToolPlugin](reg, "tool")
	resolved, err := disp.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	out, err := resolved.Execute(adr0004ExecuteInput{Name: "ping"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Result != "ping" {
		t.Errorf("Result = %v, want ping", out.Result)
	}
}
