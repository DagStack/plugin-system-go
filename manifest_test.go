package pluginsystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsystem "go.dagstack.dev/plugin-system"
)

const validManifestYAML = `
schema_version: "1"
name: foo-plugin
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
priority: 100
`

func TestSupportedSchemaVersionConstants(t *testing.T) {
	if pluginsystem.SupportedSchemaVersion != "1" {
		t.Errorf("SupportedSchemaVersion = %q, want \"1\"", pluginsystem.SupportedSchemaVersion)
	}
	if pluginsystem.MiddlewarePriorityThreshold != 1000 {
		t.Errorf("MiddlewarePriorityThreshold = %d, want 1000", pluginsystem.MiddlewarePriorityThreshold)
	}
}

func TestRuntimeIsValid(t *testing.T) {
	cases := []struct {
		runtime pluginsystem.Runtime
		want    bool
	}{
		{pluginsystem.RuntimeInProcess, true},
		{pluginsystem.RuntimeMCPStdio, true},
		{pluginsystem.RuntimeMCPHTTP, true},
		{pluginsystem.Runtime("unknown"), false},
		{pluginsystem.Runtime(""), false},
	}
	for _, tc := range cases {
		t.Run(string(tc.runtime), func(t *testing.T) {
			if got := tc.runtime.IsValid(); got != tc.want {
				t.Errorf("Runtime(%q).IsValid() = %v, want %v", tc.runtime, got, tc.want)
			}
		})
	}
}

func TestExecutionModelIsValid(t *testing.T) {
	cases := []struct {
		em   pluginsystem.ExecutionModel
		want bool
	}{
		{pluginsystem.ExecutionModelAsync, true},
		{pluginsystem.ExecutionModelSync, true},
		{pluginsystem.ExecutionModelThreadCPUBound, true},
		{pluginsystem.ExecutionModelProcessCPUBound, true},
		{pluginsystem.ExecutionModel("nope"), false},
	}
	for _, tc := range cases {
		t.Run(string(tc.em), func(t *testing.T) {
			if got := tc.em.IsValid(); got != tc.want {
				t.Errorf("ExecutionModel(%q).IsValid() = %v", tc.em, got)
			}
		})
	}
}

func TestIdempotencyModeIsValid(t *testing.T) {
	cases := []struct {
		im   pluginsystem.IdempotencyMode
		want bool
	}{
		{pluginsystem.IdempotencyOutputHash, true},
		{pluginsystem.IdempotencyInputHash, true},
		{pluginsystem.IdempotencyNone, true},
		{pluginsystem.IdempotencyMode("garbage"), false},
	}
	for _, tc := range cases {
		t.Run(string(tc.im), func(t *testing.T) {
			if got := tc.im.IsValid(); got != tc.want {
				t.Errorf("IdempotencyMode(%q).IsValid() = %v", tc.im, got)
			}
		})
	}
}

func TestLoadManifestFromBytesValid(t *testing.T) {
	m, err := pluginsystem.LoadManifestFromBytes([]byte(validManifestYAML))
	if err != nil {
		t.Fatalf("LoadManifestFromBytes returned %v", err)
	}
	if m.Name != "foo-plugin" {
		t.Errorf("Name = %q, want \"foo-plugin\"", m.Name)
	}
	if m.Runtime != pluginsystem.RuntimeInProcess {
		t.Errorf("Runtime = %q", m.Runtime)
	}
	// Defaults should be filled.
	if m.StartupTimeoutSec != 30 {
		t.Errorf("StartupTimeoutSec default = %d, want 30", m.StartupTimeoutSec)
	}
	if m.TeardownTimeoutSec != 15 {
		t.Errorf("TeardownTimeoutSec default = %d, want 15", m.TeardownTimeoutSec)
	}
	if m.ExecutionModel != pluginsystem.ExecutionModelSync {
		t.Errorf("ExecutionModel default = %q, want sync", m.ExecutionModel)
	}
	if m.UnitOfWork.IdempotencyMode != pluginsystem.IdempotencyNone {
		t.Errorf("UnitOfWork.IdempotencyMode default = %q, want none", m.UnitOfWork.IdempotencyMode)
	}
}

func TestLoadManifestFromBytesMalformed(t *testing.T) {
	_, err := pluginsystem.LoadManifestFromBytes([]byte("\tinvalid: : :"))
	if err == nil {
		t.Fatal("expected error on malformed YAML")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}

func TestValidateMissingRequired(t *testing.T) {
	cases := []struct {
		name     string
		yaml     string
		wantText string
	}{
		{"missing_name", `
schema_version: "1"
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
`, "name is required"},
		{"missing_kind", `
schema_version: "1"
name: foo
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
`, "kind is required"},
		{"missing_runtime", `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
`, "runtime is required"},
		{"missing_kind_api_version", `
schema_version: "1"
name: foo
kind: encoder
core_version: "0.1.0"
runtime: in_process
`, "kind_api_version is required"},
		{"missing_core_version", `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
runtime: in_process
`, "core_version is required"},
		{"missing_schema_version", `
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
`, "schema_version is required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pluginsystem.LoadManifestFromBytes([]byte(tc.yaml))
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
				t.Errorf("does not wrap ErrManifestInvalid: %v", err)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err, tc.wantText)
			}
		})
	}
}

func TestValidateRuntimeInvalid(t *testing.T) {
	yaml := `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: bogus
`
	_, err := pluginsystem.LoadManifestFromBytes([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for invalid runtime")
	}
	if !strings.Contains(err.Error(), "runtime") {
		t.Errorf("error %q does not mention runtime", err)
	}
}

func TestValidateTryFirstAndTryLast(t *testing.T) {
	yaml := `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
tryfirst: true
trylast: true
`
	_, err := pluginsystem.LoadManifestFromBytes([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for tryfirst+trylast")
	}
	if !strings.Contains(err.Error(), "tryfirst and trylast") {
		t.Errorf("error %q missing tryfirst/trylast: ", err)
	}
}

func TestValidateNegativePriority(t *testing.T) {
	yaml := `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
priority: -5
`
	_, err := pluginsystem.LoadManifestFromBytes([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for negative priority")
	}
	if !strings.Contains(err.Error(), "priority") {
		t.Errorf("error %q missing priority", err)
	}
}

func TestValidateMCPHTTPRequiresEndpoint(t *testing.T) {
	yaml := `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: mcp_http
`
	_, err := pluginsystem.LoadManifestFromBytes([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for missing endpoint")
	}
	if !strings.Contains(err.Error(), "endpoint is required") {
		t.Errorf("error %q missing endpoint requirement", err)
	}
}

func TestValidateEndpointForbiddenForOtherRuntimes(t *testing.T) {
	yaml := `
schema_version: "1"
name: foo
kind: encoder
kind_api_version: "1"
core_version: "0.1.0"
runtime: in_process
endpoint: http://example.test/
`
	_, err := pluginsystem.LoadManifestFromBytes([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for endpoint on in_process")
	}
	if !strings.Contains(err.Error(), "endpoint is only allowed") {
		t.Errorf("error %q missing endpoint constraint", err)
	}
}

func TestValidateInvalidExecutionModel(t *testing.T) {
	m := &pluginsystem.PluginManifest{
		SchemaVersion:  "1",
		Name:           "foo",
		Kind:           "encoder",
		KindAPIVersion: "1",
		CoreVersion:    "0.1.0",
		Runtime:        pluginsystem.RuntimeInProcess,
		ExecutionModel: pluginsystem.ExecutionModel("nope"),
	}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "execution_model") {
		t.Fatalf("expected execution_model error, got %v", err)
	}
}

func TestValidateInvalidIdempotency(t *testing.T) {
	m := &pluginsystem.PluginManifest{
		SchemaVersion:  "1",
		Name:           "foo",
		Kind:           "encoder",
		KindAPIVersion: "1",
		CoreVersion:    "0.1.0",
		Runtime:        pluginsystem.RuntimeInProcess,
		UnitOfWork: pluginsystem.UnitOfWorkSpec{
			IdempotencyMode: pluginsystem.IdempotencyMode("nope"),
		},
	}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "idempotency_mode") {
		t.Fatalf("expected idempotency_mode error, got %v", err)
	}
}

func TestValidateNegativeEstimatedDuration(t *testing.T) {
	m := &pluginsystem.PluginManifest{
		SchemaVersion:  "1",
		Name:           "foo",
		Kind:           "encoder",
		KindAPIVersion: "1",
		CoreVersion:    "0.1.0",
		Runtime:        pluginsystem.RuntimeInProcess,
		UnitOfWork: pluginsystem.UnitOfWorkSpec{
			EstimatedDurationSec: -1,
		},
	}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "estimated_duration_sec") {
		t.Fatalf("expected estimated_duration_sec error, got %v", err)
	}
}

func TestLoadManifestFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dagstack.yaml")
	if err := os.WriteFile(path, []byte(validManifestYAML), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	m, err := pluginsystem.LoadManifestFromFile(path)
	if err != nil {
		t.Fatalf("LoadManifestFromFile: %v", err)
	}
	if m.Name != "foo-plugin" {
		t.Errorf("Name = %q", m.Name)
	}
}

func TestLoadManifestFromFileMissing(t *testing.T) {
	_, err := pluginsystem.LoadManifestFromFile("/nonexistent/path/to/dagstack.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}

func TestLoadManifestFromFileBadContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dagstack.yaml")
	if err := os.WriteFile(path, []byte("not: : valid"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := pluginsystem.LoadManifestFromFile(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestLoadManifestFromMap(t *testing.T) {
	raw := map[string]any{
		"schema_version":   "1",
		"name":             "test-tool",
		"kind":             "tool",
		"kind_api_version": "1",
		"core_version":     "0.1.0",
		"runtime":          "in_process",
	}
	m, err := pluginsystem.LoadManifestFromMap(raw)
	if err != nil {
		t.Fatalf("LoadManifestFromMap: %v", err)
	}
	if m.Name != "test-tool" {
		t.Errorf("Name = %q", m.Name)
	}
}

func TestLoadManifestFromMapInvalid(t *testing.T) {
	raw := map[string]any{
		"name": "missing-other-fields",
	}
	_, err := pluginsystem.LoadManifestFromMap(raw)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("not wrapped: %v", err)
	}
}

func TestLoadManifestReader(t *testing.T) {
	r := strings.NewReader(validManifestYAML)
	m, err := pluginsystem.LoadManifest(r)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if m.Name != "foo-plugin" {
		t.Errorf("Name = %q", m.Name)
	}
}

// failingReader always returns an error from Read.
type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) {
	return 0, errors.New("io-failure")
}

func TestLoadManifestReadError(t *testing.T) {
	_, err := pluginsystem.LoadManifest(failingReader{})
	if err == nil {
		t.Fatal("expected read error")
	}
	if !errors.Is(err, pluginsystem.ErrManifestInvalid) {
		t.Errorf("err does not wrap ErrManifestInvalid: %v", err)
	}
}

func TestValidateIsIdempotent(t *testing.T) {
	m, err := pluginsystem.LoadManifestFromBytes([]byte(validManifestYAML))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for i := 0; i < 3; i++ {
		if err := m.Validate(); err != nil {
			t.Errorf("Validate() call #%d: %v", i, err)
		}
	}
}
