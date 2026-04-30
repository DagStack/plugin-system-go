package pluginsystem_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewRegistryDefaults(t *testing.T) {
	r := pluginsystem.NewRegistry()
	if r.CoreVersion() != pluginsystem.DefaultCoreVersion {
		t.Errorf("default CoreVersion = %q, want %q", r.CoreVersion(), pluginsystem.DefaultCoreVersion)
	}
}

func TestNewRegistryWithCoreVersion(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithCoreVersion("9.9.9"))
	if r.CoreVersion() != "9.9.9" {
		t.Errorf("CoreVersion = %q, want 9.9.9", r.CoreVersion())
	}
}

func TestNewRegistryWithLoggerNilIgnored(t *testing.T) {
	// WithLogger(nil) must not break the registry.
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(nil))
	if r == nil {
		t.Fatal("registry nil")
	}
}

func TestNewRegistryWithStrictMode(t *testing.T) {
	// Smoke test: option applies without error. Strict-mode behaviour is
	// covered by the option's downstream effect (no observable difference
	// in Phase 1, but the construction must succeed).
	r := pluginsystem.NewRegistry(pluginsystem.WithStrictMode(true))
	if r == nil {
		t.Fatal("registry nil")
	}
	r2 := pluginsystem.NewRegistry(pluginsystem.WithStrictMode(false))
	if r2 == nil {
		t.Fatal("registry nil with strict=false")
	}
}

func TestNewRegistryWithLoggerAccepted(t *testing.T) {
	custom := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(custom))
	// Smoke-test: the registry should still work with a custom logger.
	manifest := makeManifest(t, "foo-plugin", "encoder")
	if err := r.RegisterManifest(manifest, &barePlugin{mockPlugin: &mockPlugin{id: "x"}}); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}
}

func TestRegisterManifestNilManifest(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	err := r.RegisterManifest(nil, nil)
	if err == nil {
		t.Fatal("expected error for nil manifest")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}

func TestRegisterManifestDuplicateName(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	manifest := makeManifest(t, "dup", "encoder")
	if err := r.RegisterManifest(manifest, &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Fatalf("first register: %v", err)
	}
	manifest2 := makeManifest(t, "dup", "encoder")
	err := r.RegisterManifest(manifest2, &barePlugin{mockPlugin: &mockPlugin{id: "2"}})
	if err == nil {
		t.Fatal("expected ErrAmbiguousPlugin")
	}
	if !errors.Is(err, pluginsystem.ErrAmbiguousPlugin) {
		t.Errorf("err does not wrap ErrAmbiguousPlugin: %v", err)
	}
}

func TestRegisterManifestUnsupportedKind(t *testing.T) {
	r := pluginsystem.NewRegistry(
		pluginsystem.WithLogger(quietLogger()),
		pluginsystem.WithSupportedKinds("encoder", "decoder"),
	)
	manifest := makeManifest(t, "x", "unknown-kind")
	err := r.RegisterManifest(manifest, &barePlugin{mockPlugin: &mockPlugin{id: "1"}})
	if err == nil {
		t.Fatal("expected error for unsupported kind")
	}
	if !errors.Is(err, pluginsystem.ErrKindUnknown) {
		t.Errorf("err does not wrap ErrKindUnknown: %v", err)
	}
}

func TestRegisterManifestSupportedKindAccepted(t *testing.T) {
	r := pluginsystem.NewRegistry(
		pluginsystem.WithLogger(quietLogger()),
		pluginsystem.WithSupportedKinds("encoder"),
	)
	manifest := makeManifest(t, "x", "encoder")
	if err := r.RegisterManifest(manifest, &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Errorf("expected acceptance, got %v", err)
	}
}

func TestRegisterManifestRejectsMCPRuntimes(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion:  "1",
		Name:           "stdio",
		Kind:           "encoder",
		KindAPIVersion: "1",
		CoreVersion:    "0.1.0",
		Runtime:        pluginsystem.RuntimeMCPStdio,
	}
	err := r.RegisterManifest(manifest, nil)
	if err == nil {
		t.Fatal("expected runtime not supported error")
	}
	if !errors.Is(err, pluginsystem.ErrRuntimeNotSupported) {
		t.Errorf("err does not wrap ErrRuntimeNotSupported: %v", err)
	}
}

func TestResolveSuccess(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	plug := &barePlugin{mockPlugin: &mockPlugin{id: "p"}}
	manifest := makeManifest(t, "foo", "encoder")
	if err := r.RegisterManifest(manifest, plug); err != nil {
		t.Fatalf("register: %v", err)
	}
	got, err := r.Resolve("foo")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != plug {
		t.Errorf("Resolve returned different plugin")
	}
}

func TestResolveNotFound(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	_, err := r.Resolve("missing")
	if err == nil {
		t.Fatal("expected error for missing plugin")
	}
	if !errors.Is(err, pluginsystem.ErrKindUnknown) {
		t.Errorf("err does not wrap ErrKindUnknown: %v", err)
	}
}

func TestResolveNilInstance(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	manifest := makeManifest(t, "manifest-only", "encoder")
	if err := r.RegisterManifest(manifest, nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, err := r.Resolve("manifest-only")
	if err == nil {
		t.Fatal("expected error when instance is nil")
	}
	if !errors.Is(err, pluginsystem.ErrPluginLoadError) {
		t.Errorf("err does not wrap ErrPluginLoadError: %v", err)
	}
}

func TestResolveSingletonAmbiguous(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "a", "encoder"), &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "encoder"), &barePlugin{mockPlugin: &mockPlugin{id: "2"}}); err != nil {
		t.Fatalf("b: %v", err)
	}
	_, err := r.ResolveSingleton("encoder")
	if err == nil {
		t.Fatal("expected ambiguous error")
	}
	if !errors.Is(err, pluginsystem.ErrAmbiguousPlugin) {
		t.Errorf("err does not wrap ErrAmbiguousPlugin: %v", err)
	}
}

func TestResolveSingletonUnknown(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	_, err := r.ResolveSingleton("nope")
	if err == nil {
		t.Fatal("expected ErrKindUnknown")
	}
	if !errors.Is(err, pluginsystem.ErrKindUnknown) {
		t.Errorf("err does not wrap ErrKindUnknown: %v", err)
	}
}

func TestResolveSingletonSuccess(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	plug := &barePlugin{mockPlugin: &mockPlugin{id: "p"}}
	if err := r.RegisterManifest(makeManifest(t, "only", "encoder"), plug); err != nil {
		t.Fatalf("register: %v", err)
	}
	got, err := r.ResolveSingleton("encoder")
	if err != nil {
		t.Fatalf("ResolveSingleton: %v", err)
	}
	if got != plug {
		t.Errorf("got different instance")
	}
}

func TestResolveSingletonSingleNilInstance(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "x", "encoder"), nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, err := r.ResolveSingleton("encoder")
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, pluginsystem.ErrPluginLoadError) {
		t.Errorf("err does not wrap ErrPluginLoadError: %v", err)
	}
}

func TestListByKind(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "a", "encoder"), &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "encoder"), &barePlugin{mockPlugin: &mockPlugin{id: "2"}}); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "c", "decoder"), &barePlugin{mockPlugin: &mockPlugin{id: "3"}}); err != nil {
		t.Fatalf("c: %v", err)
	}

	encoders := r.ListByKind("encoder")
	if len(encoders) != 2 {
		t.Errorf("got %d encoders, want 2", len(encoders))
	}
	decoders := r.ListByKind("decoder")
	if len(decoders) != 1 {
		t.Errorf("got %d decoders, want 1", len(decoders))
	}
	none := r.ListByKind("nothing")
	if len(none) != 0 {
		t.Errorf("got %d, want 0", len(none))
	}
}

func TestListByKindSkipsNilInstances(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "live", "encoder"), &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Fatalf("live: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "dead", "encoder"), nil); err != nil {
		t.Fatalf("dead: %v", err)
	}
	got := r.ListByKind("encoder")
	if len(got) != 1 {
		t.Errorf("got %d, want 1 (nil instance must be skipped)", len(got))
	}
}

func TestListManifests(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), &barePlugin{mockPlugin: &mockPlugin{id: "1"}}); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k"), nil); err != nil {
		t.Fatalf("b: %v", err)
	}
	ms := r.ListManifests()
	if len(ms) != 2 {
		t.Fatalf("len = %d, want 2", len(ms))
	}
}

func TestSetupAllHappyPath(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withDependsOn("a")), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	if a.setupCalls != 1 || b.setupCalls != 1 {
		t.Errorf("setup calls a=%d b=%d", a.setupCalls, b.setupCalls)
	}
}

func TestSetupAllSkipsBlockedBy(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	failErr := errors.New("setup-fail")
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a", setupErr: failErr}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	c := &fullPlugin{mockPlugin: &mockPlugin{id: "c"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withDependsOn("a")), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "c", "k"), c); err != nil {
		t.Fatalf("c: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	if a.setupCalls != 1 {
		t.Errorf("a.setupCalls = %d, want 1", a.setupCalls)
	}
	if b.setupCalls != 0 {
		t.Errorf("b.setupCalls = %d, want 0 (blocked by a's failure)", b.setupCalls)
	}
	if c.setupCalls != 1 {
		t.Errorf("c.setupCalls = %d, want 1 (independent)", c.setupCalls)
	}
}

func TestSetupAllSkipsUnresolvedDepends(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k", withDependsOn("phantom")), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	if a.setupCalls != 0 {
		t.Errorf("a.setupCalls = %d, want 0", a.setupCalls)
	}
}

func TestSetupAllNilInstanceSkipped(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "manifest-only", "k"), nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
}

func TestSetupAllCycleAborts(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k", withDependsOn("b")), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withDependsOn("a")), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{})
	if err == nil {
		t.Fatal("expected cycle error")
	}
	if !errors.Is(err, pluginsystem.ErrDependencyCycle) {
		t.Errorf("err does not wrap ErrDependencyCycle: %v", err)
	}
}

func TestTeardownAllHappyPath(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withDependsOn("a")), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	if err := r.TeardownAll(context.Background()); err != nil {
		t.Fatalf("TeardownAll: %v", err)
	}
	if a.teardownCalls != 1 || b.teardownCalls != 1 {
		t.Errorf("teardown calls a=%d b=%d", a.teardownCalls, b.teardownCalls)
	}
}

func TestTeardownAllAggregatesErrors(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a", teardownErr: errors.New("a-down")}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b", teardownErr: errors.New("b-down")}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k"), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	err := r.TeardownAll(context.Background())
	if err == nil {
		t.Fatal("expected aggregated error")
	}
	if !errors.Is(err, pluginsystem.ErrPluginRegistry) {
		t.Errorf("err does not wrap ErrPluginRegistry: %v", err)
	}
	// Both teardown handlers must have run despite the error.
	if a.teardownCalls != 1 || b.teardownCalls != 1 {
		t.Errorf("not all teardowns called: a=%d b=%d", a.teardownCalls, b.teardownCalls)
	}
	if !strings.Contains(err.Error(), "a-down") || !strings.Contains(err.Error(), "b-down") {
		t.Errorf("error missing inner messages: %v", err)
	}
}

func TestTeardownAllEmpty(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	// No SetupAll call → no setupDone → no errors.
	if err := r.TeardownAll(context.Background()); err != nil {
		t.Errorf("TeardownAll: %v", err)
	}
}

func TestTeardownAllReverseOrder(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	order := make([]string, 0, 3)
	a := &orderedPlugin{name: "a", order: &order}
	b := &orderedPlugin{name: "b", order: &order}
	c := &orderedPlugin{name: "c", order: &order}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withDependsOn("a")), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "c", "k", withDependsOn("b")), c); err != nil {
		t.Fatalf("c: %v", err)
	}
	if err := r.SetupAll(context.Background(), &pluginsystem.PluginContext{}); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	if err := r.TeardownAll(context.Background()); err != nil {
		t.Fatalf("TeardownAll: %v", err)
	}
	// Setup: a, b, c.  Teardown should be c, b, a.
	want := []string{"setup:a", "setup:b", "setup:c", "teardown:c", "teardown:b", "teardown:a"}
	if len(order) != len(want) {
		t.Fatalf("order length = %d, want %d (got %v)", len(order), len(want), order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Errorf("step %d: got %q, want %q (full %v)", i, order[i], want[i], order)
		}
	}
}

// orderedPlugin records setup/teardown calls in a shared slice.
type orderedPlugin struct {
	name  string
	order *[]string
}

func (p *orderedPlugin) Unwrap() any { return nil }
func (p *orderedPlugin) Setup(_ context.Context, _ *pluginsystem.PluginContext) error {
	*p.order = append(*p.order, "setup:"+p.name)
	return nil
}
func (p *orderedPlugin) Teardown(_ context.Context) error {
	*p.order = append(*p.order, "teardown:"+p.name)
	return nil
}
