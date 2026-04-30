// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/intro.mdx`.
//
// Each `Test...` mirrors one `<TabItem value="go">` code block from the
// page. Snippets between `// --- snippet start ---` /
// `// --- snippet end ---` are copied verbatim from the MDX (with leading
// indentation normalised). Imports are hoisted to the top of the file
// because Go modules require single-import-block layout.

package docs_examples_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// quietLogger silences the slog output during tests so the harness only
// reports its own assertions.
func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// echoTool is the canonical Phase 0 echo plugin used in the docs intro
// snippets. Implements the optional Setup/Teardown lifecycle and Unwrap.
type echoTool struct {
	setupCalls    int
	teardownCalls int
}

func (e *echoTool) Unwrap() any { return e }

func (e *echoTool) Setup(_ context.Context, _ *pluginsystem.PluginContext) error {
	e.setupCalls++
	return nil
}

func (e *echoTool) Teardown(_ context.Context) error {
	e.teardownCalls++
	return nil
}

// writeEchoManifest materialises a single-plugin layout under tmp/plugins/echo
// matching the docs intro page (see ADR-0006 §2 for the entry-point loading
// model). Returns the absolute path to the plugins directory.
func writeEchoManifest(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	plugins := filepath.Join(root, "plugins", "echo")
	if err := os.MkdirAll(plugins, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	// The Go binding parses every manifest file (regardless of `.toml` /
	// `.yaml` extension) through the YAML loader in Phase 0; a dedicated
	// TOML loader lands in Phase 2. The Go docs page therefore shows
	// `dagstack.yaml` for runnable examples even though the language-neutral
	// spec name is `dagstack.toml` — see `discovery.go::ManifestFileNames`.
	// `core_version` is the canonical field name across all bindings
	// (spec-level fix landed in `dagstack/plugin-system-spec` PR #8;
	// Python binding aligned in PR #34). Both bindings parse the same
	// string — Python as a PEP 440 specifier, Go as a SemVer range.
	manifest := `schema_version: "1"
name: echo
kind: tool
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: echo:EchoTool
`
	if err := os.WriteFile(filepath.Join(plugins, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return filepath.Join(root, "plugins")
}

// TestQuickStartLifespan mirrors the canonical Quick-start snippet from
// `intro.mdx` — Discover → NewRegistry → RegisterManifest → SetupAll →
// TeardownAll. The snippet body lives between the markers; setup/cleanup
// outside the markers is harness boilerplate.
func TestQuickStartLifespan(t *testing.T) {
	pluginsRoot := writeEchoManifest(t)

	plugin := &echoTool{}

	// --- snippet start (intro / run it) ---------------------------------
	ctx := context.Background()

	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		if err := reg.RegisterManifest(entry.Manifest, plugin); err != nil {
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
	defer reg.TeardownAll(ctx)

	manifests := reg.ListManifests()
	// --- snippet end ----------------------------------------------------

	if len(manifests) != 1 {
		t.Fatalf("ListManifests = %d entries, want 1", len(manifests))
	}
	if got := manifests[0].Name; got != "echo" {
		t.Errorf("manifest name = %q, want %q", got, "echo")
	}
	if plugin.setupCalls != 1 {
		t.Errorf("setupCalls = %d, want 1", plugin.setupCalls)
	}
}

// TestPluginLookupByName mirrors the "Looking up a plugin" example —
// `Resolve(name)` returns the plugin singleton.
func TestPluginLookupByName(t *testing.T) {
	pluginsRoot := writeEchoManifest(t)

	plugin := &echoTool{}

	ctx := context.Background()
	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		if err := reg.RegisterManifest(entry.Manifest, plugin); err != nil {
			t.Fatalf("RegisterManifest: %v", err)
		}
	}
	pluginCtx := &pluginsystem.PluginContext{Logger: quietLogger(), Registry: reg}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	defer reg.TeardownAll(ctx)

	// --- snippet start (intro / lookup) ---------------------------------
	echo, err := reg.Resolve("echo")
	if err != nil {
		t.Fatalf("Resolve(\"echo\"): %v", err)
	}
	// --- snippet end ----------------------------------------------------

	if echo == nil {
		t.Fatal("Resolve returned a nil plugin")
	}
	// Underlying domain object is what the application interacts with.
	if echo.Unwrap() == nil {
		t.Fatal("Unwrap() returned nil — the snippet expects a real underlying object")
	}
}

// TestSentinelErrorMatching mirrors the "Catching errors" snippet —
// `errors.Is(err, pluginsystem.ErrManifestInvalid)` after registering an
// invalid manifest.
func TestSentinelErrorMatching(t *testing.T) {
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))

	// --- snippet start (intro / catching errors) -----------------------
	err := reg.RegisterManifest(nil, nil)
	switch {
	case errors.Is(err, pluginsystem.ErrManifestInvalid):
		// Real path the snippet exercises — invalid manifest
		// returns an error wrapping ErrManifestInvalid.
	case errors.Is(err, pluginsystem.ErrPluginRegistry):
		// The sentinel taxonomy is a tree; the base sentinel is
		// the catch-all.
	}
	// --- snippet end ----------------------------------------------------

	if err == nil {
		t.Fatal("RegisterManifest(nil, nil) must error — used as the snippet's failure case")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}
