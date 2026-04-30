package pluginsystem

import "context"

// Plugin is the in-process plugin contract. It maps to the runtime side of the
// host singleton pattern documented in ADR-0001 §"Plugin lifecycle":
//
//   - Setup is called once during Registry.SetupAll in topo-order.
//   - Teardown is called once during Registry.TeardownAll in reverse order.
//   - Unwrap returns the underlying singleton (the actual LLM client / vector
//     store / chunker) so consumers can use a domain-specific interface
//     without going through the plugin wrapper. Mirrors the Python
//     `plugin.unwrap()` convention from helpers.wrap_singleton.
//
// All methods are optional — the registry uses introspection (interface
// assertions) and treats absence as a no-op. This matches the Python adapter
// behaviour where setup/teardown can be omitted on a stateless plugin.
type Plugin interface {
	// Unwrap returns the underlying domain object the plugin wraps. The host
	// singleton (e.g. an *http.Client, an LLM client) is what consumers
	// ultimately want to interact with; the Plugin wrapper exists to carry
	// lifecycle and metadata around it.
	//
	// Implementations may return nil when the plugin has no separate
	// underlying object — in that case the plugin instance itself is the
	// addressable surface.
	Unwrap() any
}

// SetupPlugin is implemented by plugins that need lifecycle Setup. The
// registry calls Setup exactly once per plugin in topo-order.
type SetupPlugin interface {
	Setup(ctx context.Context, pluginCtx *PluginContext) error
}

// TeardownPlugin is implemented by plugins that need lifecycle Teardown. The
// registry calls Teardown exactly once per plugin in reverse topo-order.
type TeardownPlugin interface {
	Teardown(ctx context.Context) error
}

// MatchPlugin is implemented by plugins that participate in capability
// dispatch (ADR-0002 §5). DispatchCapability returns true when the plugin
// claims the request as its own.
type MatchPlugin interface {
	Matches(ctx *PluginContext, args ...any) bool
}

// loadedPlugin pairs a Plugin instance with its validated manifest. It is the
// internal entry that the Registry stores after RegisterManifest succeeds and
// that dispatchers iterate over. Mirrors the Python LoadedPlugin dataclass.
type loadedPlugin struct {
	Plugin   Plugin
	Manifest *PluginManifest
}

// callSetup invokes Setup if the plugin implements SetupPlugin. Returns nil
// when the interface is not satisfied (no-op for plugins without lifecycle).
func callSetup(ctx context.Context, plugin Plugin, pluginCtx *PluginContext) error {
	if s, ok := plugin.(SetupPlugin); ok {
		return s.Setup(ctx, pluginCtx)
	}
	return nil
}

// callTeardown invokes Teardown if the plugin implements TeardownPlugin.
// Returns nil when the interface is not satisfied.
func callTeardown(ctx context.Context, plugin Plugin) error {
	if t, ok := plugin.(TeardownPlugin); ok {
		return t.Teardown(ctx)
	}
	return nil
}
