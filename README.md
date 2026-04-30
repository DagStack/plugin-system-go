# go.dagstack.dev/plugin-system

Go binding for [`dagstack/plugin-system-spec`](https://github.com/dagstack/plugin-system-spec) — an orchestration-neutral plugin framework with a manifest-driven registry, hookspec dispatch classes, lifecycle ordering, and file-based discovery.

Module path: `go.dagstack.dev/plugin-system` (vanity URL backed by `github.com/dagstack/plugin-system-go`).

**Status: Phase 1 (v0.1.x).** In-process surface ships: `PluginManifest` schema, `Registry`, lifecycle topo-sort, file-based discovery, and the four broadcast / chain / capability dispatchers. Out-of-process runtimes (`mcp_stdio`, `mcp_http`) and MCP adapters land in Phase 2.

## Install

```bash
go get go.dagstack.dev/plugin-system@latest
```

Go 1.22+.

## Quick start

```go
import (
    "context"

    pluginsystem "go.dagstack.dev/plugin-system"
)

func main() {
    reg := pluginsystem.NewRegistry(pluginsystem.WithCoreVersion("0.2.0"))

    if err := reg.RegisterManifest(manifest, plugin); err != nil {
        log.Fatal(err)
    }

    pluginCtx := &pluginsystem.PluginContext{
        // resources, services, observability sinks injected by the host
    }
    if err := reg.SetupAll(context.Background(), pluginCtx); err != nil {
        log.Fatal(err)
    }
    defer reg.TeardownAll(context.Background())

    // Dispatch via the four classes:
    result := pluginsystem.DispatchSingleton[Encoder](reg, "encoder")
    pluginsystem.DispatchBroadcastNotify(reg, "on_request", request)
    results := pluginsystem.DispatchBroadcastCollect(reg, "validate", input)
    final := pluginsystem.DispatchChain(reg, "transform", payload)
}
```

## Spec

The normative contract lives at [`dagstack/plugin-system-spec`](https://github.com/dagstack/plugin-system-spec) (ADR-0001..0006). The Python reference implementation is at [`dagstack/plugin-system-python`](https://github.com/dagstack/plugin-system-python); the TypeScript binding is at [`@dagstack/plugin-system`](https://www.npmjs.com/package/@dagstack/plugin-system).

## Documentation

Full documentation site (English + Russian): [plugin-system.dagstack.dev](https://plugin-system.dagstack.dev).

## License

Apache-2.0.

## Related repositories

- [`dagstack/plugin-system-spec`](https://github.com/dagstack/plugin-system-spec) — the normative ADRs.
- [`dagstack/plugin-system-python`](https://github.com/dagstack/plugin-system-python) — Python binding.
- [`dagstack/plugin-system-typescript`](https://github.com/dagstack/plugin-system-typescript) — TypeScript / Node.js binding.
- [`dagstack/plugin-system-docs`](https://github.com/dagstack/plugin-system-docs) — sister docs site.
