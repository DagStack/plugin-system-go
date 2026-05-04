package pluginsystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// writeManifest writes a manifest YAML at dir/dagstack.yaml.
func writeManifest(t *testing.T, dir, name, kind string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	contents := `schema_version: "1"
name: ` + name + `
kind: ` + kind + `
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
`
	path := filepath.Join(dir, "dagstack.yaml")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestDiscoverEmptyDir(t *testing.T) {
	dir := t.TempDir()
	got, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d entries, want 0", len(got))
	}
}

func TestDiscoverFlatLayout(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, filepath.Join(dir, "alpha"), "alpha", "encoder")
	writeManifest(t, filepath.Join(dir, "beta"), "beta", "decoder")

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	// Sorted by manifest name.
	if entries[0].Manifest.Name != "alpha" {
		t.Errorf("entries[0] = %q", entries[0].Manifest.Name)
	}
	if entries[1].Manifest.Name != "beta" {
		t.Errorf("entries[1] = %q", entries[1].Manifest.Name)
	}
}

func TestDiscoverHonoursLeafRule(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "parent")
	writeManifest(t, parent, "parent-plugin", "k")
	// Nested manifest should NOT be discovered (leaf rule).
	writeManifest(t, filepath.Join(parent, "child"), "child-plugin", "k")

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1 (leaf rule)", len(entries))
	}
	if entries[0].Manifest.Name != "parent-plugin" {
		t.Errorf("entries[0] = %q", entries[0].Manifest.Name)
	}
}

func TestDiscoverSkipsDefaultIgnoreDirs(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range pluginsystem.DefaultIgnoreDirs {
		writeManifest(t, filepath.Join(dir, sub), "ignored-"+sub, "k")
	}
	writeManifest(t, filepath.Join(dir, "real-plugin"), "real-plugin", "k")

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1 (DefaultIgnoreDirs must be skipped)", len(entries))
	}
	if entries[0].Manifest.Name != "real-plugin" {
		t.Errorf("entries[0] = %q", entries[0].Manifest.Name)
	}
}

func TestDiscoverSkipsDottedDirs(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, filepath.Join(dir, ".hidden"), "hidden", "k")
	writeManifest(t, filepath.Join(dir, "visible"), "visible", "k")

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	if entries[0].Manifest.Name != "visible" {
		t.Errorf("entries[0] = %q", entries[0].Manifest.Name)
	}
}

func TestDiscoverWithExclude(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, filepath.Join(dir, "skip-me"), "skip-me", "k")
	writeManifest(t, filepath.Join(dir, "keep-me"), "keep-me", "k")

	entries, err := pluginsystem.Discover(dir, pluginsystem.WithExclude("skip-me"))
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	if entries[0].Manifest.Name != "keep-me" {
		t.Errorf("entries[0] = %q", entries[0].Manifest.Name)
	}
}

func TestDiscoverWithMaxDepth(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, filepath.Join(dir, "level1"), "level1", "k")
	writeManifest(t, filepath.Join(dir, "level1", "level2"), "level2", "k")
	writeManifest(t, filepath.Join(dir, "alpha", "beta", "deep"), "deep", "k")

	// Only level 1 children visible (depth = 1 means only immediate children).
	entries, err := pluginsystem.Discover(dir, pluginsystem.WithMaxDepth(1))
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	// Note: the leaf rule means level1 prevents descent into level2 anyway,
	// but the MaxDepth=1 restriction additionally prevents alpha->beta descent.
	for _, e := range entries {
		if e.Manifest.Name == "deep" {
			t.Errorf("entry %q should be beyond max-depth", e.Manifest.Name)
		}
	}
}

func TestDiscoverDuplicateNameAborts(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, filepath.Join(dir, "a"), "same-name", "k")
	writeManifest(t, filepath.Join(dir, "b"), "same-name", "k")

	_, err := pluginsystem.Discover(dir)
	if err == nil {
		t.Fatal("expected duplicate-name error")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}

func TestDiscoverSkipsMalformedManifests(t *testing.T) {
	dir := t.TempDir()
	// Good plugin.
	writeManifest(t, filepath.Join(dir, "good"), "good", "k")
	// Bad plugin (no required fields).
	badDir := filepath.Join(dir, "bad")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "dagstack.yaml"),
		[]byte("name: only-name\n"), 0o644); err != nil {
		t.Fatalf("write bad: %v", err)
	}

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 || entries[0].Manifest.Name != "good" {
		t.Errorf("entries = %v (bad manifest must be skipped)", entries)
	}
}

func TestDiscoverNonexistentPath(t *testing.T) {
	_, err := pluginsystem.Discover("/this/path/does/not/exist/zzz")
	if err == nil {
		t.Fatal("expected stat error")
	}
	if !errors.Is(err, pluginsystem.ErrPluginLoadError) {
		t.Errorf("err does not wrap ErrPluginLoadError: %v", err)
	}
}

func TestDiscoverNotADir(t *testing.T) {
	dir := t.TempDir()
	notADir := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(notADir, []byte("hi"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := pluginsystem.Discover(notADir)
	if err == nil {
		t.Fatal("expected error for non-directory")
	}
	if !errors.Is(err, pluginsystem.ErrPluginLoadError) {
		t.Errorf("err does not wrap ErrPluginLoadError: %v", err)
	}
}

func TestManifestEntryFields(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "foo-plugin")
	manifestPath := writeManifest(t, pluginDir, "foo-plugin", "k")

	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("len = %d", len(entries))
	}
	e := entries[0]
	if e.SourcePath != manifestPath {
		t.Errorf("SourcePath = %q, want %q", e.SourcePath, manifestPath)
	}
	if e.Dir != pluginDir {
		t.Errorf("Dir = %q, want %q", e.Dir, pluginDir)
	}
	if e.Manifest == nil {
		t.Errorf("Manifest is nil")
	}
}

func TestDiscoverManifestFileNamesPriority(t *testing.T) {
	// Verify the manifest file names list is the documented set.
	want := map[string]bool{
		"dagstack.yaml": true,
		"dagstack.yml":  true,
		"dagstack.toml": true,
	}
	for _, n := range pluginsystem.ManifestFileNames {
		if !want[n] {
			t.Errorf("unexpected ManifestFileName: %q", n)
		}
		delete(want, n)
	}
	if len(want) != 0 {
		t.Errorf("missing names: %v", want)
	}
}

func TestDiscoverYmlExtension(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "foo")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	contents := `schema_version: "1"
name: foo
kind: k
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
`
	if err := os.WriteFile(filepath.Join(pluginDir, "dagstack.yml"),
		[]byte(contents), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 1 || entries[0].Manifest.Name != "foo" {
		t.Errorf("got %v", entries)
	}
}

func TestDiscoverNonExistentManifestFiles(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "no-manifest")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// Random file, not a recognised manifest name.
	if err := os.WriteFile(filepath.Join(pluginDir, "random.yaml"),
		[]byte("name: x\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	entries, err := pluginsystem.Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("got %d entries, want 0", len(entries))
	}
}
