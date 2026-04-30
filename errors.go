package pluginsystem

import (
	"errors"
	"fmt"
	"strings"
)

// PluginError is the base error type for all registry-level failures.
// All concrete errors below either wrap or are typed equivalents of this
// sentinel — callers can detect any plugin-system error via errors.Is(err,
// ErrPluginRegistry) on the wrapped variant or by errors.As against the
// specific struct type for richer diagnostics.
//
// Maps to Python's PluginRegistryError; concrete subclasses below.
var ErrPluginRegistry = errors.New("plugin registry error")

// ErrManifestInvalid signals that a manifest failed schema or cross-field
// validation. Wrappers add context with %w so errors.Is keeps working.
var ErrManifestInvalid = fmt.Errorf("%w: manifest invalid", ErrPluginRegistry)

// ErrVersionIncompatible signals that the plugin's declared core_version
// range does not include the registry's core version.
var ErrVersionIncompatible = fmt.Errorf("%w: version incompatible", ErrPluginRegistry)

// ErrKindUnknown signals that GetPlugin (or dispatch_class_for) was called
// with a kind that has no registered plugins / no generated spec.
var ErrKindUnknown = fmt.Errorf("%w: kind unknown", ErrPluginRegistry)

// ErrRuntimeNotSupported signals that the plugin runtime is recognised but
// not implemented in the current binding phase (mcp_stdio / mcp_http in
// Phase 1 of the Go binding).
var ErrRuntimeNotSupported = fmt.Errorf("%w: runtime not supported", ErrPluginRegistry)

// ErrPluginLoadError signals that the registry could not load a plugin's
// entry point (in-tree class, mcp subprocess, or HTTP endpoint).
var ErrPluginLoadError = fmt.Errorf("%w: plugin load error", ErrPluginRegistry)

// ErrAmbiguousPlugin signals that GetPlugin(kind) without an explicit name
// matched more than one candidate.
var ErrAmbiguousPlugin = fmt.Errorf("%w: ambiguous plugin", ErrPluginRegistry)

// ErrLeakDetected signals that a contract test caught a resource leak after
// teardown.
var ErrLeakDetected = fmt.Errorf("%w: resource leak detected", ErrPluginRegistry)

// ErrDependencyCycle signals that the depends_on graph among registered
// plugins contains a cycle.
var ErrDependencyCycle = fmt.Errorf("%w: dependency cycle", ErrPluginRegistry)

// ErrNoCapabilityMatch signals that the capability dispatcher found no
// candidate plugin willing to handle the request.
var ErrNoCapabilityMatch = fmt.Errorf("%w: no capability match", ErrPluginRegistry)

// ErrDispatchMismatch signals that a dispatcher was used against a hook
// whose declared dispatch class differs (e.g. broadcast dispatcher on a
// singleton hook). Programmer error — fail fast with diagnostics.
var ErrDispatchMismatch = fmt.Errorf("%w: dispatch class mismatch", ErrPluginRegistry)

// BroadcastErrors aggregates per-plugin failures from a broadcast dispatch.
// ADR-0002 §2: a misbehaving plugin must not abort the rest of the cycle;
// errors are collected and returned together so the caller can degrade
// individual plugins instead of treating the whole hook as failed.
type BroadcastErrors struct {
	Errors []PluginInvocationError
}

// PluginInvocationError pairs a plugin name with the error it raised so the
// caller can correlate failures with manifests and react per-plugin.
type PluginInvocationError struct {
	PluginName string
	Err        error
}

// Error implements error. Format mirrors the Python BroadcastErrors message.
func (b *BroadcastErrors) Error() string {
	parts := make([]string, 0, len(b.Errors))
	for _, e := range b.Errors {
		parts = append(parts, fmt.Sprintf("%s: %v", e.PluginName, e.Err))
	}
	return fmt.Sprintf("broadcast dispatch raised in %d plugin(s): %s",
		len(b.Errors), strings.Join(parts, "; "))
}

// Unwrap supports errors.Is on the registry sentinel.
func (b *BroadcastErrors) Unwrap() error { return ErrPluginRegistry }

// TeardownErrors aggregates per-plugin failures from teardown-all. Mirrors
// the Python TeardownErrors so both bindings produce the same shape of
// shutdown report. See ADR-0002 §"Shutdown order".
type TeardownErrors struct {
	Errors []error
}

// Error implements error.
func (t *TeardownErrors) Error() string {
	parts := make([]string, 0, len(t.Errors))
	for _, e := range t.Errors {
		parts = append(parts, e.Error())
	}
	return fmt.Sprintf("teardown_all completed with %d error(s): %s",
		len(t.Errors), strings.Join(parts, "; "))
}

// Unwrap supports errors.Is on the registry sentinel.
func (t *TeardownErrors) Unwrap() error { return ErrPluginRegistry }
