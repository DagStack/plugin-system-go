package pluginsystem_test

import (
	"context"
	"errors"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// encoder is a sample domain interface used in dispatch tests.
type encoder interface {
	Encode(s string) string
}

// concreteEncoder implements both Plugin (Unwrap) AND encoder directly.
type concreteEncoder struct{ tag string }

func (c *concreteEncoder) Unwrap() any              { return nil }
func (c *concreteEncoder) Encode(s string) string   { return c.tag + ":" + s }

// wrappedEncoder is a plugin that wraps an encoder via Unwrap.
type wrappedEncoder struct{ inner *concreteEncoder }

func (w *wrappedEncoder) Unwrap() any { return w.inner }

// nonEncoder satisfies Plugin but not encoder.
type nonEncoder struct{}

func (n *nonEncoder) Unwrap() any { return nil }

func TestDispatchSingletonResolveDirect(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	plug := &concreteEncoder{tag: "direct"}
	if err := r.RegisterManifest(makeManifest(t, "enc", "encoder"), plug); err != nil {
		t.Fatalf("register: %v", err)
	}
	d := pluginsystem.NewDispatchSingleton[encoder](r, "encoder")
	got, err := d.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Encode("hi") != "direct:hi" {
		t.Errorf("encode result = %q", got.Encode("hi"))
	}
}

func TestDispatchSingletonResolveViaUnwrap(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	plug := &wrappedEncoder{inner: &concreteEncoder{tag: "via-unwrap"}}
	if err := r.RegisterManifest(makeManifest(t, "enc", "encoder"), plug); err != nil {
		t.Fatalf("register: %v", err)
	}
	d := pluginsystem.NewDispatchSingleton[encoder](r, "encoder")
	got, err := d.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Encode("hi") != "via-unwrap:hi" {
		t.Errorf("encode result = %q", got.Encode("hi"))
	}
}

func TestDispatchSingletonNoMatch(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	d := pluginsystem.NewDispatchSingleton[encoder](r, "encoder")
	_, err := d.Resolve()
	if err == nil {
		t.Fatal("expected ErrKindUnknown")
	}
	if !errors.Is(err, pluginsystem.ErrKindUnknown) {
		t.Errorf("err does not wrap ErrKindUnknown: %v", err)
	}
}

func TestDispatchSingletonInterfaceMismatch(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	plug := &nonEncoder{}
	if err := r.RegisterManifest(makeManifest(t, "x", "encoder"), plug); err != nil {
		t.Fatalf("register: %v", err)
	}
	d := pluginsystem.NewDispatchSingleton[encoder](r, "encoder")
	_, err := d.Resolve()
	if err == nil {
		t.Fatal("expected dispatch mismatch")
	}
	if !errors.Is(err, pluginsystem.ErrDispatchMismatch) {
		t.Errorf("err does not wrap ErrDispatchMismatch: %v", err)
	}
}

func TestDispatchBroadcastNotifyOrderingByPriority(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	low := &fullPlugin{mockPlugin: &mockPlugin{id: "low"}}
	mid := &fullPlugin{mockPlugin: &mockPlugin{id: "mid"}}
	high := &fullPlugin{mockPlugin: &mockPlugin{id: "high"}}
	if err := r.RegisterManifest(makeManifest(t, "low", "notifier", withPriority(10)), low); err != nil {
		t.Fatalf("low: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "high", "notifier", withPriority(100)), high); err != nil {
		t.Fatalf("high: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "mid", "notifier", withPriority(50)), mid); err != nil {
		t.Fatalf("mid: %v", err)
	}

	var observed []string
	d := pluginsystem.NewDispatchBroadcastNotify(r, "notifier")
	d.Dispatch(context.Background(), func(_ context.Context, p pluginsystem.Plugin) error {
		mp := p.(*fullPlugin)
		observed = append(observed, mp.id)
		return nil
	})
	want := []string{"high", "mid", "low"}
	if len(observed) != 3 {
		t.Fatalf("got %v", observed)
	}
	for i := range want {
		if observed[i] != want[i] {
			t.Errorf("idx %d: got %q, want %q", i, observed[i], want[i])
		}
	}
}

func TestDispatchBroadcastNotifySwallowsError(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "n"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "n"), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	d := pluginsystem.NewDispatchBroadcastNotify(r, "n")
	calls := 0
	d.Dispatch(context.Background(), func(_ context.Context, p pluginsystem.Plugin) error {
		calls++
		return errors.New("boom")
	})
	if calls != 2 {
		t.Errorf("calls = %d, want 2 (errors must not abort the loop)", calls)
	}
}

func TestDispatchBroadcastNotifyTieBrokenByName(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	zebra := &fullPlugin{mockPlugin: &mockPlugin{id: "zebra"}}
	alpha := &fullPlugin{mockPlugin: &mockPlugin{id: "alpha"}}
	if err := r.RegisterManifest(makeManifest(t, "zebra", "n", withPriority(50)), zebra); err != nil {
		t.Fatalf("zebra: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "alpha", "n", withPriority(50)), alpha); err != nil {
		t.Fatalf("alpha: %v", err)
	}
	var observed []string
	d := pluginsystem.NewDispatchBroadcastNotify(r, "n")
	d.Dispatch(context.Background(), func(_ context.Context, p pluginsystem.Plugin) error {
		observed = append(observed, p.(*fullPlugin).id)
		return nil
	})
	want := []string{"alpha", "zebra"}
	for i := range want {
		if observed[i] != want[i] {
			t.Errorf("idx %d: got %q, want %q (got: %v)", i, observed[i], want[i], observed)
		}
	}
}

func TestDispatchBroadcastCollectErrorsPerPlugin(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	a := &fullPlugin{mockPlugin: &mockPlugin{id: "a"}}
	b := &fullPlugin{mockPlugin: &mockPlugin{id: "b"}}
	if err := r.RegisterManifest(makeManifest(t, "a", "k"), a); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k"), b); err != nil {
		t.Fatalf("b: %v", err)
	}
	d := pluginsystem.NewDispatchBroadcastCollect(r, "k")
	results := d.Dispatch(context.Background(), func(_ context.Context, p pluginsystem.Plugin) (any, error) {
		mp := p.(*fullPlugin)
		if mp.id == "a" {
			return "value-a", nil
		}
		return nil, errors.New("b-fail")
	})
	if len(results) != 2 {
		t.Fatalf("len(results) = %d", len(results))
	}
	byName := make(map[string]pluginsystem.CollectResult)
	for _, r := range results {
		byName[r.PluginName] = r
	}
	if byName["a"].Value != "value-a" || byName["a"].Err != nil {
		t.Errorf("a result = %+v", byName["a"])
	}
	if byName["b"].Err == nil {
		t.Errorf("b should have error: %+v", byName["b"])
	}
}

func TestDispatchChainHappyPath(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "first", "transform", withPriority(100)),
		&fullPlugin{mockPlugin: &mockPlugin{id: "first"}}); err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "second", "transform", withPriority(50)),
		&fullPlugin{mockPlugin: &mockPlugin{id: "second"}}); err != nil {
		t.Fatalf("second: %v", err)
	}
	d := pluginsystem.NewDispatchChain(r, "transform")
	got, err := d.Dispatch(context.Background(), 1, func(_ context.Context, p pluginsystem.Plugin, v any) (any, error) {
		mp := p.(*fullPlugin)
		n := v.(int)
		if mp.id == "first" {
			return n + 10, nil
		}
		return n * 2, nil
	})
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	// (1 + 10) * 2 = 22.
	if got.(int) != 22 {
		t.Errorf("got %v, want 22", got)
	}
}

func TestDispatchChainStopChain(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "first", "transform", withPriority(100)),
		&fullPlugin{mockPlugin: &mockPlugin{id: "first"}}); err != nil {
		t.Fatalf("first: %v", err)
	}
	second := &fullPlugin{mockPlugin: &mockPlugin{id: "second"}}
	if err := r.RegisterManifest(makeManifest(t, "second", "transform", withPriority(50)), second); err != nil {
		t.Fatalf("second: %v", err)
	}
	d := pluginsystem.NewDispatchChain(r, "transform")
	calls := 0
	got, err := d.Dispatch(context.Background(), 1, func(_ context.Context, p pluginsystem.Plugin, v any) (any, error) {
		calls++
		mp := p.(*fullPlugin)
		if mp.id == "first" {
			return pluginsystem.StopChain, nil
		}
		return v, nil
	})
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got.(int) != 1 {
		t.Errorf("got %v, want 1 (chain should keep prior value on StopChain)", got)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (StopChain must short-circuit)", calls)
	}
}

func TestDispatchChainErrorAborts(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "first", "transform", withPriority(100)),
		&fullPlugin{mockPlugin: &mockPlugin{id: "first"}}); err != nil {
		t.Fatalf("first: %v", err)
	}
	second := &fullPlugin{mockPlugin: &mockPlugin{id: "second"}}
	if err := r.RegisterManifest(makeManifest(t, "second", "transform", withPriority(50)), second); err != nil {
		t.Fatalf("second: %v", err)
	}
	d := pluginsystem.NewDispatchChain(r, "transform")
	calls := 0
	want := errors.New("first-failed")
	_, err := d.Dispatch(context.Background(), 1, func(_ context.Context, p pluginsystem.Plugin, v any) (any, error) {
		calls++
		if p.(*fullPlugin).id == "first" {
			return nil, want
		}
		return v, nil
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, want) {
		t.Errorf("err does not wrap inner: %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (chain must abort)", calls)
	}
}

func TestDispatchChainEmptyKindReturnsInitial(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	d := pluginsystem.NewDispatchChain(r, "no-kind")
	got, err := d.Dispatch(context.Background(), "initial", func(_ context.Context, _ pluginsystem.Plugin, v any) (any, error) {
		return v, nil
	})
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got.(string) != "initial" {
		t.Errorf("got %v", got)
	}
}

func TestStopChainSentinel(t *testing.T) {
	if !pluginsystem.IsStopChain(pluginsystem.StopChain) {
		t.Error("IsStopChain(StopChain) = false")
	}
	if pluginsystem.IsStopChain(nil) {
		t.Error("IsStopChain(nil) = true")
	}
	if pluginsystem.IsStopChain("not-a-sentinel") {
		t.Error("IsStopChain('string') = true")
	}
	if pluginsystem.IsStopChain(struct{}{}) {
		t.Error("IsStopChain(empty-struct) should be false (different type)")
	}
}

func TestDispatchCapabilityMatch(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	pluginA := &fullPlugin{mockPlugin: &mockPlugin{id: "a", matchResult: false}}
	pluginB := &fullPlugin{mockPlugin: &mockPlugin{id: "b", matchResult: true}}
	pluginC := &fullPlugin{mockPlugin: &mockPlugin{id: "c", matchResult: true}}
	// Higher priority plugin should win.
	if err := r.RegisterManifest(makeManifest(t, "a", "k", withPriority(100)), pluginA); err != nil {
		t.Fatalf("a: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "b", "k", withPriority(80)), pluginB); err != nil {
		t.Fatalf("b: %v", err)
	}
	if err := r.RegisterManifest(makeManifest(t, "c", "k", withPriority(50)), pluginC); err != nil {
		t.Fatalf("c: %v", err)
	}
	d := pluginsystem.NewDispatchCapability(r, "k")
	got, err := d.Resolve(func(p pluginsystem.Plugin) bool {
		return p.(*fullPlugin).matchResult
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != pluginB {
		t.Errorf("got plugin %v, want b", got)
	}
}

func TestDispatchCapabilityNoMatch(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "a", "k"),
		&fullPlugin{mockPlugin: &mockPlugin{id: "a", matchResult: false}}); err != nil {
		t.Fatalf("a: %v", err)
	}
	d := pluginsystem.NewDispatchCapability(r, "k")
	_, err := d.Resolve(func(_ pluginsystem.Plugin) bool { return false })
	if err == nil {
		t.Fatal("expected no-capability-match error")
	}
	if !errors.Is(err, pluginsystem.ErrNoCapabilityMatch) {
		t.Errorf("err does not wrap ErrNoCapabilityMatch: %v", err)
	}
}

func TestDispatchCapabilityEmptyKind(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	d := pluginsystem.NewDispatchCapability(r, "no-kind")
	_, err := d.Resolve(func(_ pluginsystem.Plugin) bool { return true })
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, pluginsystem.ErrNoCapabilityMatch) {
		t.Errorf("err does not wrap ErrNoCapabilityMatch: %v", err)
	}
}

func TestDispatchersSkipNilInstance(t *testing.T) {
	r := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := r.RegisterManifest(makeManifest(t, "manifest-only", "k"), nil); err != nil {
		t.Fatalf("register: %v", err)
	}
	live := &fullPlugin{mockPlugin: &mockPlugin{id: "live"}}
	if err := r.RegisterManifest(makeManifest(t, "live", "k"), live); err != nil {
		t.Fatalf("live: %v", err)
	}
	calls := 0
	pluginsystem.NewDispatchBroadcastNotify(r, "k").Dispatch(context.Background(),
		func(_ context.Context, _ pluginsystem.Plugin) error {
			calls++
			return nil
		})
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (nil instance must be skipped)", calls)
	}
}
