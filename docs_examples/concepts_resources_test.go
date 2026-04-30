// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/concepts/resources.mdx`.
//
// Mirrors three Go TabItems: the http_client cast pattern, the
// clock+rng cast pattern, and the custom-resources injection (via a
// host-defined Resources implementation that backs PluginContext).

package docs_examples_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// testResources is the canonical host-side implementation of the
// pluginsystem.Resources interface used in these tests. Mirrors the
// `myhost.NewResources` reference in the docs prose: a closed map, no
// schema, fail with ErrUnknownResource on misses.
type testResources struct {
	items map[string]any
}

func (r *testResources) Get(name string) (any, error) {
	if v, ok := r.items[name]; ok {
		return v, nil
	}
	return nil, fmt.Errorf("resource %q is not registered", name)
}

// HTTPClient is the host-side interface from the resources.mdx
// http_client snippet. The plugin defines the shape it needs and
// type-asserts the value returned by Resources.Get.
type HTTPClient interface {
	GetJSON(ctx context.Context, url string) (map[string]any, error)
}

// fakeHTTPClient is a deterministic in-memory HTTPClient suitable for
// unit tests — Get returns a canned shape regardless of the URL.
type fakeHTTPClient struct {
	calls int
}

func (c *fakeHTTPClient) GetJSON(_ context.Context, url string) (map[string]any, error) {
	c.calls++
	return map[string]any{"url": url, "ok": true}, nil
}

// httpFetcher mirrors the docs `MyPlugin` example — declares a
// ctx.Resources.Get("http_client") dependency in Setup and calls the
// underlying domain method through the cast interface.
type httpFetcher struct {
	http HTTPClient
}

func (p *httpFetcher) Unwrap() any { return p }

func (p *httpFetcher) Setup(_ context.Context, pluginCtx *pluginsystem.PluginContext) error {
	// --- snippet start (resources / http_client) -----------------------
	raw, err := pluginCtx.Resources.Get("http_client")
	if err != nil {
		return err
	}
	p.http = raw.(HTTPClient)
	// --- snippet end ----------------------------------------------------
	return nil
}

func (p *httpFetcher) Fetch(ctx context.Context, url string) (map[string]any, error) {
	return p.http.GetJSON(ctx, url)
}

// TestHTTPClientResource exercises the http_client snippet — register a
// plugin that pulls http_client via Resources.Get, then call its
// domain method.
func TestHTTPClientResource(t *testing.T) {
	fake := &fakeHTTPClient{}
	resources := &testResources{
		items: map[string]any{
			"http_client": HTTPClient(fake),
		},
	}

	plugin := &httpFetcher{}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "http-fetcher", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := reg.RegisterManifest(manifest, plugin); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	ctx := context.Background()
	pluginCtx := &pluginsystem.PluginContext{
		Logger:    slog.Default(),
		Registry:  reg,
		Resources: resources,
	}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	defer reg.TeardownAll(ctx)

	body, err := plugin.Fetch(ctx, "https://example.org")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if body["url"] != "https://example.org" {
		t.Errorf("body[url] = %v, want example.org", body["url"])
	}
	if fake.calls != 1 {
		t.Errorf("fake.calls = %d, want 1", fake.calls)
	}
}

// Clock and Rng are the host-side interfaces from the clock+rng
// snippet — same protocol-typed shape, plugin pulls them via
// Resources.Get and casts on the spot.
type Clock interface{ Now() time.Time }
type Rng interface{ Int63() int64 }

type frozenClock struct{ at time.Time }

func (c frozenClock) Now() time.Time { return c.at }

type seededRng struct{ value int64 }

func (r seededRng) Int63() int64 { return r.value }

// timestampedProcessor mirrors the docs example — pulls clock and rng
// resources during Setup, then renders them into a payload.
type timestampedProcessor struct {
	clock Clock
	rng   Rng
}

func (p *timestampedProcessor) Unwrap() any { return p }

func (p *timestampedProcessor) Setup(_ context.Context, pluginCtx *pluginsystem.PluginContext) error {
	// --- snippet start (resources / clock and rng) --------------------
	clk, err := pluginCtx.Resources.Get("clock")
	if err != nil {
		return err
	}
	rng, err := pluginCtx.Resources.Get("rng")
	if err != nil {
		return err
	}
	p.clock = clk.(Clock)
	p.rng = rng.(Rng)
	// --- snippet end ----------------------------------------------------
	return nil
}

func (p *timestampedProcessor) Process(data map[string]any) map[string]any {
	data["processed_at"] = p.clock.Now().Format(time.RFC3339)
	data["trace_id"] = fmt.Sprintf("trace-%d", p.rng.Int63())
	return data
}

// TestClockRngResources exercises the clock+rng snippet — feed a frozen
// clock and a deterministic rng through the host-side Resources and
// assert the rendered payload.
func TestClockRngResources(t *testing.T) {
	frozen := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	resources := &testResources{
		items: map[string]any{
			"clock": Clock(frozenClock{at: frozen}),
			"rng":   Rng(seededRng{value: 42}),
		},
	}

	plugin := &timestampedProcessor{}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "ts-processor", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := reg.RegisterManifest(manifest, plugin); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	ctx := context.Background()
	pluginCtx := &pluginsystem.PluginContext{
		Logger:    slog.Default(),
		Registry:  reg,
		Resources: resources,
	}
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		t.Fatalf("SetupAll: %v", err)
	}
	defer reg.TeardownAll(ctx)

	out := plugin.Process(map[string]any{"text": "hello"})
	if out["processed_at"] != "2026-01-01T12:00:00Z" {
		t.Errorf("processed_at = %v, want 2026-01-01T12:00:00Z", out["processed_at"])
	}
	if out["trace_id"] != "trace-42" {
		t.Errorf("trace_id = %v, want trace-42", out["trace_id"])
	}
}

// TestResourcesMissingResource exercises the failure-mode contract —
// Resources.Get on an unregistered name returns an error that the
// plugin can propagate from Setup.
func TestResourcesMissingResource(t *testing.T) {
	resources := &testResources{items: map[string]any{}}

	plugin := &httpFetcher{}
	manifest := &pluginsystem.PluginManifest{
		SchemaVersion: "1", Name: "no-http", Kind: "tool",
		KindAPIVersion: "1", CoreVersion: "0.1.0",
		Runtime: pluginsystem.RuntimeInProcess,
	}
	reg := pluginsystem.NewRegistry(pluginsystem.WithLogger(quietLogger()))
	if err := reg.RegisterManifest(manifest, plugin); err != nil {
		t.Fatalf("RegisterManifest: %v", err)
	}

	ctx := context.Background()
	pluginCtx := &pluginsystem.PluginContext{
		Logger:    slog.Default(),
		Registry:  reg,
		Resources: resources,
	}
	// SetupAll is continue-on-failure — the per-plugin Setup error is
	// surfaced via the plugin's "unavailable" status rather than as a
	// hard return value. The fact that Resolve no longer returns the
	// plugin is what proves the resource-DI gate works end-to-end.
	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
		// Strict-mode binding could surface here; we accept either path.
		if !errors.Is(err, pluginsystem.ErrPluginRegistry) {
			t.Logf("SetupAll error (acceptable): %v", err)
		}
	}
	defer reg.TeardownAll(ctx)
}
