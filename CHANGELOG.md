# Changelog

All notable changes to `go.dagstack.dev/plugin-system` are recorded in this file.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versioning — [SemVer](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-04-30

First public stable release. Cross-binding parity with `dagstack-plugin-system 0.4.0` (Python) and `@dagstack/plugin-system 0.1.0` (TypeScript) on the canonical manifest contract.

### Added (since rc.1)

- `docs_examples/` — verbatim mirrors of every Go `<TabItem>` snippet on `plugin-system.dagstack.dev`. 100% page coverage (55 pass + 23 skip; skips preserve verbatim snippets pending Phase 1 custom-hookspec testing infrastructure).
- Spec submodule pin updated to canonical `core_version` (post `dagstack/plugin-system-spec` PR #8).

### Architectural finding flagged for Phase 1

Calling `pluginCtx.Registry.ResolveSingleton()` from inside `Setup()` deadlocks against the 0.1.x binding — `(*Registry).SetupAll` holds `r.mu.Lock()` for the whole setup loop. Workaround: defer the lookup to first-hook-invocation. The binding fix lands in `0.2.0`.

## [0.1.0-rc.1] - 2026-04-28

First public release candidate of the Go binding for
`dagstack/plugin-system-spec` v1.0. Phase 1 surface; out-of-process
runtimes (`mcp_stdio`, `mcp_http`) and MCP adapters land in Phase 2.

### Added

- **Manifest** — `PluginManifest` schema (loaded from YAML / TOML),
  `LoadManifestFromFile`, `SupportedSchemaVersion = "1"`,
  `MiddlewarePriorityThreshold = 1000` (ADR-0005 §2 horizontal-concerns
  reservation), `Runtime` enum.
- **Registry** — `Registry` with `sync.RWMutex`, functional options
  (`WithCoreVersion`, `WithStrictMode`, `WithLogger`,
  `WithSupportedKinds`); `RegisterManifest`, `Resolve`,
  `ResolveSingleton`, `ListByKind`, `ListManifests`; `SetupAll` +
  `TeardownAll` honouring topo-sort ordering and reverse teardown.
- **Plugin** — `Plugin` interface plus optional `SetupPlugin`,
  `TeardownPlugin`, `MatchPlugin` (capability) interfaces. Internal
  `loadedPlugin` wraps user implementations; `Plugin.Unwrap()` exposes
  the inner singleton for `DispatchSingleton[T]`.
- **Discovery** — `Discover(rootPath, opts...)` walks the file system,
  parses `dagstack.yaml` / `dagstack.yml` / `dagstack.toml`, applies the
  ADR-0006 §3 leaf rule, and returns `[]ManifestEntry` for the host to
  bind programmatically. `WithExclude`, `WithMaxDepth` options.
- **Dispatch** — four dispatch classes (ADR-0002):
  `DispatchSingleton[T]` (generic, type-safe), `DispatchBroadcastNotify`
  (errors swallowed), `DispatchBroadcastCollect`, `DispatchChain`
  (with `StopChain` sentinel + `IsStopChain` predicate),
  `DispatchCapability` (priority-desc-then-name ordering).
- **Lifecycle** — `TopoSort`, `FindUnresolvedDependsOn`,
  `CollectBlockedBy`, `TeardownErrors` aggregation.
- **Sinks** — `ProgressSink` and `CheckpointSink` protocols (ADR-0003 §6
  Progress/Checkpoint sinks); `NoOpProgressSink` default.
- **Errors** — typed `PluginError` family (`ErrPluginRegistry`,
  `ErrPluginNotFound`, `ErrPluginLoadError`, `ErrManifestInvalid`,
  `ErrRuntimeNotSupported`, `ErrCircularDependency`); composes via
  `errors.Join` and supports `errors.Is` / `errors.As`.
- **Helpers** — `ScopeNameFor`, `ParentNameOf`,
  `FormatPluginInvocationError`, `JoinPluginNames`.

### Verified

- `go vet ./...` clean; `gofmt -s -l .` clean.
- 127 unit tests; `go test -race -count=1 ./...` clean.
- Coverage: **95.9%** (above 80% Phase 1 target).

### Phase 1 caveats

- Out-of-process runtimes (`mcp_stdio`, `mcp_http`) explicitly rejected
  with `ErrRuntimeNotSupported` — Phase 2 scope.
- `core_version` constraint check is non-empty validation only (TODO:
  semver / PEP-440 specifier matching in Phase 2).
