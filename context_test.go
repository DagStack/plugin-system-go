package pluginsystem_test

import (
	"errors"
	"log/slog"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func TestNoOpTenantContextGrantsAll(t *testing.T) {
	tc := pluginsystem.NoOpTenantContext{}
	if err := tc.CheckAccess("repo", "abc", "read"); err != nil {
		t.Errorf("NoOpTenantContext.CheckAccess returned %v, want nil", err)
	}
}

func TestPluginContextTenantOrDefault(t *testing.T) {
	t.Run("nil_context", func(t *testing.T) {
		var ctx *pluginsystem.PluginContext
		got := ctx.TenantOrDefault()
		if _, ok := got.(pluginsystem.NoOpTenantContext); !ok {
			t.Errorf("expected NoOpTenantContext, got %T", got)
		}
	})
	t.Run("nil_tenant_field", func(t *testing.T) {
		ctx := &pluginsystem.PluginContext{}
		got := ctx.TenantOrDefault()
		if _, ok := got.(pluginsystem.NoOpTenantContext); !ok {
			t.Errorf("expected NoOpTenantContext, got %T", got)
		}
	})
	t.Run("custom_tenant", func(t *testing.T) {
		mock := &mockTenant{denyAll: true}
		ctx := &pluginsystem.PluginContext{Tenant: mock}
		got := ctx.TenantOrDefault()
		if got != mock {
			t.Errorf("expected supplied tenant, got %T", got)
		}
		if err := got.CheckAccess("k", "id", "act"); !errors.Is(err, pluginsystem.ErrTenantAccessDenied) {
			t.Errorf("expected ErrTenantAccessDenied, got %v", err)
		}
	})
}

func TestPluginContextFieldsAccessible(t *testing.T) {
	logger := slog.Default()
	ctx := &pluginsystem.PluginContext{
		Config:   map[string]any{"k": "v"},
		Logger:   logger,
		Metadata: map[string]any{"phase": "phase-c"},
		Extras:   map[string]any{"x": 1},
	}
	if ctx.Config["k"] != "v" {
		t.Errorf("Config not stored correctly: %v", ctx.Config)
	}
	if ctx.Logger != logger {
		t.Errorf("Logger not stored")
	}
	if ctx.Metadata["phase"] != "phase-c" {
		t.Errorf("Metadata not stored")
	}
	if ctx.Extras["x"] != 1 {
		t.Errorf("Extras not stored")
	}
}

// mockTenant is a TenantContext stub used in tests.
type mockTenant struct{ denyAll bool }

func (m *mockTenant) CheckAccess(string, string, string) error {
	if m.denyAll {
		return pluginsystem.ErrTenantAccessDenied
	}
	return nil
}
