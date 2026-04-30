// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/dispatchers/broadcast-notify.mdx`.
//
// The page documents the broadcast-notify dispatcher around a
// `lifecycle_listener` kind. The Go TabItems reference a custom kind
// contract (`LifecycleListener` interface, `RequestEvent` /
// `RequestErrorEvent` value types, `Counters`) — all application-level
// surfaces.
//
// The behavioural contract (Dispatch is fire-and-forget, errors are logged
// but not returned) is already covered by
// `concepts_dispatch_test.go::TestBroadcastNotifyDispatch`. This page's
// snippets layer kind-specific type assertions on top — that needs full
// custom-kind setup, deferred to a Phase 1 follow-up.
//
// The verbatim snippets are preserved between markers.

package docs_examples_test

import (
	"testing"
)

// TestBroadcastNotifyGuideMetricsExporter preserves the page's "Subscriber
// plugins / metrics-exporter" Go snippet — declares the
// `MetricsExporter` plugin with `OnRequestStarted` / `OnRequestFinished`
// methods plus a `Counters` resource the plugin pulls from `Setup`.
func TestBroadcastNotifyGuideMetricsExporter(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (LifecycleListener with RequestEvent, Counters resource) registered by the consumer application; verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (broadcast-notify / metrics exporter) ------------
	// package metrics
	//
	// import "context"
	//
	// type MetricsExporter struct {
	//     counters Counters
	// }
	//
	// func (p *MetricsExporter) OnRequestStarted(ctx context.Context, event RequestEvent) error {
	//     p.counters.Inc("requests_started_total", map[string]string{"path": event.Path})
	//     return nil
	// }
	//
	// func (p *MetricsExporter) OnRequestFinished(ctx context.Context, event RequestEvent) error {
	//     p.counters.Inc("requests_finished_total", nil)
	//     return nil
	// }
	// --- snippet end ----------------------------------------------------
}

// TestBroadcastNotifyGuidePublishEvent preserves the page's "Publishing an
// event" Go snippet — `NewDispatchBroadcastNotify` with kind-typed handler
// closures, fire-and-forget across started / failed.
func TestBroadcastNotifyGuidePublishEvent(t *testing.T) {
	t.Skip("Snippet uses a custom kind contract (LifecycleListener with OnRequestStarted, OnRequestFinished, OnRequestFailed against RequestEvent / RequestErrorEvent); verbatim mirror needs full custom-kind setup. Phase 1 testing-infrastructure follow-up.")

	// --- snippet start (broadcast-notify / publish event) ---------------
	// import (
	//     "context"
	//     "fmt"
	//
	//     pluginsystem "go.dagstack.dev/plugin-system"
	// )
	//
	// notifier := pluginsystem.NewDispatchBroadcastNotify(reg, "lifecycle_listener")
	//
	// func handleRequest(ctx context.Context, req Request) (Response, error) {
	//     notifier.Dispatch(ctx, func(ctx context.Context, p pluginsystem.Plugin) error {
	//         return p.Unwrap().(LifecycleListener).OnRequestStarted(ctx, RequestEvent{
	//             RequestID: req.ID,
	//             Path:      req.Path,
	//         })
	//     })
	//
	//     resp, err := process(ctx, req)
	//     if err != nil {
	//         notifier.Dispatch(ctx, func(ctx context.Context, p pluginsystem.Plugin) error {
	//             return p.Unwrap().(LifecycleListener).OnRequestFailed(ctx, RequestErrorEvent{
	//                 RequestID: req.ID,
	//                 Code:      fmt.Sprintf("%T", err),
	//             })
	//         })
	//     }
	//     return resp, err
	// }
	// --- snippet end ----------------------------------------------------
}
