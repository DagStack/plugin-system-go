package pluginsystem

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ManifestFileNames lists the file names the discovery walker treats as a
// plugin manifest. dagstack.toml is the canonical name (ADR-0006); the
// language-neutral spec uses YAML form (manifest.go LoadManifest), so we
// also accept dagstack.yaml / dagstack.yml when authors prefer YAML over
// TOML for the Go ecosystem. The TOML loader is a Phase 2 add-on; until
// then a dagstack.toml file is parsed via the YAML reader (most subset of
// fields round-trips through both formats).
var ManifestFileNames = []string{"dagstack.yaml", "dagstack.yml", "dagstack.toml"}

// DefaultIgnoreDirs lists directory names the walker skips by default to
// avoid descending into VCS, build artefacts, and language-specific caches.
// Mirrors discovery.DEFAULT_IGNORE in the Python binding (closed enum, not
// glob — fnmatch globs land in a Phase 2 once the spec adds them).
var DefaultIgnoreDirs = []string{
	".git", ".hg", ".svn",
	"node_modules",
	"vendor",
	"dist", "build",
	".cache", ".idea", ".vscode",
	"__pycache__", ".venv", ".tox",
	".mypy_cache", ".pytest_cache", ".ruff_cache",
}

// ManifestEntry pairs a discovered manifest with its source directory so
// callers can resolve plugin code relative to the manifest. The Go binding
// does not auto-load Go source files (Go has no runtime importlib analogue);
// the host is expected to look at Entry.Manifest.EntryPoint and bind a
// programmatic Plugin via Registry.RegisterManifest.
type ManifestEntry struct {
	// Manifest is the parsed and validated PluginManifest.
	Manifest *PluginManifest
	// Dir is the absolute filesystem directory that contained the manifest
	// file. Useful when EntryPoint refers to relative resources or when the
	// host needs to resolve a sibling plugin.go-equivalent.
	Dir string
	// SourcePath is the absolute path to the manifest file that produced
	// this entry. Diagnostic only — the Manifest is the source of truth.
	SourcePath string
}

// DiscoveryOption configures Discover. Functional options keep the API
// extension-friendly without breaking callers.
type DiscoveryOption func(*discoveryOptions)

type discoveryOptions struct {
	exclude  map[string]struct{}
	maxDepth int // zero = unlimited
}

// WithExclude adds extra directory names to skip during the walk on top of
// DefaultIgnoreDirs. Comparison is by exact directory name (not glob).
func WithExclude(names ...string) DiscoveryOption {
	return func(o *discoveryOptions) {
		if o.exclude == nil {
			o.exclude = make(map[string]struct{})
		}
		for _, n := range names {
			o.exclude[n] = struct{}{}
		}
	}
}

// WithMaxDepth caps how far Discover descends below rootPath. Zero (default)
// means unlimited. Depth 1 visits only the immediate children of rootPath.
func WithMaxDepth(n int) DiscoveryOption {
	return func(o *discoveryOptions) { o.maxDepth = n }
}

// Discover walks rootPath looking for plugin manifests (see ManifestFileNames)
// and returns a slice of ManifestEntry sorted by manifest name. Manifests
// that fail to parse are logged via the slog default logger and skipped;
// duplicate plugin names abort the discovery with an error so the host
// notices the collision early.
//
// The walker honours DefaultIgnoreDirs and any additional names passed via
// WithExclude. Once a manifest is found in a directory the walker does NOT
// descend deeper — every plugin owns its subtree (leaf rule, ADR-0006 §3).
//
// Discover does NOT mutate any Registry. Callers thread the returned
// ManifestEntry slice through their own Plugin construction logic and call
// Registry.RegisterManifest with the (manifest, plugin) pair. This matches
// how Go programs typically wire up dependencies (programmatic, no runtime
// reflection-based loaders).
func Discover(rootPath string, opts ...DiscoveryOption) ([]ManifestEntry, error) {
	cfg := discoveryOptions{exclude: make(map[string]struct{})}
	for _, ignored := range DefaultIgnoreDirs {
		cfg.exclude[ignored] = struct{}{}
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	root, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot resolve discover root %q: %v",
			ErrPluginLoadError, rootPath, err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot stat %q: %v",
			ErrPluginLoadError, root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: discover root %q is not a directory",
			ErrPluginLoadError, root)
	}

	var entries []ManifestEntry
	seen := make(map[string]string) // name → path of first occurrence

	walkErr := walk(root, 0, &cfg, func(dir string) error {
		manifestPath, found := findManifestFile(dir)
		if !found {
			return nil
		}

		manifest, parseErr := LoadManifestFromFile(manifestPath)
		if parseErr != nil {
			// Continue-on-failure: surface the offender via standard logger
			// and move on. Hosts that need fail-fast can post-process the
			// returned slice + their own check on disk.
			fmt.Printf("plugin-system discovery: skipping %s: %v\n", manifestPath, parseErr)
			return errSkipDir
		}

		if existing, dup := seen[manifest.Name]; dup {
			return fmt.Errorf("%w: duplicate plugin name %q at %s and %s",
				ErrManifestInvalid, manifest.Name, existing, manifestPath)
		}
		seen[manifest.Name] = manifestPath

		entries = append(entries, ManifestEntry{
			Manifest:   manifest,
			Dir:        dir,
			SourcePath: manifestPath,
		})

		// Leaf rule — do not descend below a directory that already declares
		// itself as a plugin.
		return errSkipDir
	})

	if walkErr != nil {
		return nil, walkErr
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Manifest.Name < entries[j].Manifest.Name
	})
	return entries, nil
}

// errSkipDir is a sentinel for the walker; a visit callback returning it
// prunes the current subtree without aborting the walk. It is not exposed
// because callers do not invoke walk directly.
var errSkipDir = fmt.Errorf("skip dir")

// walk performs a depth-limited recursive directory walk. visit is called
// for every directory; returning errSkipDir stops descent but keeps the walk
// going on siblings. Any other error aborts the walk.
func walk(dir string, depth int, cfg *discoveryOptions, visit func(string) error) error {
	if cfg.maxDepth > 0 && depth > cfg.maxDepth {
		return nil
	}
	if err := visit(dir); err != nil {
		if err == errSkipDir {
			return nil
		}
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("%w: read %s: %v", ErrPluginLoadError, dir, err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, ignored := cfg.exclude[name]; ignored {
			continue
		}
		if strings.HasPrefix(name, ".") {
			// Skip dotted directories not in the explicit ignore list — they
			// are usually IDE / cache state. Authors who need a leading dot
			// in a plugin directory pass the literal name via WithExclude
			// (or rename the directory).
			if _, ok := cfg.exclude[name]; !ok {
				continue
			}
		}
		child := filepath.Join(dir, name)
		if err := walk(child, depth+1, cfg, visit); err != nil {
			return err
		}
	}
	return nil
}

// findManifestFile probes a directory for the first manifest file declared in
// ManifestFileNames. Returns (path, true) on the first hit; (zero, false)
// when the directory has none.
func findManifestFile(dir string) (string, bool) {
	for _, name := range ManifestFileNames {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}
