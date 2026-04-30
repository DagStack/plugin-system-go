// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/spec/adr/0006-discovery.mdx`.
//
// ADR-0006 normatively defines folder-based discovery. The Go TabItem
// ships a complete main.go-style snippet:
//
//   1. Discover("plugins/")  — first tree.
//   2. Discover("~/.config/my-app/plugins/") — optional second tree.
//   3. NewRegistry + RegisterManifest loop.
//   4. SetupAll(ctx, pluginCtx).
//
// Plus the page's `:::info` admonition that explicitly contrasts with
// Python's importlib model: "The Go binding's Discover returns parsed
// ManifestEntry values; it does not dynamically link plugin code … the host
// maps each manifest's entry_point to a constructor it knows about and
// calls Registry.RegisterManifest(entry.Manifest, plugin)."
//
// The smoke test mirrors the snippet end-to-end — two plugin trees,
// concatenated entries, single registry, real SetupAll.

package docs_examples_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// writeADR0006Tree materialises a two-plugin tree at <root>/plugins. Each
// plugin is a no-op echo placeholder; the test only cares about discovery
// + registration plumbing.
func writeADR0006Tree(t *testing.T, root, dirName string, names ...string) string {
	t.Helper()
	for _, n := range names {
		pluginDir := filepath.Join(root, dirName, n)
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		manifest := `schema_version: "1"
name: ` + n + `
kind: tool
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: plugin:Echo
`
		if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	return filepath.Join(root, dirName)
}

// TestADR0006DiscoverConcatenateRegister mirrors the snippet end-to-end —
// two trees, concatenated entries, register every entry against a freshly
// constructed plugin instance, run SetupAll.
func TestADR0006DiscoverConcatenateRegister(t *testing.T) {
	root := t.TempDir()
	plugins := writeADR0006Tree(t, root, "plugins", "alpha", "beta")
	userPlugins := writeADR0006Tree(t, root, "user-plugins", "gamma")

	// constructPlugin mirrors the snippet's host-side constructor — the
	// host owns plugin construction and looks up the constructor by
	// entry.Manifest.Name (or entry.Manifest.EntryPoint).
	constructPlugin := func(_ *pluginsystem.PluginManifest) pluginsystem.Plugin {
		return &echoTool{}
	}

	// --- snippet start (adr-0006 / discover + register loop) ------------
	entries, err := pluginsystem.Discover(plugins)
	if err != nil {
		t.Fatal(err)
	}

	// Optional second tree — entries from multiple Discover calls flow into
	// the same Registry. The Phase 1 binding does not ship a separate
	// Merge() helper; concatenate the entry slices and register them in one
	// pass instead.
	userEntries, _ := pluginsystem.Discover(userPlugins)
	entries = append(entries, userEntries...)

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		// The host owns plugin construction: lookup the constructor by
		// entry.Manifest.Name (or by entry.Manifest.EntryPoint as an opaque
		// identifier) and instantiate the Plugin in-process.
		plugin := constructPlugin(entry.Manifest)
		if err := reg.RegisterManifest(entry.Manifest, plugin); err != nil {
			t.Fatal(err)
		}
	}

	pluginCtx := &pluginsystem.PluginContext{
		Logger:   quietLogger(),
		Registry: reg,
	}
	if err := reg.SetupAll(context.Background(), pluginCtx); err != nil {
		t.Fatal(err)
	}
	// --- snippet end ----------------------------------------------------

	defer reg.TeardownAll(context.Background())

	if got := len(entries); got != 3 {
		t.Errorf("len(entries) = %d, want 3 (alpha, beta, gamma)", got)
	}
	if got := len(reg.ListManifests()); got != 3 {
		t.Errorf("registry has %d manifests, want 3", got)
	}
}

// TestADR0006ManifestEntryShape is a compile-time smoke check — the
// snippet relies on `entry.Manifest.Name` and `entry.Manifest.EntryPoint`
// being public fields on PluginManifest (the page's `:::info` admonition
// explicitly calls out the latter).
func TestADR0006ManifestEntryShape(t *testing.T) {
	var entry pluginsystem.ManifestEntry
	if entry.Manifest != nil {
		// Compile-time only: assert the documented field selectors exist.
		_ = entry.Manifest.Name
		_ = entry.Manifest.EntryPoint
	}
}
