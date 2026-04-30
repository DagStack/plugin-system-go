package pluginsystem_test

import (
	"errors"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func TestScopeNameFor(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "dagstack.plugin_system.plugins"},
		{"simple", "foo", "dagstack.plugin_system.plugins.foo"},
		{"dotted", "vendor.foo", "dagstack.plugin_system.plugins.vendor.foo"},
		{"hyphen", "my-plugin", "dagstack.plugin_system.plugins.my-plugin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pluginsystem.ScopeNameFor(tc.in); got != tc.want {
				t.Errorf("ScopeNameFor(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParentNameOf(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"toplevel", "foo", ""},
		{"single_dot", "a.b", "a"},
		{"deep", "a.b.c", "a.b"},
		{"trailing_dot", "a.", "a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pluginsystem.ParentNameOf(tc.in); got != tc.want {
				t.Errorf("ParentNameOf(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFormatPluginInvocationError(t *testing.T) {
	t.Run("with_error", func(t *testing.T) {
		got := pluginsystem.FormatPluginInvocationError("foo-plugin", errors.New("boom"))
		want := "foo-plugin: boom"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("nil_error", func(t *testing.T) {
		got := pluginsystem.FormatPluginInvocationError("foo-plugin", nil)
		if got != "foo-plugin" {
			t.Errorf("got %q, want %q", got, "foo-plugin")
		}
	})
}

func TestJoinPluginNames(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"empty", nil, ""},
		{"single", []string{"foo"}, "foo"},
		{"sorted", []string{"foo", "bar", "baz"}, "bar, baz, foo"},
		{"already_sorted", []string{"a", "b", "c"}, "a, b, c"},
		{"reverse", []string{"c", "b", "a"}, "a, b, c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := pluginsystem.JoinPluginNames(tc.in)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestJoinPluginNamesDoesNotMutateInput(t *testing.T) {
	in := []string{"c", "a", "b"}
	original := make([]string, len(in))
	copy(original, in)
	_ = pluginsystem.JoinPluginNames(in)
	for i := range in {
		if in[i] != original[i] {
			t.Errorf("input mutated at idx %d: got %q, want %q", i, in[i], original[i])
		}
	}
}
