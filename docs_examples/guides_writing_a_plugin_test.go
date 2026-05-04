// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/writing-a-plugin.mdx`.
//
// Mirrors three Go TabItems: the FixedChunker plugin shape (Setup +
// Chunk + Teardown), the local-verification harness that runs it
// through the registry lifecycle, and the manifest-only contract test.
// The "Contract tests" prose flags `run_contract_suite` as Python-only
// for Phase 1 — we keep parity by exercising LoadManifestFromFile +
// Validate(), which is the snippet that ships in the Go TabItem.

package docs_examples_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// FixedChunkerPiece is the Chunk struct from the docs snippet (kept
// outside the test to mirror the package-level `type Chunk struct` in
// the guide). We rename to FixedChunkerPiece to avoid colliding with
// any future helper named Chunk in the docs_examples package.
type FixedChunkerPiece struct {
	Text   string
	Offset int
}

// FixedChunker mirrors the docs snippet — splits text into pieces of a
// fixed length. Implements SetupPlugin + TeardownPlugin + Unwrap so
// the registry sees it as a Plugin and runs its lifecycle.
type FixedChunker struct {
	resources pluginsystem.Resources
}

func (c *FixedChunker) Unwrap() any { return c }

// --- snippet start (writing-a-plugin / implementation) ----------------
func (c *FixedChunker) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	c.resources = pluginCtx.Resources
	return nil
}

func (c *FixedChunker) Chunk(text string, maxSize int) ([]FixedChunkerPiece, error) {
	if maxSize <= 0 {
		return nil, errors.New("maxSize must be positive")
	}
	chunks := make([]FixedChunkerPiece, 0, len(text)/maxSize+1)
	for i := 0; i < len(text); i += maxSize {
		end := i + maxSize
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, FixedChunkerPiece{Text: text[i:end], Offset: i})
	}
	return chunks, nil
}

func (c *FixedChunker) Teardown(ctx context.Context) error {
	return nil
}

// --- snippet end ------------------------------------------------------

// writeFixedChunkerManifest materialises the docs `dagstack.toml`
// minus the Phase-2-only fields (resources / execution_model on the
// docs page point at python-binding-only knobs; the Go binding accepts
// them but they are not load-bearing for this test). Returns the
// absolute plugins root.
func writeFixedChunkerManifest(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	pluginDir := filepath.Join(root, "plugins", "fixed-chunker")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	manifest := `schema_version: "1"
name: fixed
kind: chunker
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: plugin:FixedChunker
execution_model: sync
`
	manifestPath := filepath.Join(pluginDir, "dagstack.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return filepath.Join(root, "plugins")
}

// TestFixedChunkerLifespan mirrors the "Local verification" Go snippet.
// The original snippet uses NewDispatchSingleton[*fixed.FixedChunker];
// the test reaches the same conclusion via Resolve("fixed") + Unwrap()
// because the Go test package cannot import "github.com/your-org/..."
// — the docs use that import as a placeholder for "your plugin
// module" and the chunker definition lives in this test file.
func TestFixedChunkerLifespan(t *testing.T) {
	pluginsRoot := writeFixedChunkerManifest(t)

	chunker := &FixedChunker{}
	buildPlugin := func(_ *pluginsystem.PluginManifest) pluginsystem.Plugin {
		return chunker
	}

	// --- snippet start (writing-a-plugin / local verification) -------
	ctx := context.Background()

	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		// The discoverer reads the manifest; the host binds an instance.
		plugin := buildPlugin(entry.Manifest)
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

	disp := pluginsystem.NewDispatchSingleton[*FixedChunker](reg, "chunker")
	resolved, err := disp.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	pieces, _ := resolved.Chunk("Hello, dagstack!", 5)
	// pieces = ["Hello", ", dag", "stack", "!"]
	// --- snippet end ----------------------------------------------------

	want := []string{"Hello", ", dag", "stack", "!"}
	if len(pieces) != len(want) {
		t.Fatalf("len(pieces) = %d, want %d", len(pieces), len(want))
	}
	for i, p := range pieces {
		if p.Text != want[i] {
			t.Errorf("pieces[%d].Text = %q, want %q", i, p.Text, want[i])
		}
	}
}

// TestFixedChunkerManifestValid mirrors the "Contract tests" Go snippet
// — load the manifest, validate it. The full contract suite is
// Python-only for Phase 1 (an explicit `:::info` callout in the docs);
// the Go TabItem ships the manifest-validation idiom and that is what
// the test exercises.
func TestFixedChunkerManifestValid(t *testing.T) {
	pluginsRoot := writeFixedChunkerManifest(t)
	manifestPath := filepath.Join(pluginsRoot, "fixed-chunker", "dagstack.yaml")

	// --- snippet start (writing-a-plugin / contract tests) ------------
	manifest, err := pluginsystem.LoadManifestFromFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := manifest.Validate(); err != nil {
		t.Fatalf("manifest validation failed: %v", err)
	}
	// --- snippet end ----------------------------------------------------

	if manifest.Kind != "chunker" {
		t.Errorf("Kind = %q, want chunker", manifest.Kind)
	}
	if manifest.Name != "fixed" {
		t.Errorf("Name = %q, want fixed", manifest.Name)
	}
}

// TestFixedChunkerInvalidMaxSize verifies the implementation snippet's
// error path — Chunk with a non-positive maxSize returns an error
// (matches the `if maxSize <= 0 { return nil, errors.New(...) }` in
// the snippet body).
func TestFixedChunkerInvalidMaxSize(t *testing.T) {
	chunker := &FixedChunker{}
	if _, err := chunker.Chunk("anything", 0); err == nil {
		t.Error("Chunk(_, 0) returned nil error — snippet contract requires a non-positive guard")
	}
	if _, err := chunker.Chunk("anything", -1); err == nil {
		t.Error("Chunk(_, -1) returned nil error — snippet contract requires a non-positive guard")
	}
}
