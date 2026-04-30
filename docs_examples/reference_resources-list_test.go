// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/reference/resources-list.mdx`.
//
// The page documents the *planned* typed catalogue (`Clock`, `Rng`,
// `HTTPClient`, `BlobStore`, `TempDir`) and explicitly flags it as a Phase 2
// deliverable for the Go binding. The shipped surface today is just
// `Resources.Get(name) (any, error)` — see the `:::info What ships` admonition
// at the top of the page, which calls out:
//
//   "The Go binding exports only the open Resources interface … the typed-
//   interface catalogue and the test fakes are a Phase 2 deliverable. Today,
//   a Go plugin pulls a host-supplied resource through ctx.Resources.Get and
//   the plugin author defines the local interface they expect."
//
// The runnable Go snippet inside that admonition is the canonical pattern,
// and that is what this test mirrors. The remaining Go TabItems on the page
// show planned signatures with no concrete implementation — those are
// preserved verbatim under skipped tests so the audit counts the page and
// future work can flesh them out once the typed catalogue lands.

package docs_examples_test

import (
	"fmt"
	"testing"
	"time"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// docsClock mirrors the local `clock` interface declared in the
// "What ships in go.dagstack.dev/plugin-system 0.1.x" admonition snippet.
type docsClock interface {
	Now() time.Time
}

// fixedNowClock satisfies docsClock with a frozen wall clock.
type fixedNowClock struct{ at time.Time }

func (c *fixedNowClock) Now() time.Time { return c.at }

// resourcesMap is a tiny Resources implementation used to host the snippet —
// the docs prose calls out that "applications and tests inject their own
// implementation that satisfies the protocol".
type resourcesMap struct{ items map[string]any }

func (r *resourcesMap) Get(name string) (any, error) {
	if v, ok := r.items[name]; ok {
		return v, nil
	}
	return nil, fmt.Errorf("resource %q is not registered", name)
}

// TestResourcesListLocalInterfacePattern mirrors the canonical
// "declare-the-shape-locally + Get + assert" snippet from the Go binding's
// admonition on the resources-list page.
func TestResourcesListLocalInterfacePattern(t *testing.T) {
	now := time.Date(2026, 4, 28, 12, 0, 0, 0, time.UTC)
	pluginCtx := &pluginsystem.PluginContext{
		Resources: &resourcesMap{items: map[string]any{
			"clock": &fixedNowClock{at: now},
		}},
	}

	// --- snippet start (resources-list / 0.1.x local-interface pattern) ---
	raw, err := pluginCtx.Resources.Get("clock")
	if err != nil {
		t.Fatal(err)
	}
	c, ok := raw.(docsClock)
	if !ok {
		t.Fatalf("resource 'clock' does not satisfy the expected interface")
	}
	// --- snippet end ------------------------------------------------------

	if got := c.Now(); !got.Equal(now) {
		t.Errorf("Now() = %v, want %v", got, now)
	}
}

// TestResourcesListMissingReturnsError mirrors the failure-mode contract
// implied by the snippet — Resources.Get on a name nobody registered must
// return an error so the plugin can short-circuit Setup.
func TestResourcesListMissingReturnsError(t *testing.T) {
	res := &resourcesMap{items: map[string]any{}}
	_, err := res.Get("clock")
	if err == nil {
		t.Fatal("Get on an unknown resource must return an error")
	}
}

// TestResourcesListPlannedClockInterface preserves the planned `Clock`
// interface signature from the page. The Go binding does not yet export a
// concrete `Clock` type — Phase 2 will. Today the test is a smoke skip that
// keeps the snippet visible for the audit.
func TestResourcesListPlannedClockInterface(t *testing.T) {
	t.Skip("Snippet describes the planned Phase 2 typed catalogue; the Go binding ships only the open Resources interface in 0.1.x. The snippet is preserved verbatim for cross-binding parity.")

	// --- snippet start (resources-list / planned clock interface) -------
	// type Clock interface {
	//     Now() time.Time
	//     MonotonicNs() int64
	// }
	// --- snippet end ----------------------------------------------------
}

// TestResourcesListPlannedRngInterface preserves the planned `Rng` interface.
func TestResourcesListPlannedRngInterface(t *testing.T) {
	t.Skip("Phase 2 typed catalogue — see TestResourcesListPlannedClockInterface.")

	// --- snippet start (resources-list / planned rng interface) ---------
	// type Rng interface {
	//     NextFloat() float64
	//     NextInt(low, high int) int
	//     UUID4() string
	//     Choice(items []any) any
	// }
	// --- snippet end ----------------------------------------------------
}

// TestResourcesListPlannedHTTPClientInterface preserves the planned
// `HTTPClient` interface.
func TestResourcesListPlannedHTTPClientInterface(t *testing.T) {
	t.Skip("Phase 2 typed catalogue — see TestResourcesListPlannedClockInterface.")

	// --- snippet start (resources-list / planned http_client interface) -
	// type HTTPClient interface {
	//     Get(url string, headers map[string]string) (*HTTPResponse, error)
	//     Post(url string, body any, headers map[string]string) (*HTTPResponse, error)
	//     Put(url string, body any, headers map[string]string) (*HTTPResponse, error)
	//     Delete(url string, headers map[string]string) (*HTTPResponse, error)
	// }
	// --- snippet end ----------------------------------------------------
}

// TestResourcesListPlannedBlobStoreInterface preserves the planned
// `BlobStore` interface.
func TestResourcesListPlannedBlobStoreInterface(t *testing.T) {
	t.Skip("Phase 2 typed catalogue — see TestResourcesListPlannedClockInterface.")

	// --- snippet start (resources-list / planned blob_store interface) --
	// type BlobStore interface {
	//     Put(key string, data []byte, contentType string) error
	//     Get(key string) ([]byte, error)
	//     Delete(key string) error
	//     List(prefix string) ([]string, error)
	//     Exists(key string) (bool, error)
	// }
	// --- snippet end ----------------------------------------------------
}

// TestResourcesListPlannedTempDirInterface preserves the planned `TempDir`
// interface.
func TestResourcesListPlannedTempDirInterface(t *testing.T) {
	t.Skip("Phase 2 typed catalogue — see TestResourcesListPlannedClockInterface.")

	// --- snippet start (resources-list / planned tmpdir interface) ------
	// type TempDir interface {
	//     Path() string
	//     CreateFile(name, suffix string) (string, error)
	//     CreateSubdir(name string) (string, error)
	// }
	// --- snippet end ----------------------------------------------------
}
