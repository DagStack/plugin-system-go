// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/reference/errors.mdx`.
//
// The page documents the sentinel-error taxonomy. The Go TabItem demonstrates
// `errors.Is(err, pluginsystem.ErrXxx)` switch-style handling for both
// Discover- and SetupAll-stage errors plus per-plugin failures returned in a
// CollectResult.Err field. The test mirrors the runnable parts: Discover with
// an invalid manifest must wrap ErrManifestInvalid; the catch-all sentinel
// ErrPluginRegistry wraps every concrete sentinel.

package docs_examples_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// writeBrokenManifest materialises a single-plugin layout whose manifest is
// missing required fields — Discover routes through LoadManifestFromFile +
// Validate, which wraps every problem under ErrManifestInvalid (and therefore
// also under ErrPluginRegistry per the Unwrap chain).
func writeBrokenManifest(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	pluginDir := filepath.Join(root, "plugins", "broken")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	// Empty manifest — every required field missing.
	manifest := `schema_version: ""
name: ""
kind: ""
`
	if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return filepath.Join(root, "plugins")
}

// TestErrorsManifestInvalidWraps mirrors the manifest-stage branch of the
// Go errors snippet — when a manifest fails to parse / validate, the
// resulting error wraps both ErrManifestInvalid and (transitively)
// ErrPluginRegistry. The page documents `errors.Is(err,
// pluginsystem.ErrXxx)` as the discrimination idiom; we exercise it on
// the same pathway the snippet shows in its discover-error switch.
//
// Implementation note: Discover itself uses continue-on-failure semantics
// for individual manifest parse failures (it logs and keeps walking) —
// so the runnable snippet uses LoadManifestFromFile to surface the
// ErrManifestInvalid wrap directly. The Discover branch in the snippet
// covers walk-level failures (root not a directory, duplicate names);
// the sentinel-wrap contract is the same.
func TestErrorsManifestInvalidWraps(t *testing.T) {
	pluginsRoot := writeBrokenManifest(t)
	manifestPath := filepath.Join(pluginsRoot, "broken", "dagstack.yaml")

	_, err := pluginsystem.LoadManifestFromFile(manifestPath)

	// --- snippet start (errors / sentinel discrimination) ---------------
	if err != nil {
		switch {
		case errors.Is(err, pluginsystem.ErrManifestInvalid):
			// Real path the snippet exercises — invalid manifest fields.
		case errors.Is(err, pluginsystem.ErrPluginLoadError):
			// Documented branch, not reached in this test.
		default:
			// Documented catch-all branch.
		}
	}
	// --- snippet end ----------------------------------------------------

	if err == nil {
		t.Fatal("LoadManifestFromFile on a manifest with empty required fields must error")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
	// The catch-all sentinel — every registry error wraps it.
	if !errors.Is(err, pluginsystem.ErrPluginRegistry) {
		t.Errorf("err does not wrap ErrPluginRegistry (catch-all sentinel): %v", err)
	}
}

// TestErrorsRegistrySentinels mirrors the page's claim that every concrete
// sentinel error wraps the base ErrPluginRegistry — this is the "catch-all"
// idiom called out in the Go errors handling snippet.
func TestErrorsRegistrySentinels(t *testing.T) {
	cases := []error{
		pluginsystem.ErrManifestInvalid,
		pluginsystem.ErrAmbiguousPlugin,
		pluginsystem.ErrVersionIncompatible,
		pluginsystem.ErrKindUnknown,
		pluginsystem.ErrRuntimeNotSupported,
		pluginsystem.ErrPluginLoadError,
		pluginsystem.ErrDependencyCycle,
		pluginsystem.ErrNoCapabilityMatch,
		pluginsystem.ErrDispatchMismatch,
		pluginsystem.ErrLeakDetected,
	}
	for _, sentinel := range cases {
		if !errors.Is(sentinel, pluginsystem.ErrPluginRegistry) {
			t.Errorf("sentinel %v does not wrap ErrPluginRegistry — taxonomy is broken", sentinel)
		}
	}
}

// TestErrorsBroadcastCollectPerPluginErr mirrors the page's "broadcast-collect
// surfaces partial failures via per-plugin CollectResult.Err" claim. The
// snippet:
//
//	results := dispatcher.Dispatch(ctx, handler)
//	for _, r := range results {
//	    if r.Err != nil { slog.Warn(...) }
//	}
//
// The structure CollectResult exposes those exact fields.
func TestErrorsBroadcastCollectPerPluginErr(t *testing.T) {
	// Compile-time assertion that the documented field exists with the
	// documented shape. If the binding ever renames Err, this stops
	// compiling and the page must be updated.
	var _ struct {
		PluginName string
		Value      any
		Err        error
	} = pluginsystem.CollectResult{}
}
