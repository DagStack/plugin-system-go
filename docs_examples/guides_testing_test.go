// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/testing.mdx`.
//
// Three Go TabItems live on the page (separated by `:::info` admonitions
// that flag Phase-2-only territory):
//
// 1. Unit tests — test fixtures construct a *PluginContext directly with a
//    custom Resources implementation that satisfies `Resources.Get(name)`.
// 2. Manifest contract tests — `LoadManifestFromFile` + `Manifest.Validate()`.
//    The full contract suite is Python-only in Phase 1.
// 3. Integration tests — Discover, register, SetupAll, then resolve via
//    NewDispatchSingleton[*FixedChunker]. The "Parameterised contract tests"
//    Go TabItem at the bottom exercises the same surface (Glob + Validate).
//
// All three are runnable; this test mirrors the unit-test fixture and the
// manifest-contract idiom verbatim, then asserts the plugin behaves as the
// snippet expects on real inputs.

package docs_examples_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// --- snippet start (testing / unit tests — frozenClock + testResources) -
type frozenTestingClock struct{ now time.Time }

func (c *frozenTestingClock) Now() time.Time { return c.now }

type testingResources struct {
	items map[string]any
}

func (r *testingResources) Get(name string) (any, error) {
	v, ok := r.items[name]
	if !ok {
		return nil, fmt.Errorf("resource %q not registered", name)
	}
	return v, nil
}

// --- snippet end --------------------------------------------------------

// fixedTestChunker mirrors the `fixed.FixedChunker` referenced by the
// snippet's `import fixed "github.com/your-org/plugins/fixed-chunker"`. The
// docs use that import as a placeholder for "your plugin module"; the
// chunker definition lives in this test file so the snippet runs without
// depending on a non-existent third-party module.
type fixedTestChunker struct{}

type fixedTestChunk struct {
	Text   string
	Offset int
}

func (c *fixedTestChunker) Unwrap() any { return c }

func (c *fixedTestChunker) Setup(_ context.Context, _ *pluginsystem.PluginContext) error {
	return nil
}

func (c *fixedTestChunker) Chunk(text string, maxSize int) ([]fixedTestChunk, error) {
	if maxSize <= 0 {
		return nil, fmt.Errorf("maxSize must be positive")
	}
	chunks := make([]fixedTestChunk, 0)
	for i := 0; i < len(text); i += maxSize {
		end := i + maxSize
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, fixedTestChunk{Text: text[i:end], Offset: i})
	}
	return chunks, nil
}

// --- snippet start (testing / unit tests — newPlugin fixture) -----------
func newPlugin(t *testing.T) *fixedTestChunker {
	t.Helper()
	pluginCtx := &pluginsystem.PluginContext{
		Logger:   slog.Default(),
		Registry: pluginsystem.NewRegistry(),
		Resources: &testingResources{items: map[string]any{
			"clock": &frozenTestingClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		}},
	}
	p := &fixedTestChunker{}
	if err := p.Setup(context.Background(), pluginCtx); err != nil {
		t.Fatal(err)
	}
	return p
}

// --- snippet end --------------------------------------------------------

// TestChunkEmpty mirrors the docs Go unit test — empty text yields no
// chunks.
func TestChunkEmpty(t *testing.T) {
	// --- snippet start (testing / unit tests — TestChunkEmpty body) -----
	p := newPlugin(t)
	if got, _ := p.Chunk("", 10); len(got) != 0 {
		t.Fatalf("expected empty, got %v", got)
	}
	// --- snippet end ----------------------------------------------------
}

// TestChunkSplit mirrors the docs Go unit test — split "abcdefgh" into
// ["abc", "def", "gh"].
func TestChunkSplit(t *testing.T) {
	// --- snippet start (testing / unit tests — TestChunkSplit body) -----
	p := newPlugin(t)
	got, _ := p.Chunk("abcdefgh", 3)
	if len(got) != 3 || got[0].Text != "abc" || got[2].Text != "gh" {
		t.Fatalf("unexpected chunks: %v", got)
	}
	// --- snippet end ----------------------------------------------------
}

// writeTestingChunkerManifest materialises the manifest-test fixture used by
// the contract-test snippet (`LoadManifestFromFile + Validate`).
func writeTestingChunkerManifest(t *testing.T) string {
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
	return manifestPath
}

// TestManifestValid mirrors the contract-test Go snippet — load the
// manifest, validate it. The full contract suite is Python-only in Phase 1
// (called out as a `:::info` admonition on the page).
func TestManifestValid(t *testing.T) {
	manifestPath := writeTestingChunkerManifest(t)

	// --- snippet start (testing / contract tests — TestManifestValid) ---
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
}

// TestAllPluginsManifestValid mirrors the parameterised-contract Go snippet —
// glob every plugin manifest and validate each one. We seed two manifests
// under a shared root so the loop has more than one entry.
func TestAllPluginsManifestValid(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		pluginDir := filepath.Join(root, "plugins", name)
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		manifest := fmt.Sprintf(`schema_version: "1"
name: %s
kind: chunker
kind_api_version: "1"
core_version: ">=0.1.0,<1.0.0"
runtime: in_process
license: Apache-2.0
entry_point: plugin:Chunker
`, name)
		if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	// --- snippet start (testing / parameterised contract tests) ---------
	// (uses dagstack.yaml glob — the Go binding's manifest extension)
	paths, _ := filepath.Glob(filepath.Join(root, "plugins", "*", "dagstack.yaml"))
	for _, p := range paths {
		p := p
		t.Run(filepath.Base(filepath.Dir(p)), func(t *testing.T) {
			manifest, err := pluginsystem.LoadManifestFromFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := manifest.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
	// --- snippet end ----------------------------------------------------

	if len(paths) != 2 {
		t.Errorf("len(paths) = %d, want 2", len(paths))
	}
}

// TestIntegrationChunkerEndToEnd mirrors the integration-test Go snippet —
// Discover, register, SetupAll, resolve the singleton, exercise the domain
// method.
func TestIntegrationChunkerEndToEnd(t *testing.T) {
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
`
	if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	pluginsRoot := filepath.Join(root, "plugins")

	// --- snippet start (testing / integration test) ---------------------
	ctx := context.Background()

	entries, err := pluginsystem.Discover(pluginsRoot)
	if err != nil {
		t.Fatal(err)
	}

	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	for _, entry := range entries {
		// `buildPlugin` in the docs returns a kind-specific instance; here
		// every entry is the FixedChunker so the closure is trivial.
		plugin := &fixedTestChunker{}
		if err := reg.RegisterManifest(entry.Manifest, plugin); err != nil {
			t.Fatal(err)
		}
	}

	pluginCtx := &pluginsystem.PluginContext{
		Logger:   slog.Default(),
		Registry: reg,
	}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatal(err)
	}
	defer reg.TeardownAll(ctx)

	disp := pluginsystem.NewDispatchSingleton[*fixedTestChunker](reg, "chunker")
	chunker, err := disp.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	result, _ := chunker.Chunk("Hello, dagstack!", 5)
	if len(result) != 4 {
		t.Fatalf("expected 4 chunks, got %d", len(result))
	}
	// --- snippet end ----------------------------------------------------
}
