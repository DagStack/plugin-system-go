package pluginsystem

import (
	"fmt"
	"strings"
)

// ScopeNameFor returns the dagstack-logger style scope name for a plugin.
// ADR-0001 §"Logger naming" — every plugin emits logs under
// `dagstack.plugin_system.plugins.<name>` so a single sink rule can capture
// the whole plugin layer. The Go binding keeps the same prefix to make
// cross-binding log queries identical (filter by `dagstack.plugin_system.*`
// once, get every plugin from every language).
//
// Mirrors helpers.scope_name_for in the Python binding.
func ScopeNameFor(name string) string {
	if name == "" {
		return "dagstack.plugin_system.plugins"
	}
	return "dagstack.plugin_system.plugins." + name
}

// ParentNameOf returns the dot-prefix parent of a hierarchical name. Empty
// input returns the empty string; a top-level name (no dots) also returns
// empty. Used by dispatchers and logging to climb a name hierarchy without
// re-implementing the split in three places.
//
//	ParentNameOf("a.b.c") == "a.b"
//	ParentNameOf("a")     == ""
//	ParentNameOf("")      == ""
//
// Mirrors helpers.parent_name_of in the Python binding.
func ParentNameOf(name string) string {
	idx := strings.LastIndex(name, ".")
	if idx < 0 {
		return ""
	}
	return name[:idx]
}

// FormatPluginInvocationError renders a per-plugin error in the canonical
// "<plugin>: <err>" format used across BroadcastErrors and TeardownErrors.
// Single helper so binding-internal aggregators do not drift on whitespace
// or quoting.
//
// Mirrors helpers.format_plugin_invocation_error in the Python binding.
func FormatPluginInvocationError(pluginName string, err error) string {
	if err == nil {
		return pluginName
	}
	return fmt.Sprintf("%s: %v", pluginName, err)
}

// JoinPluginNames returns a comma-separated, sorted list of plugin names.
// Convenience for diagnostic messages that want a deterministic rendering of
// "available plugins" or "blocked by". The slice is not mutated; the returned
// string is sorted ascending.
func JoinPluginNames(names []string) string {
	if len(names) == 0 {
		return ""
	}
	cp := make([]string, len(names))
	copy(cp, names)
	// Insertion sort is sufficient for the small slices we expect (rarely
	// more than a handful of plugins per kind).
	for i := 1; i < len(cp); i++ {
		for j := i; j > 0 && cp[j-1] > cp[j]; j-- {
			cp[j-1], cp[j] = cp[j], cp[j-1]
		}
	}
	return strings.Join(cp, ", ")
}
