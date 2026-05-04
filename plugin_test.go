package pluginsystem_test

import (
	"context"
	"errors"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// mockPlugin satisfies Plugin and (optionally) SetupPlugin/TeardownPlugin/
// MatchPlugin via separate flags. Used across multiple tests.
type mockPlugin struct {
	id            string
	underlying    any
	setupErr      error
	teardownErr   error
	matchResult   bool
	setupCalls    int
	teardownCalls int
	matchCalls    int
	implSetup     bool
	implTeardown  bool
	implMatch     bool
}

func (m *mockPlugin) Unwrap() any { return m.underlying }

// setupOnly wraps mockPlugin to expose only the SetupPlugin interface.
type setupOnlyPlugin struct {
	*mockPlugin
}

func (p *setupOnlyPlugin) Setup(_ context.Context, _ *pluginsystem.PluginContext) error {
	p.setupCalls++
	return p.setupErr
}

// teardownOnly wraps mockPlugin to expose only TeardownPlugin.
type teardownOnlyPlugin struct {
	*mockPlugin
}

func (p *teardownOnlyPlugin) Teardown(_ context.Context) error {
	p.teardownCalls++
	return p.teardownErr
}

// fullPlugin satisfies Setup + Teardown + Match.
type fullPlugin struct {
	*mockPlugin
}

func (p *fullPlugin) Setup(_ context.Context, _ *pluginsystem.PluginContext) error {
	p.setupCalls++
	return p.setupErr
}
func (p *fullPlugin) Teardown(_ context.Context) error {
	p.teardownCalls++
	return p.teardownErr
}
func (p *fullPlugin) Matches(_ *pluginsystem.PluginContext, _ ...any) bool {
	p.matchCalls++
	return p.matchResult
}

// barePlugin only has Unwrap.
type barePlugin struct {
	*mockPlugin
}

// Compile-time assertions that the mocks satisfy the contracts.
var (
	_ pluginsystem.Plugin         = (*barePlugin)(nil)
	_ pluginsystem.Plugin         = (*setupOnlyPlugin)(nil)
	_ pluginsystem.SetupPlugin    = (*setupOnlyPlugin)(nil)
	_ pluginsystem.Plugin         = (*teardownOnlyPlugin)(nil)
	_ pluginsystem.TeardownPlugin = (*teardownOnlyPlugin)(nil)
	_ pluginsystem.Plugin         = (*fullPlugin)(nil)
	_ pluginsystem.SetupPlugin    = (*fullPlugin)(nil)
	_ pluginsystem.TeardownPlugin = (*fullPlugin)(nil)
	_ pluginsystem.MatchPlugin    = (*fullPlugin)(nil)
)

func TestPluginUnwrapReturnsUnderlying(t *testing.T) {
	type domainObj struct{ name string }
	d := &domainObj{name: "order-service"}
	p := &barePlugin{mockPlugin: &mockPlugin{id: "x", underlying: d}}
	got := p.Unwrap()
	if got != d {
		t.Errorf("Unwrap() returned %v, want %v", got, d)
	}
}

func TestPluginUnwrapNil(t *testing.T) {
	p := &barePlugin{mockPlugin: &mockPlugin{id: "x"}}
	if got := p.Unwrap(); got != nil {
		t.Errorf("Unwrap() = %v, want nil", got)
	}
}

func TestSetupPluginCallsThroughInterface(t *testing.T) {
	p := &setupOnlyPlugin{mockPlugin: &mockPlugin{id: "s"}}
	var sp pluginsystem.SetupPlugin = p
	if err := sp.Setup(context.Background(), nil); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if p.setupCalls != 1 {
		t.Errorf("setupCalls = %d, want 1", p.setupCalls)
	}
}

func TestSetupPluginPropagatesError(t *testing.T) {
	want := errors.New("setup-failure")
	p := &setupOnlyPlugin{mockPlugin: &mockPlugin{id: "s", setupErr: want}}
	if err := p.Setup(context.Background(), nil); err != want {
		t.Errorf("Setup err = %v, want %v", err, want)
	}
}

func TestTeardownPluginCallsThroughInterface(t *testing.T) {
	p := &teardownOnlyPlugin{mockPlugin: &mockPlugin{id: "t"}}
	if err := p.Teardown(context.Background()); err != nil {
		t.Fatalf("Teardown: %v", err)
	}
	if p.teardownCalls != 1 {
		t.Errorf("teardownCalls = %d, want 1", p.teardownCalls)
	}
}

func TestMatchPluginCallsThroughInterface(t *testing.T) {
	p := &fullPlugin{mockPlugin: &mockPlugin{id: "m", matchResult: true}}
	if !p.Matches(nil) {
		t.Error("Matches() = false, want true")
	}
	if p.matchCalls != 1 {
		t.Errorf("matchCalls = %d, want 1", p.matchCalls)
	}
}

// makeManifest is a test helper.
func makeManifest(tb testing.TB, name, kind string, opts ...func(*pluginsystem.PluginManifest)) *pluginsystem.PluginManifest {
	tb.Helper()
	m := &pluginsystem.PluginManifest{
		SchemaVersion:  "1",
		Name:           name,
		Kind:           kind,
		KindAPIVersion: "1",
		CoreVersion:    "0.1.0",
		Runtime:        pluginsystem.RuntimeInProcess,
	}
	for _, opt := range opts {
		opt(m)
	}
	if err := m.Validate(); err != nil {
		tb.Fatalf("makeManifest invalid for %q: %v", name, err)
	}
	return m
}

func withPriority(p int) func(*pluginsystem.PluginManifest) {
	return func(m *pluginsystem.PluginManifest) { m.Priority = p }
}

func withDependsOn(deps ...string) func(*pluginsystem.PluginManifest) {
	return func(m *pluginsystem.PluginManifest) { m.DependsOn = deps }
}
