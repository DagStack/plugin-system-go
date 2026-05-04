package pluginsystem_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func TestErrPluginRegistryIsRoot(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"manifest_invalid", pluginsystem.ErrManifestInvalid},
		{"version_incompatible", pluginsystem.ErrVersionIncompatible},
		{"kind_unknown", pluginsystem.ErrKindUnknown},
		{"runtime_not_supported", pluginsystem.ErrRuntimeNotSupported},
		{"plugin_load_error", pluginsystem.ErrPluginLoadError},
		{"ambiguous_plugin", pluginsystem.ErrAmbiguousPlugin},
		{"leak_detected", pluginsystem.ErrLeakDetected},
		{"dependency_cycle", pluginsystem.ErrDependencyCycle},
		{"no_capability_match", pluginsystem.ErrNoCapabilityMatch},
		{"dispatch_mismatch", pluginsystem.ErrDispatchMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(tc.err, pluginsystem.ErrPluginRegistry) {
				t.Errorf("errors.Is(%v, ErrPluginRegistry) = false, want true", tc.err)
			}
		})
	}
}

func TestWrappedErrorsPreserveSentinel(t *testing.T) {
	wrapped := fmt.Errorf("%w: extra context", pluginsystem.ErrManifestInvalid)
	if !errors.Is(wrapped, pluginsystem.ErrManifestInvalid) {
		t.Fatal("wrapped err lost ErrManifestInvalid identity")
	}
	if !errors.Is(wrapped, pluginsystem.ErrPluginRegistry) {
		t.Fatal("wrapped err lost ErrPluginRegistry identity")
	}
}

func TestBroadcastErrorsErrorString(t *testing.T) {
	be := &pluginsystem.BroadcastErrors{
		Errors: []pluginsystem.PluginInvocationError{
			{PluginName: "alpha", Err: errors.New("boom")},
			{PluginName: "beta", Err: errors.New("crash")},
		},
	}
	got := be.Error()
	if !strings.Contains(got, "broadcast dispatch raised in 2 plugin(s)") {
		t.Errorf("missing prefix: %q", got)
	}
	if !strings.Contains(got, "alpha: boom") {
		t.Errorf("missing alpha entry: %q", got)
	}
	if !strings.Contains(got, "beta: crash") {
		t.Errorf("missing beta entry: %q", got)
	}
}

func TestBroadcastErrorsUnwrapsToRegistry(t *testing.T) {
	be := &pluginsystem.BroadcastErrors{
		Errors: []pluginsystem.PluginInvocationError{
			{PluginName: "alpha", Err: errors.New("x")},
		},
	}
	if !errors.Is(be, pluginsystem.ErrPluginRegistry) {
		t.Fatal("BroadcastErrors does not unwrap to ErrPluginRegistry")
	}
}

func TestTeardownErrorsErrorString(t *testing.T) {
	te := &pluginsystem.TeardownErrors{
		Errors: []error{errors.New("a-fail"), errors.New("b-fail")},
	}
	got := te.Error()
	if !strings.Contains(got, "teardown_all completed with 2 error(s)") {
		t.Errorf("missing prefix: %q", got)
	}
	if !strings.Contains(got, "a-fail") || !strings.Contains(got, "b-fail") {
		t.Errorf("missing inner errors: %q", got)
	}
}

func TestTeardownErrorsUnwrapsToRegistry(t *testing.T) {
	te := &pluginsystem.TeardownErrors{Errors: []error{errors.New("x")}}
	if !errors.Is(te, pluginsystem.ErrPluginRegistry) {
		t.Fatal("TeardownErrors does not unwrap to ErrPluginRegistry")
	}
}

func TestErrorsAsForBroadcastErrors(t *testing.T) {
	wrapped := fmt.Errorf("dispatch round failed: %w",
		&pluginsystem.BroadcastErrors{Errors: []pluginsystem.PluginInvocationError{{PluginName: "x", Err: errors.New("y")}}})
	var be *pluginsystem.BroadcastErrors
	if !errors.As(wrapped, &be) {
		t.Fatal("errors.As did not match BroadcastErrors")
	}
	if len(be.Errors) != 1 || be.Errors[0].PluginName != "x" {
		t.Fatalf("unexpected captured: %+v", be.Errors)
	}
}
