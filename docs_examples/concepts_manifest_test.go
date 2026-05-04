// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/concepts/manifest.mdx`.
//
// Mirrors the "Validation" Go TabItem — LoadManifestFromFile +
// manifest.Validate(). The Go binding parses every manifest filename
// through the YAML loader (see discovery.ManifestFileNames); the test
// uses dagstack.yaml so the snippet is genuinely runnable.

package docs_examples_test

import (
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// TestManifestLoadAndValidate mirrors the validation snippet — read a
// manifest from disk, call Validate(), assert the result.
func TestManifestLoadAndValidate(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "plugins", "my-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	// The minimal manifest from `concepts/manifest.mdx` rendered as YAML.
	// `core_version` is the canonical field name (spec PR #8 + python PR #34).
	manifest := `schema_version: "1"
name: my-plugin
kind: tool
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: plugin:MyPlugin
`
	manifestPath := filepath.Join(pluginDir, "dagstack.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// --- snippet start (manifest / validation) -------------------------
	// NB: the docs snippet passes "plugins/my-plugin/dagstack.toml"; the
	// Go binding parses every manifest filename through the YAML loader
	// (the dedicated TOML loader lands in Phase 2 — see
	// discovery.go::ManifestFileNames). The test substitutes a real
	// on-disk path so the snippet is genuinely exercised.
	manifestObj, err := pluginsystem.LoadManifestFromFile(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifestFromFile: %v", err)
	}
	if err := manifestObj.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	// --- snippet end ----------------------------------------------------

	if manifestObj.Name != "my-plugin" {
		t.Errorf("Name = %q, want my-plugin", manifestObj.Name)
	}
	if manifestObj.Kind != "tool" {
		t.Errorf("Kind = %q, want tool", manifestObj.Kind)
	}
	if manifestObj.Runtime != pluginsystem.RuntimeInProcess {
		t.Errorf("Runtime = %q, want in_process", manifestObj.Runtime)
	}
	if manifestObj.CoreVersion != ">=0.1.0,<1.0.0" {
		t.Errorf("CoreVersion = %q, want >=0.1.0,<1.0.0", manifestObj.CoreVersion)
	}
	if manifestObj.EntryPoint != "plugin:MyPlugin" {
		t.Errorf("EntryPoint = %q, want plugin:MyPlugin", manifestObj.EntryPoint)
	}
}
