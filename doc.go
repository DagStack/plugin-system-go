// Package pluginsystem is the Go binding for dagstack/plugin-system-spec —
// an orchestration-neutral plugin framework with a manifest-driven registry,
// hook dispatch classes, lifecycle ordering, and file-based discovery.
//
// Spec: https://github.com/dagstack/plugin-system-spec (ADR-0001..0006).
// Reference implementation: https://github.com/dagstack/plugin-system-python.
//
// Status: v0.1.0-rc.1 (Phase 1). Core in-process surface is implemented:
// PluginManifest schema, Registry (registration / validation / lookup),
// lifecycle topo-sort, file-based discovery, and the four broadcast / chain /
// capability dispatchers. Out-of-process runtimes (mcp_stdio, mcp_http) and
// MCP adapters land in a follow-up phase.
//
// Typical usage:
//
//	reg := pluginsystem.NewRegistry(pluginsystem.WithCoreVersion("0.2.0"))
//	if err := reg.RegisterManifest(manifest, plugin); err != nil {
//	    log.Fatal(err)
//	}
//	if err := reg.SetupAll(ctx, pluginCtx); err != nil {
//	    log.Fatal(err)
//	}
//	defer reg.TeardownAll(ctx)
//
//	got, err := reg.GetPlugin("tool", pluginsystem.WithName("echo"))
//
// Discovery walks a directory tree for `dagstack.toml` manifests and registers
// the plugins in topo-order:
//
//	registered, err := reg.Discover(ctx, "./plugins")
//
// Dispatchers wrap the registry for hook invocation. For broadcast collect:
//
//	d := pluginsystem.NewBroadcastCollectDispatcher(reg)
//	results, errs := d.Dispatch(ctx, "tool", "describe", pluginCtx)
//
// Identity remains stable: plugins registered through any path (Register,
// RegisterManifest, Discover) become first-class entries in the registry and
// are returned as the same Go interface value from GetPlugin and dispatcher
// candidates.
package pluginsystem
