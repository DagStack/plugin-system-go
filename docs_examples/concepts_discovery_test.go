// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/concepts/discovery.mdx`.
//
// Mirrors two Go TabItems: the basic Discover/SetupAll pipeline and
// the WithExclude/DefaultIgnoreDirs override snippet. We do not mirror
// the Phase 2 `:::warning` admonitions (multi-root merge, override) —
// they are explicit "not yet" callouts.

package docs_examples_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// writeNamedManifest materialises a single plugin folder with the
// requested name. Used to populate a tmp tree under several
// subdirectories (some legitimate, some excluded).
func writeNamedManifest(t *testing.T, dir string, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll %s: %v", dir, err)
	}
	manifest := `schema_version: "1"
name: ` + name + `
kind: tool
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
entry_point: plugin:Tool
`
	if err := os.WriteFile(filepath.Join(dir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

// TestDiscoveryCallingDiscover mirrors the "Calling discovery" Go
// snippet — Discover → NewRegistry → register each entry → SetupAll.
func TestDiscoveryCallingDiscover(t *testing.T) {
	root := t.TempDir()
	pluginsRoot := filepath.Join(root, "plugins")
	writeNamedManifest(t, filepath.Join(pluginsRoot, "alpha"), "alpha")
	writeNamedManifest(t, filepath.Join(pluginsRoot, "beta"), "beta")

	buildPlugin := func(_ *pluginsystem.PluginManifest) pluginsystem.Plugin {
		// Fresh wrapper per call so each registration owns its instance.
		return &echoTool{}
	}

	// --- snippet start (discovery / calling discover) -----------------
	ctx := context.Background()

	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		if err := reg.RegisterManifest(entry.Manifest, buildPlugin(entry.Manifest)); err != nil {
			t.Fatalf("RegisterManifest: %v", err)
		}
	}

	pluginCtx := &pluginsystem.PluginContext{
		Logger:   slog.Default(),
		Registry: reg,
	}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	// --- snippet end ----------------------------------------------------
	defer reg.TeardownAll(ctx)

	manifests := reg.ListManifests()
	names := make([]string, 0, len(manifests))
	for _, m := range manifests {
		names = append(names, m.Name)
	}
	sort.Strings(names)
	if got, want := len(names), 2; got != want {
		t.Fatalf("len(manifests) = %d, want %d", got, want)
	}
	if names[0] != "alpha" || names[1] != "beta" {
		t.Errorf("manifests = %v, want [alpha beta]", names)
	}
}

// TestDiscoveryWithExclude mirrors the "Ignored paths" Go snippet —
// WithExclude(append(DefaultIgnoreDirs, "experimental", "drafts")...)
// keeps the default skip-list and adds extra folders.
func TestDiscoveryWithExclude(t *testing.T) {
	root := t.TempDir()
	pluginsRoot := filepath.Join(root, "plugins")

	// Production plugin — should be discovered.
	writeNamedManifest(t, filepath.Join(pluginsRoot, "production"), "production")
	// "experimental" and "drafts" are passed to WithExclude — must NOT be
	// discovered. node_modules is a built-in DefaultIgnoreDirs entry —
	// also must NOT be discovered (we re-pass DefaultIgnoreDirs alongside
	// the new names, mirroring the snippet).
	writeNamedManifest(t, filepath.Join(pluginsRoot, "experimental"), "experimental")
	writeNamedManifest(t, filepath.Join(pluginsRoot, "drafts"), "drafts")
	writeNamedManifest(t, filepath.Join(pluginsRoot, "node_modules"), "fromnode")

	// --- snippet start (discovery / ignored paths) --------------------
	entries, err := pluginsystem.Discover(pluginsRoot,
		pluginsystem.WithExclude(append(pluginsystem.DefaultIgnoreDirs, "experimental", "drafts")...),
	)
	// --- snippet end ----------------------------------------------------

	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	got := make([]string, 0, len(entries))
	for _, e := range entries {
		got = append(got, e.Manifest.Name)
	}
	sort.Strings(got)
	want := []string{"production"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("entries = %v, want %v", got, want)
	}

	// Sanity: DefaultIgnoreDirs is the documented constant name (slice
	// per the Go API; the spec calls it DEFAULT_IGNORE in Python).
	if len(pluginsystem.DefaultIgnoreDirs) == 0 {
		t.Error("DefaultIgnoreDirs is empty — expected at least vendor/node_modules/.git")
	}
}
