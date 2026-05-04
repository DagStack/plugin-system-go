package pluginsystem

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

// DefaultCoreVersion is the registry's core version assumed when the caller
// does not pass WithCoreVersion. Bumped together with binding releases.
const DefaultCoreVersion = "0.1.0"

// Registry is the central plugin store: it owns manifest registration,
// validation, lifecycle ordering, and lookup. Mirrors PluginRegistry from the
// Python binding; the public surface is intentionally compatible so callers
// who write tooling against one binding port to the other with a constant
// effort.
//
// Thread safety: Registry is safe for concurrent reads after registration
// finishes. RegisterManifest, SetupAll, and TeardownAll take the write lock
// internally; callers do not need to wrap them. Resolve / ListByKind take the
// read lock and may run in parallel with each other.
type Registry struct {
	mu sync.RWMutex

	coreVersion   string
	strict        bool
	logger        *slog.Logger
	loaded        []*loadedPlugin
	setupDone     []*loadedPlugin
	registered    map[string]struct{} // name → present, fast duplicate check
	supportedKind map[string]struct{} // optional whitelist of accepted kinds; empty = accept all
}

// RegistryOption configures a Registry at construction time. Functional
// options idiom keeps NewRegistry forward-compatible without breaking
// callers when new knobs land in later phases.
type RegistryOption func(*Registry)

// WithCoreVersion sets the core version reported to plugins via core_version
// compatibility checks. Default: DefaultCoreVersion.
func WithCoreVersion(v string) RegistryOption {
	return func(r *Registry) { r.coreVersion = v }
}

// WithStrictMode enables fail-fast on optional validation paths (e.g. unknown
// kinds, plugins declaring resources that no host registered). When false
// (default) the registry logs a warning and continues.
func WithStrictMode(enabled bool) RegistryOption {
	return func(r *Registry) { r.strict = enabled }
}

// WithLogger overrides the registry's slog handler. Defaults to
// slog.Default() — call this to get a scoped logger for plugin telemetry.
func WithLogger(l *slog.Logger) RegistryOption {
	return func(r *Registry) {
		if l != nil {
			r.logger = l
		}
	}
}

// WithSupportedKinds restricts the registry to a closed set of plugin kinds.
// Useful for hosts that bundle a fixed kind catalogue and want to reject
// stray plugins early. Empty (default) accepts every kind.
func WithSupportedKinds(kinds ...string) RegistryOption {
	return func(r *Registry) {
		r.supportedKind = make(map[string]struct{}, len(kinds))
		for _, k := range kinds {
			r.supportedKind[k] = struct{}{}
		}
	}
}

// NewRegistry constructs an empty Registry. Apply options to set the core
// version, strict mode, etc. The returned Registry is ready for
// RegisterManifest / Discover; SetupAll is required before any consumer can
// rely on plugin state being initialised.
func NewRegistry(opts ...RegistryOption) *Registry {
	r := &Registry{
		coreVersion: DefaultCoreVersion,
		logger:      slog.Default(),
		registered:  make(map[string]struct{}),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// CoreVersion returns the configured core version. Tests and middleware use
// this to render incompatibility diagnostics.
func (r *Registry) CoreVersion() string {
	return r.coreVersion
}

// RegisterManifest validates the manifest and records the (manifest, plugin)
// pair in the registry. Plugin may be nil when only the manifest needs to be
// staged (e.g. discovery has loaded the manifest but the entry-point loader
// runs later); a nil plugin will surface as "missing instance" during
// SetupAll.
//
// Returns ErrManifestInvalid (wrapped) on validation failure, ErrAmbiguousPlugin
// when the name is already registered, ErrVersionIncompatible when the
// manifest's core_version range excludes the registry's core version.
func (r *Registry) RegisterManifest(manifest *PluginManifest, plugin Plugin) error {
	if manifest == nil {
		return fmt.Errorf("%w: manifest is nil", ErrManifestInvalid)
	}
	if err := manifest.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.registered[manifest.Name]; exists {
		return fmt.Errorf("%w: plugin %q is already registered",
			ErrAmbiguousPlugin, manifest.Name)
	}

	if len(r.supportedKind) > 0 {
		if _, ok := r.supportedKind[manifest.Kind]; !ok {
			return fmt.Errorf("%w: kind %q is not in supported set",
				ErrKindUnknown, manifest.Kind)
		}
	}

	if err := r.checkCoreVersion(manifest); err != nil {
		return err
	}

	switch manifest.Runtime {
	case RuntimeInProcess:
		// in_process is fully handled by the loaded plugin.
	case RuntimeMCPStdio, RuntimeMCPHTTP:
		// Phase 1 of the Go binding registers the manifest but cannot start
		// out-of-process plugins yet. Mirrors the Python phasing.
		return fmt.Errorf("%w: runtime %q (Go binding Phase 1 supports in_process only)",
			ErrRuntimeNotSupported, manifest.Runtime)
	default:
		return fmt.Errorf("%w: runtime %q is unknown",
			ErrManifestInvalid, manifest.Runtime)
	}

	r.loaded = append(r.loaded, &loadedPlugin{Plugin: plugin, Manifest: manifest})
	r.registered[manifest.Name] = struct{}{}

	r.logger.Info("plugin registered",
		"name", manifest.Name,
		"kind", manifest.Kind,
		"runtime", string(manifest.Runtime),
		"priority", manifest.Priority,
	)
	return nil
}

// checkCoreVersion is a Phase-1 placeholder for PEP-440-style version
// checking. The Go binding does not yet consume the same version syntax as
// pip; we only validate non-empty for now. ADR-0001 — full PEP-440-equivalent
// (semver constraint set) lands together with the Go conformance bundle.
func (r *Registry) checkCoreVersion(m *PluginManifest) error {
	if m.CoreVersion == "" {
		return fmt.Errorf("%w: core_version is required", ErrManifestInvalid)
	}
	// TODO(plugin-system-go phase 2): semver/PEP-440 specifier matching.
	// For now any non-empty value is accepted; strict-mode hosts can layer
	// their own check on top.
	return nil
}

// Resolve returns the plugin instance registered under the given name.
// Returns ErrKindUnknown wrapping a "no such name" message when the name is
// not registered. Mirrors PluginRegistry.get_plugin(kind, name=...) but on
// the name only — kind-based selection lives in ListByKind / dispatchers.
func (r *Registry) Resolve(name string) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, lp := range r.loaded {
		if lp.Manifest.Name == name {
			if lp.Plugin == nil {
				return nil, fmt.Errorf("%w: plugin %q has no in-process instance",
					ErrPluginLoadError, name)
			}
			return lp.Plugin, nil
		}
	}
	return nil, fmt.Errorf("%w: no plugin registered with name %q",
		ErrKindUnknown, name)
}

// ResolveSingleton returns the unique plugin of the given kind. Returns
// ErrKindUnknown when no plugin matches and ErrAmbiguousPlugin when more
// than one matches. Mirrors PluginRegistry.get_plugin(kind) without an
// explicit name.
func (r *Registry) ResolveSingleton(kind string) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matches []*loadedPlugin
	for _, lp := range r.loaded {
		if lp.Manifest.Kind == kind {
			matches = append(matches, lp)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("%w: no plugin registered for kind %q",
			ErrKindUnknown, kind)
	case 1:
		if matches[0].Plugin == nil {
			return nil, fmt.Errorf("%w: plugin %q has no in-process instance",
				ErrPluginLoadError, matches[0].Manifest.Name)
		}
		return matches[0].Plugin, nil
	default:
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, m.Manifest.Name)
		}
		return nil, fmt.Errorf("%w: kind %q has %d plugins: %v (specify a name)",
			ErrAmbiguousPlugin, kind, len(matches), names)
	}
}

// ListByKind returns every registered plugin with the given kind. Result is
// in registration order; dispatch ordering is the responsibility of the
// dispatcher (priority desc, name asc) — see dispatch.go.
func (r *Registry) ListByKind(kind string) []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var out []Plugin
	for _, lp := range r.loaded {
		if lp.Manifest.Kind == kind && lp.Plugin != nil {
			out = append(out, lp.Plugin)
		}
	}
	return out
}

// ListManifests returns every registered manifest in registration order.
// Useful for tooling that needs to inspect what is loaded without resolving
// the plugin instances.
func (r *Registry) ListManifests() []*PluginManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*PluginManifest, 0, len(r.loaded))
	for _, lp := range r.loaded {
		out = append(out, lp.Manifest)
	}
	return out
}

// loadedByKind is an internal accessor for dispatchers that need both the
// manifest (for priority sort) and the instance. Holds the read lock for the
// whole call. Returned slice is a snapshot — mutations on it do not affect
// the registry.
func (r *Registry) loadedByKind(kind string) []*loadedPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var out []*loadedPlugin
	for _, lp := range r.loaded {
		if lp.Manifest.Kind == kind {
			out = append(out, lp)
		}
	}
	return out
}

// SetupAll calls Setup on every registered plugin in topological order
// derived from depends_on (ADR-0002 §"Startup order"). Plugins with
// unresolved dependencies are skipped together with their transitive
// dependents (continue-on-failure). A failure inside Setup is logged, the
// failing plugin is removed from the setup-done set, and its dependents are
// skipped — but the rest of the setup proceeds. Returns nil when no plugin
// raises (the partial-failure list is logged at WARN; expose it through a
// future status API).
//
// Errors that originate from manifest invariants (cycle in depends_on) are
// returned directly and abort SetupAll — the host is expected to fail
// startup in that case.
func (r *Registry) SetupAll(ctx context.Context, pluginCtx *PluginContext) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	manifests := make([]*PluginManifest, 0, len(r.loaded))
	for _, lp := range r.loaded {
		manifests = append(manifests, lp.Manifest)
	}

	ordered, err := TopoSort(manifests)
	if err != nil {
		return err
	}

	byName := make(map[string]*loadedPlugin, len(r.loaded))
	for _, lp := range r.loaded {
		byName[lp.Manifest.Name] = lp
	}

	skipped := make(map[string]struct{})
	for name, missing := range FindUnresolvedDependsOn(manifests) {
		r.logger.Warn("plugin has unresolved depends_on; marked unavailable",
			"plugin", name, "missing", missing)
		skipped[name] = struct{}{}
		for blocked := range CollectBlockedBy(name, manifests) {
			skipped[blocked] = struct{}{}
		}
	}

	r.setupDone = r.setupDone[:0]
	for _, manifest := range ordered {
		if _, isSkipped := skipped[manifest.Name]; isSkipped {
			r.logger.Warn("skipping plugin setup; blocked by failed/missing dependency",
				"plugin", manifest.Name)
			continue
		}
		lp, ok := byName[manifest.Name]
		if !ok || lp.Plugin == nil {
			r.logger.Warn("skipping plugin setup; no plugin instance bound",
				"plugin", manifest.Name)
			continue
		}

		derived := derivePluginContext(pluginCtx, manifest)
		if err := callSetup(ctx, lp.Plugin, derived); err != nil {
			r.logger.Error("plugin setup failed; dependents will be skipped",
				"plugin", manifest.Name, "error", err)
			skipped[manifest.Name] = struct{}{}
			for blocked := range CollectBlockedBy(manifest.Name, manifests) {
				skipped[blocked] = struct{}{}
			}
			continue
		}
		r.setupDone = append(r.setupDone, lp)
	}
	return nil
}

// TeardownAll calls Teardown on every successfully-set-up plugin in reverse
// topological order. Errors are aggregated into TeardownErrors and returned
// after every plugin has had a chance to run (continue-on-failure). The
// setup-done set is cleared at the end regardless of error.
func (r *Registry) TeardownAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var errs []error
	// reverse iteration; setupDone preserves topo order from SetupAll.
	for i := len(r.setupDone) - 1; i >= 0; i-- {
		lp := r.setupDone[i]
		if err := callTeardown(ctx, lp.Plugin); err != nil {
			r.logger.Error("plugin teardown failed",
				"plugin", lp.Manifest.Name, "error", err)
			errs = append(errs, fmt.Errorf("%s: %w", lp.Manifest.Name, err))
		}
	}
	r.setupDone = nil

	if len(errs) == 0 {
		return nil
	}
	te := &TeardownErrors{Errors: errs}
	// errors.Join keeps Go-idiomatic errors.Is on every wrapped element while
	// the aggregate type also satisfies the registry sentinel via Unwrap.
	return errors.Join(te, errors.Join(errs...))
}
