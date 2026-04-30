package pluginsystem_test

import (
	"errors"
	"strings"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func TestTopoSortEmpty(t *testing.T) {
	got, err := pluginsystem.TopoSort(nil)
	if err != nil {
		t.Fatalf("TopoSort(nil) err = %v", err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestTopoSortNoDeps(t *testing.T) {
	a := makeManifest(t, "alpha", "k", withPriority(10))
	b := makeManifest(t, "beta", "k", withPriority(20))
	c := makeManifest(t, "gamma", "k", withPriority(20))

	got, err := pluginsystem.TopoSort([]*pluginsystem.PluginManifest{a, b, c})
	if err != nil {
		t.Fatalf("TopoSort: %v", err)
	}
	// All have indegree 0; tiebreak: priority desc, then name asc.
	wantOrder := []string{"beta", "gamma", "alpha"}
	if len(got) != 3 {
		t.Fatalf("len(got) = %d", len(got))
	}
	for i, m := range got {
		if m.Name != wantOrder[i] {
			t.Errorf("idx %d: got %q, want %q", i, m.Name, wantOrder[i])
		}
	}
}

func TestTopoSortLinearDeps(t *testing.T) {
	a := makeManifest(t, "a", "k")
	b := makeManifest(t, "b", "k", withDependsOn("a"))
	c := makeManifest(t, "c", "k", withDependsOn("b"))

	got, err := pluginsystem.TopoSort([]*pluginsystem.PluginManifest{c, a, b})
	if err != nil {
		t.Fatalf("TopoSort: %v", err)
	}
	want := []string{"a", "b", "c"}
	for i, m := range got {
		if m.Name != want[i] {
			t.Errorf("idx %d: got %q, want %q (got order: %v)", i, m.Name, want[i], names(got))
		}
	}
}

func TestTopoSortUnresolvedDepsKeepsManifest(t *testing.T) {
	a := makeManifest(t, "a", "k")
	b := makeManifest(t, "b", "k", withDependsOn("missing"))

	got, err := pluginsystem.TopoSort([]*pluginsystem.PluginManifest{a, b})
	if err != nil {
		t.Fatalf("TopoSort: %v", err)
	}
	// Unresolved dep is ignored — both end up in output.
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
}

func TestTopoSortCycleDetected(t *testing.T) {
	a := makeManifest(t, "a", "k", withDependsOn("c"))
	b := makeManifest(t, "b", "k", withDependsOn("a"))
	c := makeManifest(t, "c", "k", withDependsOn("b"))

	_, err := pluginsystem.TopoSort([]*pluginsystem.PluginManifest{a, b, c})
	if err == nil {
		t.Fatal("expected cycle error")
	}
	if !errors.Is(err, pluginsystem.ErrDependencyCycle) {
		t.Errorf("err does not wrap ErrDependencyCycle: %v", err)
	}
	if !strings.Contains(err.Error(), "->") {
		t.Errorf("cycle path missing in %q", err)
	}
}

func TestTopoSortDuplicateDependsOn(t *testing.T) {
	a := makeManifest(t, "a", "k")
	b := makeManifest(t, "b", "k", withDependsOn("a", "a"))
	got, err := pluginsystem.TopoSort([]*pluginsystem.PluginManifest{a, b})
	if err != nil {
		t.Fatalf("TopoSort: %v", err)
	}
	if len(got) != 2 || got[0].Name != "a" {
		t.Errorf("unexpected order: %v", names(got))
	}
}

func TestFindUnresolvedDependsOn(t *testing.T) {
	a := makeManifest(t, "a", "k")
	b := makeManifest(t, "b", "k", withDependsOn("missing-1", "a"))
	c := makeManifest(t, "c", "k", withDependsOn("missing-2"))

	got := pluginsystem.FindUnresolvedDependsOn([]*pluginsystem.PluginManifest{a, b, c})
	if got["a"] != nil {
		t.Errorf("a should not have unresolved deps, got %v", got["a"])
	}
	if len(got["b"]) != 1 || got["b"][0] != "missing-1" {
		t.Errorf("b unresolved = %v, want [missing-1]", got["b"])
	}
	if len(got["c"]) != 1 || got["c"][0] != "missing-2" {
		t.Errorf("c unresolved = %v, want [missing-2]", got["c"])
	}
}

func TestCollectBlockedBy(t *testing.T) {
	a := makeManifest(t, "a", "k")
	b := makeManifest(t, "b", "k", withDependsOn("a"))
	c := makeManifest(t, "c", "k", withDependsOn("b"))
	d := makeManifest(t, "d", "k", withDependsOn("c"))
	independent := makeManifest(t, "indep", "k")

	got := pluginsystem.CollectBlockedBy("a",
		[]*pluginsystem.PluginManifest{a, b, c, d, independent})
	want := []string{"b", "c", "d"}
	if len(got) != len(want) {
		t.Fatalf("got %d blocked, want %d (got %v)", len(got), len(want), got)
	}
	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("expected %q in blocked set, got %v", name, got)
		}
	}
	if _, ok := got["indep"]; ok {
		t.Errorf("indep wrongly listed as blocked")
	}
	if _, ok := got["a"]; ok {
		t.Errorf("failed plugin should not be in own blocked set")
	}
}

func TestCollectBlockedByNoDependents(t *testing.T) {
	a := makeManifest(t, "a", "k")
	got := pluginsystem.CollectBlockedBy("a", []*pluginsystem.PluginManifest{a})
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestTeardownErrorsZero(t *testing.T) {
	te := &pluginsystem.TeardownErrors{}
	if !strings.Contains(te.Error(), "0 error(s)") {
		t.Errorf("Error() = %q", te.Error())
	}
}

func names(ms []*pluginsystem.PluginManifest) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Name
	}
	return out
}
