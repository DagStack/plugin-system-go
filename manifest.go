package pluginsystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// SupportedSchemaVersion identifies the manifest schema version that this
// binding accepts. Matches the Python binding's SUPPORTED_SCHEMA_VERSION;
// bumped on breaking changes to the manifest format.
const SupportedSchemaVersion = "1"

// MiddlewarePriorityThreshold is the priority value at and above which
// horizontal middleware (governance / quota / observability) is reserved.
// ADR-0005 §2 — business plugins should keep priority < 1000.
const MiddlewarePriorityThreshold = 1000

// Runtime enumerates the manifest runtime targets. Matches ADR-0001 §Runtime.
type Runtime string

const (
	RuntimeInProcess Runtime = "in_process"
	RuntimeMCPStdio  Runtime = "mcp_stdio"
	RuntimeMCPHTTP   Runtime = "mcp_http"
)

// IsValid reports whether r is one of the recognised runtimes.
func (r Runtime) IsValid() bool {
	switch r {
	case RuntimeInProcess, RuntimeMCPStdio, RuntimeMCPHTTP:
		return true
	}
	return false
}

// ExecutionModel enumerates plugin execution models. Matches ADR-0003.
type ExecutionModel string

const (
	ExecutionModelAsync           ExecutionModel = "async"
	ExecutionModelSync            ExecutionModel = "sync"
	ExecutionModelThreadCPUBound  ExecutionModel = "thread_cpu_bound"
	ExecutionModelProcessCPUBound ExecutionModel = "process_cpu_bound"
)

// IsValid reports whether e is a recognised execution model.
func (e ExecutionModel) IsValid() bool {
	switch e {
	case ExecutionModelAsync, ExecutionModelSync,
		ExecutionModelThreadCPUBound, ExecutionModelProcessCPUBound:
		return true
	}
	return false
}

// IdempotencyMode enumerates how a long-running plugin's outputs may be
// reused. Matches ADR-0003 §Inv. 5.
type IdempotencyMode string

const (
	IdempotencyOutputHash IdempotencyMode = "output_hash"
	IdempotencyInputHash  IdempotencyMode = "input_hash"
	IdempotencyNone       IdempotencyMode = "none"
)

// IsValid reports whether i is a recognised idempotency mode.
func (i IdempotencyMode) IsValid() bool {
	switch i {
	case IdempotencyOutputHash, IdempotencyInputHash, IdempotencyNone:
		return true
	}
	return false
}

// ResourcesSpec declares required and optional named resources. Matches the
// Python `ResourcesSpec` model. Phase 1 of the Go binding records the fields
// but does not yet inject; that arrives with the Resources DI port.
type ResourcesSpec struct {
	Required []string `yaml:"required" json:"required"`
	Optional []string `yaml:"optional" json:"optional"`
}

// UnitOfWorkSpec declares the unit-of-work semantics of a long-running
// plugin (ADR-0003 §Inv. 5).
type UnitOfWorkSpec struct {
	Declared             bool            `yaml:"declared"               json:"declared"`
	PartitionKey         string          `yaml:"partition_key"          json:"partition_key,omitempty"`
	EstimatedDurationSec int             `yaml:"estimated_duration_sec" json:"estimated_duration_sec,omitempty"`
	IdempotencyMode      IdempotencyMode `yaml:"idempotency_mode"       json:"idempotency_mode,omitempty"`
	Checkpointable       bool            `yaml:"checkpointable"         json:"checkpointable,omitempty"`
}

// PluginManifest is the validated, language-neutral plugin descriptor.
// Field set follows ADR-0001 §"Manifest" plus ADR-0002 / ADR-0003 extensions.
//
// All required fields must be populated by the loader; cross-field invariants
// (e.g. endpoint required for mcp_http) are enforced by Validate.
type PluginManifest struct {
	// Core required fields (ADR-0001).
	SchemaVersion  string  `yaml:"schema_version"   json:"schema_version"`
	Name           string  `yaml:"name"             json:"name"`
	Kind           string  `yaml:"kind"             json:"kind"`
	KindAPIVersion string  `yaml:"kind_api_version" json:"kind_api_version"`
	CoreVersion    string  `yaml:"core_version"     json:"core_version"`
	Runtime        Runtime `yaml:"runtime"          json:"runtime"`

	// Metadata (ADR-0001).
	License    string `yaml:"license,omitempty"    json:"license,omitempty"`
	Maintainer string `yaml:"maintainer,omitempty" json:"maintainer,omitempty"`
	Homepage   string `yaml:"homepage,omitempty"   json:"homepage,omitempty"`

	// Security / sandbox declaration (ADR-0001).
	Capabilities []string `yaml:"capabilities,omitempty" json:"capabilities,omitempty"`

	// Hook invocation semantics (ADR-0002).
	Priority           int      `yaml:"priority"             json:"priority"`
	DependsOn          []string `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	TryFirst           bool     `yaml:"tryfirst,omitempty"   json:"tryfirst,omitempty"`
	TryLast            bool     `yaml:"trylast,omitempty"    json:"trylast,omitempty"`
	StartupTimeoutSec  int      `yaml:"startup_timeout_sec"  json:"startup_timeout_sec,omitempty"`
	TeardownTimeoutSec int      `yaml:"teardown_timeout_sec" json:"teardown_timeout_sec,omitempty"`

	// Dispatch-by-capability (ADR-0002 §4).
	SupportsLanguages  []string `yaml:"supports_languages,omitempty"  json:"supports_languages,omitempty"`
	SupportsExtensions []string `yaml:"supports_extensions,omitempty" json:"supports_extensions,omitempty"`
	SupportsMIMETypes  []string `yaml:"supports_mime_types,omitempty" json:"supports_mime_types,omitempty"`
	Fallback           bool     `yaml:"fallback,omitempty"            json:"fallback,omitempty"`

	// Orchestration-neutral runtime (ADR-0003).
	ExecutionModel ExecutionModel `yaml:"execution_model,omitempty"   json:"execution_model,omitempty"`
	InProcessOnly  bool           `yaml:"in_process_only,omitempty"   json:"in_process_only,omitempty"`
	Resources      ResourcesSpec  `yaml:"resources,omitempty"         json:"resources,omitempty"`
	UnitOfWork     UnitOfWorkSpec `yaml:"unit_of_work,omitempty"      json:"unit_of_work,omitempty"`

	// Runtime-specific entry-point fields. All optional; the validation
	// below enforces "endpoint required iff runtime == mcp_http".
	EntryPoint  string            `yaml:"entry_point,omitempty"  json:"entry_point,omitempty"`
	HealthCheck string            `yaml:"health_check,omitempty" json:"health_check,omitempty"`
	Command     []string          `yaml:"command,omitempty"      json:"command,omitempty"`
	Env         map[string]string `yaml:"env,omitempty"          json:"env,omitempty"`
	URL         string            `yaml:"url,omitempty"          json:"url,omitempty"`
	Endpoint    string            `yaml:"endpoint,omitempty"     json:"endpoint,omitempty"`
	Auth        map[string]any    `yaml:"auth,omitempty"         json:"auth,omitempty"`
}

// applyDefaults backfills numeric / enum fields that have a documented
// default per ADR (matches pydantic Field(default=...) on the Python side).
// Called by both LoadManifest variants and by Validate as a last-resort
// safety net for hand-built manifests.
func (m *PluginManifest) applyDefaults() {
	if m.StartupTimeoutSec == 0 {
		m.StartupTimeoutSec = 30
	}
	if m.TeardownTimeoutSec == 0 {
		m.TeardownTimeoutSec = 15
	}
	if m.ExecutionModel == "" {
		m.ExecutionModel = ExecutionModelSync
	}
	if m.UnitOfWork.IdempotencyMode == "" {
		m.UnitOfWork.IdempotencyMode = IdempotencyNone
	}
}

// Validate runs schema-level + cross-field checks on the manifest. Returns a
// joined error wrapping ErrManifestInvalid so callers can branch on
// errors.Is(err, ErrManifestInvalid). The function is idempotent — the
// registry calls it before storing the manifest.
//
//nolint:gocyclo // cross-field validation is intentionally linear.
func (m *PluginManifest) Validate() error {
	m.applyDefaults()

	var problems []string

	if m.SchemaVersion == "" {
		problems = append(problems, "schema_version is required")
	}
	if m.Name == "" {
		problems = append(problems, "name is required")
	}
	if m.Kind == "" {
		problems = append(problems, "kind is required")
	}
	if m.KindAPIVersion == "" {
		problems = append(problems, "kind_api_version is required")
	}
	if m.CoreVersion == "" {
		problems = append(problems, "core_version is required")
	}
	if m.Runtime == "" {
		problems = append(problems, "runtime is required")
	} else if !m.Runtime.IsValid() {
		problems = append(problems, fmt.Sprintf("runtime %q is not one of [in_process, mcp_stdio, mcp_http]", m.Runtime))
	}

	if m.Priority < 0 {
		problems = append(problems, "priority must be >= 0")
	}
	if m.StartupTimeoutSec <= 0 {
		problems = append(problems, "startup_timeout_sec must be positive")
	}
	if m.TeardownTimeoutSec <= 0 {
		problems = append(problems, "teardown_timeout_sec must be positive")
	}

	if m.TryFirst && m.TryLast {
		problems = append(problems, "tryfirst and trylast cannot both be true")
	}

	if m.ExecutionModel != "" && !m.ExecutionModel.IsValid() {
		problems = append(problems, fmt.Sprintf("execution_model %q is invalid", m.ExecutionModel))
	}

	if m.UnitOfWork.IdempotencyMode != "" && !m.UnitOfWork.IdempotencyMode.IsValid() {
		problems = append(problems, fmt.Sprintf("unit_of_work.idempotency_mode %q is invalid", m.UnitOfWork.IdempotencyMode))
	}
	if m.UnitOfWork.EstimatedDurationSec < 0 {
		problems = append(problems, "unit_of_work.estimated_duration_sec must be >= 0")
	}

	if m.Runtime == RuntimeMCPHTTP && m.Endpoint == "" {
		problems = append(problems, "endpoint is required when runtime='mcp_http'")
	}
	if m.Runtime != RuntimeMCPHTTP && m.Endpoint != "" {
		problems = append(problems, "endpoint is only allowed when runtime='mcp_http'")
	}

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrManifestInvalid, strings.Join(problems, "; "))
}

// LoadManifest reads a manifest from a YAML byte stream and validates it.
// The Python binding parses TOML; the Go binding accepts the
// language-neutral YAML form (matches the spec _meta/ source-of-truth and is
// consistent with how the spec emits manifests). TOML parsing can be added
// without breaking source compatibility behind a separate constructor when
// a downstream needs it.
func LoadManifest(r io.Reader) (*PluginManifest, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: read manifest: %v", ErrManifestInvalid, err)
	}
	return LoadManifestFromBytes(data)
}

// LoadManifestFromBytes parses raw YAML bytes into a PluginManifest and
// validates it.
func LoadManifestFromBytes(data []byte) (*PluginManifest, error) {
	var m PluginManifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%w: malformed YAML: %v", ErrManifestInvalid, err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// LoadManifestFromFile reads the manifest from path and validates it.
// File extension is informational only — the parser uses YAML semantics
// regardless. Errors that originate from os.Open / read are wrapped with
// ErrManifestInvalid so callers can match on a single sentinel.
func LoadManifestFromFile(path string) (*PluginManifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot open %s: %v", ErrManifestInvalid, path, err)
	}
	defer func() { _ = f.Close() }()
	m, loadErr := LoadManifest(f)
	if loadErr != nil {
		return nil, loadErr
	}
	return m, nil
}

// LoadManifestFromMap parses a generic map into a PluginManifest. Useful for
// loaders that already have a structured representation (admin API, env var
// payload, embedded fixture).
func LoadManifestFromMap(raw map[string]any) (*PluginManifest, error) {
	// Round-trip via YAML to reuse field tags + unmarshal logic. Cheap for
	// small maps; alternatives (mapstructure) add a dependency we do not
	// otherwise need.
	data, err := yaml.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot encode manifest map: %v", ErrManifestInvalid, err)
	}
	return LoadManifestFromBytes(data)
}

// errIsManifestProblem is a small helper for tests that want to assert on
// any manifest validation failure, including those joined with extra info.
func errIsManifestProblem(err error) bool {
	return err != nil && errors.Is(err, ErrManifestInvalid)
}
