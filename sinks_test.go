package pluginsystem_test

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

func TestNoOpProgressSinkSwallowsAll(t *testing.T) {
	var sink pluginsystem.NoOpProgressSink
	// Should not panic.
	sink.Report(pluginsystem.Progress{Current: 1, Total: 10})
	sink.Done()
	sink.Error(errors.New("ignored"))
}

func TestMockProgressSinkRecords(t *testing.T) {
	sink := pluginsystem.NewMockProgressSink()
	sink.Report(pluginsystem.Progress{Current: 1, Total: 10, Message: "step-1"})
	sink.Report(pluginsystem.Progress{Current: 5, Total: 10})
	sink.Done()
	sink.Error(errors.New("an-error"))

	reports := sink.Reports()
	if len(reports) != 2 {
		t.Fatalf("got %d reports, want 2", len(reports))
	}
	if reports[0].Current != 1 || reports[0].Message != "step-1" {
		t.Errorf("report[0] = %+v", reports[0])
	}
	if !sink.DoneCalled() {
		t.Error("DoneCalled = false, want true")
	}
	errs := sink.Errors()
	if len(errs) != 1 || errs[0].Error() != "an-error" {
		t.Errorf("Errors = %v", errs)
	}
}

func TestMockProgressSinkReportsReturnCopy(t *testing.T) {
	sink := pluginsystem.NewMockProgressSink()
	sink.Report(pluginsystem.Progress{Current: 1})
	got := sink.Reports()
	got[0].Current = 999
	got2 := sink.Reports()
	if got2[0].Current != 1 {
		t.Errorf("Reports() returned shared slice; got %d after mutation", got2[0].Current)
	}
}

func TestMockProgressSinkConcurrent(t *testing.T) {
	sink := pluginsystem.NewMockProgressSink()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sink.Report(pluginsystem.Progress{Current: n})
		}(i)
	}
	wg.Wait()
	if got := len(sink.Reports()); got != 100 {
		t.Errorf("got %d reports under concurrency, want 100", got)
	}
}

func TestInMemoryCheckpointStoreRoundtrip(t *testing.T) {
	store := pluginsystem.NewInMemoryCheckpointStore()
	payload := []byte("checkpoint-bytes")
	if err := store.Save("k", payload); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := store.Load("k")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("got %q, want %q", got, payload)
	}
}

func TestInMemoryCheckpointStoreLoadMissing(t *testing.T) {
	store := pluginsystem.NewInMemoryCheckpointStore()
	got, err := store.Load("absent")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestInMemoryCheckpointStoreDefensiveCopyOnSave(t *testing.T) {
	store := pluginsystem.NewInMemoryCheckpointStore()
	payload := []byte("original")
	if err := store.Save("k", payload); err != nil {
		t.Fatalf("Save: %v", err)
	}
	// Caller mutates the slice after save.
	payload[0] = 'X'
	got, _ := store.Load("k")
	if string(got) != "original" {
		t.Errorf("Save did not copy; got %q after caller mutation", got)
	}
}

func TestInMemoryCheckpointStoreDefensiveCopyOnLoad(t *testing.T) {
	store := pluginsystem.NewInMemoryCheckpointStore()
	if err := store.Save("k", []byte("xyz")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got1, _ := store.Load("k")
	got1[0] = 'A'
	got2, _ := store.Load("k")
	if string(got2) != "xyz" {
		t.Errorf("Load did not copy; got %q after caller mutation", got2)
	}
}

func TestInMemoryCheckpointStoreClear(t *testing.T) {
	store := pluginsystem.NewInMemoryCheckpointStore()
	_ = store.Save("k", []byte("v"))
	if err := store.Clear("k"); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	got, _ := store.Load("k")
	if got != nil {
		t.Errorf("after Clear, got %v, want nil", got)
	}
	// Clear is idempotent.
	if err := store.Clear("absent"); err != nil {
		t.Fatalf("Clear of absent key: %v", err)
	}
}

func TestResolveProgressSinkNilFallback(t *testing.T) {
	got := pluginsystem.ResolveProgressSink(nil)
	if _, ok := got.(pluginsystem.NoOpProgressSink); !ok {
		t.Errorf("expected NoOpProgressSink, got %T", got)
	}
}

func TestResolveProgressSinkPassthrough(t *testing.T) {
	custom := pluginsystem.NewMockProgressSink()
	got := pluginsystem.ResolveProgressSink(custom)
	if got != custom {
		t.Errorf("expected pass-through of custom sink, got %T", got)
	}
}

func TestIndeterminateTotalSentinel(t *testing.T) {
	if pluginsystem.IndeterminateTotal != -1 {
		t.Errorf("IndeterminateTotal = %d, want -1", pluginsystem.IndeterminateTotal)
	}
}
