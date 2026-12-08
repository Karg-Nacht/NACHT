# NACHT 0.2.0 implementation audit

## Baseline

The workspace contains the 0.1.1 source, Windows and Linux release artifacts, cached Go dependencies, and WiX. No Git metadata or workspace instructions were found. The bundled Go toolchain passed `go test ./...`, `go vet ./...`, and a Windows amd64 build before source edits.

## Integration points

| Area | Existing implementation | 0.2.0 work |
|---|---|---|
| Autonomous Core | `app` composes `core.Registry` and typed `telemetry` providers. Registry owns discovery, scheduling, fallback and health. | Share these data sources with scan checks and preserve existing CLI contracts. |
| Diagnostics | `app.Checks` powers Doctor and the diagnostics tab. Existing checks use telemetry, permission state and provider health. | Add a profile registry and bounded execution alongside Doctor. Keep detailed scan output separate from existing Doctor JSON. |
| Control | CLI and TUI call `control.Manager`. Windows adapter directly requests termination and service mutation rights. The discovery probe also requests terminate rights. | Reject legacy commands with a policy exit code. Block Manager and Native entry points, remove Windows mutations, and preserve read-only inspection. |
| Configuration | `config.Bootstrap` loads TOML, preserves unknown fields, and maintains a pre-migration backup. | Add validated Windows scan preferences and a v1 backup without changing the Linux schema. |
| TUI | Bubble Tea, Bubbles text input and Lip Gloss. Existing dashboard, detail views, resize logic and square graphs. | Reuse the model, navigation and detail views with asynchronous scan commands. |
| Packaging | PowerShell portable build, WiX x64 MSI and GoReleaser configuration. Existing MSI installs for the machine. | Use a separate Windows release folder and preserve existing Linux artifacts. Verify installation only where the host permits a controlled test. |

## Collection risks

Windows sources differ in privileges and may block or return incomplete inventories. Keep collection bounded and preserve partial evidence, including permission and timeout states. Keep external commands restricted to explicit system executables and fixed arguments. Use structured evidence, conservative security rules, and report redaction before writing history.

## Windows 0.2.0 verification

| Check | Result |
|---|---|
| Go tests, vet and Windows amd64 build | Passed with the workspace toolchain. Tests cover registry selection, scan concurrency and deadlines, cancellation with persisted results, synthetic findings, report rendering and redaction, schema migration, and native read-only policy enforcement. |
| Existing CLI | Status, System, Processes, Process Inspect, Storage, Services, Service Status, Capabilities, Providers, and Doctor produced parseable JSON with exit code 0 on the test host. Forced process termination and confirmed service start, stop and restart returned code 5. |
| Profile smoke | All seven profiles produced structured output on Windows 11 Pro x64. Quick, Full, Security and Startup returned partial results when access or telemetry was incomplete. Network and Performance completed. Custom was checked both with ordinary inventory and optional integrity checks selected. |
| Integrity and signatures | The standard-user run verified the permission outcome of the three opt-in integrity tools. Their elevated results remain unverified. Local executable inspection returned valid embedded and Windows catalog signatures, unsigned observations, and unavailable states. |
| Report workflow | Fresh isolated profiles, HTML, JSON, Markdown and TXT exports, scan comparison, and cancellation with partial history passed. |
| Interactive terminal | Real Windows ConPTY launch, live monitoring, square graph glyph, narrow resize, navigation, a Quick Check, and clean exit passed. Five seconds of idle dashboard monitoring used approximately 0.94% of one logical CPU and peaked at 22.5 MiB working set on this host. |
| Distribution | WiX built the unsigned x64 MSI. Administrative extraction succeeded, the extracted executable ran, and its SHA-256 matched the portable executable. Release checksums were independently rechecked. |
| MSI per-machine install and uninstall | Windows Installer returned 1603 with error 1925 under the standard token. The check found no installed binary, NACHT registration, or machine PATH change. Successful installation and uninstallation remain unverified. |
| Linux | The source cross-compiled for amd64. Existing Linux 0.1.1 release artifacts were retained. |

Security coverage is limited to the configured local inventory and rules. The policy collector reports UAC settings. The scan does not sample online certificate revocation or run active network probes. Startup targets with unresolved paths and protected processes remain visible with incomplete metadata.
