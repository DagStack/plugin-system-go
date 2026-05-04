package pluginsystem

import (
	"fmt"
	"sort"
)

// TopoSort returns manifests in topological order by depends_on. Tiebreak:
// at equal graph depth — priority desc, then name asc. Mirrors the Python
// implementation so both bindings produce identical setup orders for the
// same input set.
//
// A depends_on entry that points to a missing plugin does NOT cause a sort
// failure (ADR-0002 §"Conflict resolution"); such plugins remain in the
// output and the registry decides whether to mark them unavailable. The
// helper FindUnresolvedDependsOn surfaces those names.
func TopoSort(manifests []*PluginManifest) ([]*PluginManifest, error) {
	if len(manifests) == 0 {
		return nil, nil
	}

	byName := make(map[string]*PluginManifest, len(manifests))
	for _, m := range manifests {
		byName[m.Name] = m
	}

	dependents := make(map[string]map[string]struct{}, len(manifests))
	indegree := make(map[string]int, len(manifests))
	for _, m := range manifests {
		indegree[m.Name] = 0
	}

	for _, m := range manifests {
		for _, dep := range m.DependsOn {
			if _, ok := byName[dep]; !ok {
				// Unresolved dep — skipped in graph (registry handles it).
				continue
			}
			ds, exists := dependents[dep]
			if !exists {
				ds = make(map[string]struct{})
				dependents[dep] = ds
			}
			if _, dup := ds[m.Name]; dup {
				// Duplicate declaration — do not count twice.
				continue
			}
			ds[m.Name] = struct{}{}
			indegree[m.Name]++
		}
	}

	rank := func(a, b string) bool {
		ma := byName[a]
		mb := byName[b]
		if ma.Priority != mb.Priority {
			return ma.Priority > mb.Priority // priority desc
		}
		return ma.Name < mb.Name
	}

	var ready []string
	for name, d := range indegree {
		if d == 0 {
			ready = append(ready, name)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return rank(ready[i], ready[j]) })

	ordered := make([]*PluginManifest, 0, len(manifests))
	for len(ready) > 0 {
		name := ready[0]
		ready = ready[1:]
		ordered = append(ordered, byName[name])

		var newReady []string
		for dep := range dependents[name] {
			indegree[dep]--
			if indegree[dep] == 0 {
				newReady = append(newReady, dep)
			}
		}
		if len(newReady) > 0 {
			combined := append(ready, newReady...) //nolint:gocritic // reslicing intended
			sort.Slice(combined, func(i, j int) bool { return rank(combined[i], combined[j]) })
			ready = combined
		}
	}

	if len(ordered) != len(manifests) {
		var stuck []string
		for name, d := range indegree {
			if d > 0 {
				stuck = append(stuck, name)
			}
		}
		sort.Strings(stuck)
		edge := findCycleEdge(stuck, byName)
		return nil, fmt.Errorf("%w: among plugins %v: %s",
			ErrDependencyCycle, stuck, edge)
	}

	return ordered, nil
}

func findCycleEdge(candidates []string, byName map[string]*PluginManifest) string {
	if len(candidates) == 0 {
		return "<unknown>"
	}
	candidateSet := make(map[string]struct{}, len(candidates))
	for _, c := range candidates {
		candidateSet[c] = struct{}{}
	}
	type frame struct {
		node string
		path []string
	}
	visited := make(map[string]struct{})
	stack := []frame{{candidates[0], []string{candidates[0]}}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, seen := visited[f.node]; seen {
			continue
		}
		visited[f.node] = struct{}{}
		m, ok := byName[f.node]
		if !ok {
			continue
		}
		for _, dep := range m.DependsOn {
			if _, in := candidateSet[dep]; !in {
				continue
			}
			for i, p := range f.path {
				if p == dep {
					loop := append([]string{}, f.path[i:]...)
					loop = append(loop, dep)
					return joinPath(loop)
				}
			}
			next := append([]string{}, f.path...)
			next = append(next, dep)
			stack = append(stack, frame{dep, next})
		}
	}
	return joinPath(candidates)
}

func joinPath(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += " -> " + parts[i]
	}
	return out
}

// CollectBlockedBy returns the transitive set of plugin names that depend on
// failed (directly or indirectly). Used by SetupAll to skip dependents of a
// crashed plugin (ADR-0002 §"Partial-failure"). The failed plugin itself is
// not included in the result.
func CollectBlockedBy(failed string, manifests []*PluginManifest) map[string]struct{} {
	dependents := make(map[string]map[string]struct{})
	for _, m := range manifests {
		for _, dep := range m.DependsOn {
			ds, ok := dependents[dep]
			if !ok {
				ds = make(map[string]struct{})
				dependents[dep] = ds
			}
			ds[m.Name] = struct{}{}
		}
	}
	blocked := make(map[string]struct{})
	stack := []string{failed}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for dep := range dependents[current] {
			if _, seen := blocked[dep]; seen {
				continue
			}
			blocked[dep] = struct{}{}
			stack = append(stack, dep)
		}
	}
	return blocked
}

// FindUnresolvedDependsOn returns plugins whose depends_on lists reference
// names that are not present in manifests. Registry uses the result to mark
// such plugins unavailable and skip them in SetupAll.
func FindUnresolvedDependsOn(manifests []*PluginManifest) map[string][]string {
	known := make(map[string]struct{}, len(manifests))
	for _, m := range manifests {
		known[m.Name] = struct{}{}
	}
	out := make(map[string][]string)
	for _, m := range manifests {
		var missing []string
		for _, dep := range m.DependsOn {
			if _, ok := known[dep]; !ok {
				missing = append(missing, dep)
			}
		}
		if len(missing) > 0 {
			out[m.Name] = missing
		}
	}
	return out
}
