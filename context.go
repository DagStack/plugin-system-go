package pluginsystem

import (
	"errors"
	"log/slog"
)

// ErrTenantAccessDenied is returned by TenantContext.CheckAccess when the
// current tenant lacks access to the requested resource.
var ErrTenantAccessDenied = errors.New("tenant access denied")

// TenantContext is the multi-tenant ACL extension point (ADR-0001 §"Tenant
// access check"). The default NoOpTenantContext permits every operation;
// multi-tenant consumers provide an implementation that returns
// ErrTenantAccessDenied (or wraps it) when the current tenant is not allowed
// to perform the action on the resource.
type TenantContext interface {
	CheckAccess(resourceKind, resourceID, action string) error
}

// NoOpTenantContext is the default TenantContext that always grants access.
type NoOpTenantContext struct{}

// CheckAccess always returns nil.
func (NoOpTenantContext) CheckAccess(resourceKind, resourceID, action string) error {
	return nil
}

// Resources is the open registry of injectable named resources (ADR-0003
// §3). Plugins call ctx.Resources.Get("http_client") instead of constructing
// their own clients. Phase 1 of the Go binding only carries the interface;
// reference implementations land in a follow-up.
type Resources interface {
	Get(name string) (any, error)
}

// ProgressSink is the write-only progress channel (ADR-0003 §6). The host
// chooses the backpressure strategy; the plugin does not see overflow errors.
type ProgressSink interface {
	Report(progress Progress)
	Done()
	Error(err error)
}

// CheckpointStore is the byte-oriented resume store (ADR-0003 §6).
// Byte-equal round-trip is a contract requirement: Save followed by Load
// must return identical bytes (ADR-0003 §7).
type CheckpointStore interface {
	Save(key string, payload []byte) error
	Load(key string) ([]byte, error)
	Clear(key string) error
}

// EventBus is the pub/sub interface between plugins (ADR-0001 §"Event bus").
// The handler function may be invoked from any goroutine; implementations
// choose whether delivery is sync or async.
type EventBus interface {
	Publish(topic string, payload map[string]any) error
	Subscribe(topic string, handler func(map[string]any) error) (Subscription, error)
	Unsubscribe(sub Subscription) error
}

// Subscription is an opaque handle returned by EventBus.Subscribe. Concrete
// implementations choose the underlying type; consumers treat it as a token.
type Subscription any

// PluginContext bundles the host-supplied services that are passed to a
// plugin's Setup method. Mirrors the Python dataclass; non-required fields
// are nil-able interfaces so a plugin that does not need progress / tenant
// support sees a "missing" feature instead of a hard failure.
//
// The Metadata map is the open extensibility slot (ADR-0005 §1) for
// horizontal middleware. Plugin code MUST treat missing keys as "feature
// not present" and MUST NOT mutate the map directly — host runtime / middleware
// owns writes.
type PluginContext struct {
	Config   map[string]any
	Logger   *slog.Logger
	Registry *Registry

	EventBus   EventBus
	Tenant     TenantContext
	Resources  Resources
	Progress   ProgressSink
	Checkpoint CheckpointStore

	Metadata map[string]any
	Extras   map[string]any
}

// TenantOrDefault returns ctx.Tenant if set, otherwise NoOpTenantContext.
// Lets I/O plugins call CheckAccess without a nil-guard.
func (ctx *PluginContext) TenantOrDefault() TenantContext {
	if ctx == nil || ctx.Tenant == nil {
		return NoOpTenantContext{}
	}
	return ctx.Tenant
}

// derivePluginContext returns a per-plugin view of ctx. Phase 1 of the Go
// binding does not inject a Resources container slice — it just returns the
// host context unchanged. The per-plugin Resources DI hook is a follow-up
// scope, mirroring derive_context_for_plugin in the Python binding.
func derivePluginContext(ctx *PluginContext, _ *PluginManifest) *PluginContext {
	if ctx == nil {
		return nil
	}
	// Shallow copy to keep host-supplied maps from leaking plugin-local
	// mutations through a shared backing store. Maps themselves are NOT
	// deep-copied — host owns lifetime; this is a defensive isolation hook,
	// not a mutation barrier.
	out := *ctx
	return &out
}
