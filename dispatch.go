package pluginsystem

import (
	"context"
	"fmt"
	"sort"
)

// stopChainSentinel is the type of the STOP_CHAIN value returned from a
// chain hook to short-circuit the rest of the chain. The sentinel is a
// distinct unexported type so a stray nil / zero-value cannot collide with
// it; identity comparison via `==` works because both sides reference the
// same singleton.
type stopChainSentinel struct{}

// StopChain is the sentinel returned from a ChainHandler to signal that the
// chain should halt and return the current value as-is. ADR-0002 §4.
//
// Usage in a chain handler:
//
//	func (p *MyPlugin) Decorate(ctx context.Context, value any) (any, error) {
//	    if doneEarly(value) {
//	        return pluginsystem.StopChain, nil
//	    }
//	    return p.transform(value), nil
//	}
//
// The dispatcher detects this sentinel via `==` and returns the previous
// step's value to the caller.
var StopChain any = stopChainSentinel{}

// IsStopChain reports whether v is the StopChain sentinel. Use this in a
// dispatcher implementation; consumer code should not need to call it.
func IsStopChain(v any) bool {
	_, ok := v.(stopChainSentinel)
	return ok
}

// orderedCandidates returns plugins of the requested kind sorted by
// `priority desc, name asc`. ADR-0002 §2 — same ordering across every
// dispatcher. Plugins without an instance (loadedPlugin.Plugin == nil) are
// dropped because dispatchers can only invoke methods on a non-nil object.
func orderedCandidates(reg *Registry, kind string) []*loadedPlugin {
	loaded := reg.loadedByKind(kind)
	out := make([]*loadedPlugin, 0, len(loaded))
	for _, lp := range loaded {
		if lp.Plugin != nil {
			out = append(out, lp)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Manifest.Priority != out[j].Manifest.Priority {
			return out[i].Manifest.Priority > out[j].Manifest.Priority
		}
		return out[i].Manifest.Name < out[j].Manifest.Name
	})
	return out
}

// SingletonDispatcher resolves the single plugin of a kind and invokes the
// given function on it. Wraps Registry.ResolveSingleton with explicit error
// wiring so a hook expressed as "exactly one impl" reads as a dispatcher
// rather than as registry plumbing on the call site.
//
// Example:
//
//	d := pluginsystem.NewDispatchSingleton[Encoder](reg, "encoder")
//	enc, err := d.Resolve()
//	if err != nil { ... }
//	out, err := enc.Encode(input)
type DispatchSingleton[T any] struct {
	registry *Registry
	kind     string
}

// NewDispatchSingleton constructs a singleton dispatcher for the given kind.
// The generic parameter T narrows the returned plugin to a domain interface;
// callers do not have to type-assert again on every call.
func NewDispatchSingleton[T any](registry *Registry, kind string) *DispatchSingleton[T] {
	return &DispatchSingleton[T]{registry: registry, kind: kind}
}

// Resolve returns the single plugin of the configured kind narrowed to T.
// Returns ErrKindUnknown when no plugin matches and ErrAmbiguousPlugin when
// more than one matches. Returns ErrDispatchMismatch when the resolved
// plugin does not satisfy T.
func (d *DispatchSingleton[T]) Resolve() (T, error) {
	var zero T
	plugin, err := d.registry.ResolveSingleton(d.kind)
	if err != nil {
		return zero, err
	}
	// First check the wrapper.
	if typed, ok := plugin.(T); ok {
		return typed, nil
	}
	// Then check the unwrapped singleton — many plugins wrap a domain object
	// that satisfies T even though the wrapper itself does not.
	if unwrapped := plugin.Unwrap(); unwrapped != nil {
		if typed, ok := unwrapped.(T); ok {
			return typed, nil
		}
	}
	return zero, fmt.Errorf("%w: kind %q resolved a plugin that does not satisfy expected interface",
		ErrDispatchMismatch, d.kind)
}

// BroadcastNotifyHandler is the function shape a plugin must satisfy for the
// notify dispatcher: side-effecting, no return value. Errors are logged and
// dropped — fire-and-forget semantics (ADR-0002 §3).
type BroadcastNotifyHandler func(ctx context.Context, plugin Plugin) error

// DispatchBroadcastNotify fires a side-effecting hook on every plugin of the
// configured kind in priority-desc order. Errors are logged and discarded;
// the dispatcher always returns successfully. Use cases: lifecycle events
// (`on_started`, `on_request`), telemetry emission.
type DispatchBroadcastNotify struct {
	registry *Registry
	kind     string
	logger   func(plugin string, err error) // optional; default uses registry logger
}

// NewDispatchBroadcastNotify constructs a notify dispatcher. The plugin's
// errors are reported through the registry logger by default.
func NewDispatchBroadcastNotify(registry *Registry, kind string) *DispatchBroadcastNotify {
	d := &DispatchBroadcastNotify{registry: registry, kind: kind}
	d.logger = func(plugin string, err error) {
		registry.logger.Warn("broadcast_notify suppressed error",
			"kind", kind, "plugin", plugin, "error", err)
	}
	return d
}

// Dispatch invokes handler for every candidate plugin. The handler is the
// hook's actual call site (extract a method, do something with it). Errors
// are routed through the configured logger and never propagated to the
// caller.
func (d *DispatchBroadcastNotify) Dispatch(ctx context.Context, handler BroadcastNotifyHandler) {
	for _, lp := range orderedCandidates(d.registry, d.kind) {
		if err := handler(ctx, lp.Plugin); err != nil {
			d.logger(lp.Manifest.Name, err)
		}
	}
}

// CollectResult pairs a per-plugin result with the originating plugin name.
// Useful when consumers need to attribute outputs back to their plugin (for
// logging, metrics, or to disable a misbehaving plugin upstream).
type CollectResult struct {
	PluginName string
	Value      any
	Err        error
}

// BroadcastCollectHandler returns the plugin's contribution. Returning an
// error attaches it to the CollectResult for that plugin without aborting
// the loop.
type BroadcastCollectHandler func(ctx context.Context, plugin Plugin) (any, error)

// DispatchBroadcastCollect calls every plugin of the configured kind and
// gathers their returns into a slice. Errors are captured per plugin (not
// aggregated as a single error) so callers can decide whether a partial
// failure is acceptable.
type DispatchBroadcastCollect struct {
	registry *Registry
	kind     string
}

// NewDispatchBroadcastCollect constructs a collect dispatcher.
func NewDispatchBroadcastCollect(registry *Registry, kind string) *DispatchBroadcastCollect {
	return &DispatchBroadcastCollect{registry: registry, kind: kind}
}

// Dispatch fires handler against every candidate plugin and returns the
// collected (value, err) tuples in priority-desc order. ADR-0002 §2:
// continue-on-failure — the loop is not aborted by an individual plugin's
// error; the error is recorded in CollectResult.Err.
func (d *DispatchBroadcastCollect) Dispatch(
	ctx context.Context,
	handler BroadcastCollectHandler,
) []CollectResult {
	candidates := orderedCandidates(d.registry, d.kind)
	out := make([]CollectResult, 0, len(candidates))
	for _, lp := range candidates {
		value, err := handler(ctx, lp.Plugin)
		out = append(out, CollectResult{
			PluginName: lp.Manifest.Name,
			Value:      value,
			Err:        err,
		})
	}
	return out
}

// ChainHandler transforms a value as part of a chain. ADR-0002 §4:
// output[N] = input[N+1]; returning StopChain halts the chain and the
// previous value is returned to the caller.
type ChainHandler func(ctx context.Context, plugin Plugin, value any) (any, error)

// DispatchChain pipes a value through every plugin of the configured kind
// in priority-desc order. ADR-0002 §4 — a plugin may return StopChain to
// short-circuit the rest. An error aborts the chain and propagates.
type DispatchChain struct {
	registry *Registry
	kind     string
}

// NewDispatchChain constructs a chain dispatcher.
func NewDispatchChain(registry *Registry, kind string) *DispatchChain {
	return &DispatchChain{registry: registry, kind: kind}
}

// Dispatch threads initialValue through the chain and returns the final
// value (or the value preceding StopChain). Errors are NOT aggregated —
// the chain is fail-fast (ADR-0002 §4).
func (d *DispatchChain) Dispatch(
	ctx context.Context,
	initialValue any,
	handler ChainHandler,
) (any, error) {
	value := initialValue
	for _, lp := range orderedCandidates(d.registry, d.kind) {
		next, err := handler(ctx, lp.Plugin, value)
		if err != nil {
			return value, fmt.Errorf("chain dispatch on %q failed at plugin %q: %w",
				d.kind, lp.Manifest.Name, err)
		}
		if IsStopChain(next) {
			return value, nil
		}
		value = next
	}
	return value, nil
}

// CapabilityMatcher selects a plugin based on a custom predicate. Mirrors
// ADR-0002 §5 capability dispatch. The first plugin whose Match returns
// true (in priority-desc order) wins.
type CapabilityMatcher func(plugin Plugin) bool

// DispatchCapability resolves a single plugin by capability match. The first
// candidate to return true from the matcher in priority-desc order wins.
// Returns ErrNoCapabilityMatch when no plugin matches.
type DispatchCapability struct {
	registry *Registry
	kind     string
}

// NewDispatchCapability constructs a capability dispatcher.
func NewDispatchCapability(registry *Registry, kind string) *DispatchCapability {
	return &DispatchCapability{registry: registry, kind: kind}
}

// Resolve walks candidates in priority-desc order and returns the first
// plugin for which matcher returns true. Returns ErrNoCapabilityMatch when
// no candidate matches; the caller is then free to fall back to a default.
func (d *DispatchCapability) Resolve(matcher CapabilityMatcher) (Plugin, error) {
	for _, lp := range orderedCandidates(d.registry, d.kind) {
		if matcher(lp.Plugin) {
			return lp.Plugin, nil
		}
	}
	return nil, fmt.Errorf("%w: no plugin of kind %q matched the capability predicate",
		ErrNoCapabilityMatch, d.kind)
}
