package pluginsystem

import (
	"sync"
)

// Progress is the unit of work reported via ProgressSink.Report. Total may
// be -1 to signal indeterminate progress (no known upper bound).
type Progress struct {
	Current int
	Total   int
	Message string
}

// IndeterminateTotal is the sentinel for unknown totals. Use it instead of
// the more-fragile zero value so a "no progress yet" Progress{} stays valid.
const IndeterminateTotal = -1

// NoOpProgressSink is the default ProgressSink that drops every event.
// Returned by ResolveProgressSink when ctx.Progress is nil so plugins can
// call Report unconditionally.
type NoOpProgressSink struct{}

// Report implements ProgressSink.
func (NoOpProgressSink) Report(_ Progress) {}

// Done implements ProgressSink.
func (NoOpProgressSink) Done() {}

// Error implements ProgressSink.
func (NoOpProgressSink) Error(_ error) {}

// MockProgressSink records every call for assertions in tests. Mirrors the
// Python MockProgressSink so cross-binding test fixtures share an idea of
// what a "captured progress" looks like.
type MockProgressSink struct {
	mu         sync.Mutex
	reports    []Progress
	doneCalled bool
	errors     []error
}

// NewMockProgressSink returns an empty MockProgressSink.
func NewMockProgressSink() *MockProgressSink {
	return &MockProgressSink{}
}

// Report appends to the captured reports list.
func (m *MockProgressSink) Report(p Progress) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reports = append(m.reports, p)
}

// Done marks DoneCalled true.
func (m *MockProgressSink) Done() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.doneCalled = true
}

// Error appends to the captured errors list.
func (m *MockProgressSink) Error(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errors = append(m.errors, err)
}

// Reports returns a copy of the captured Progress values.
func (m *MockProgressSink) Reports() []Progress {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Progress, len(m.reports))
	copy(out, m.reports)
	return out
}

// DoneCalled reports whether Done was called at least once.
func (m *MockProgressSink) DoneCalled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.doneCalled
}

// Errors returns a copy of the captured error values.
func (m *MockProgressSink) Errors() []error {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]error, len(m.errors))
	copy(out, m.errors)
	return out
}

// InMemoryCheckpointStore is a map-backed CheckpointStore suitable for tests
// and as the default in PluginContext. Save / Load round-trip is
// byte-equal as required by ADR-0003 §7.
type InMemoryCheckpointStore struct {
	mu    sync.Mutex
	store map[string][]byte
}

// NewInMemoryCheckpointStore returns an empty CheckpointStore.
func NewInMemoryCheckpointStore() *InMemoryCheckpointStore {
	return &InMemoryCheckpointStore{store: make(map[string][]byte)}
}

// Save persists payload under key. The slice is copied so caller mutations
// after the call do not corrupt stored bytes.
func (s *InMemoryCheckpointStore) Save(key string, payload []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]byte, len(payload))
	copy(cp, payload)
	s.store[key] = cp
	return nil
}

// Load returns the bytes saved under key, or nil if the key is absent. The
// returned slice is a copy.
func (s *InMemoryCheckpointStore) Load(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.store[key]
	if !ok {
		return nil, nil
	}
	cp := make([]byte, len(v))
	copy(cp, v)
	return cp, nil
}

// Clear removes the bytes stored under key. No-op if the key is absent.
func (s *InMemoryCheckpointStore) Clear(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.store, key)
	return nil
}

// ResolveProgressSink returns the supplied sink, or NoOpProgressSink when
// the argument is nil. Plugins call this once and cache the result so they
// don't need a nil-check on every Report.
func ResolveProgressSink(sink ProgressSink) ProgressSink {
	if sink == nil {
		return NoOpProgressSink{}
	}
	return sink
}
