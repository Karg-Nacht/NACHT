# NACHT
## Technical Specification & Implementation Brief

**Baseline version:** 0.1.0  
**Project type:** Cross-platform CLI / TUI System Utility  
**Primary language:** Go  
**Target platforms:** Windows 11, Linux (Fedora and other major distributions)  
**Architecture:** Modular Monolith  
**Windows release covered by this brief:** 0.2.0 System Intelligence
**Current Linux release:** 0.1.1 Autonomous Core

The control flows and command examples below describe the historical architecture. For the Windows 0.4.0 interface and read-only policy, see the [user guide](USER_GUIDE.md) and [System Intelligence](SYSTEM_INTELLIGENCE.md).

## 0.1.1 release scope

The initial product specification below documents the 0.1.0 foundation. Version 0.1.1 adds per-user bootstrap, versioned TOML migration, capability discovery and provider health, and shared scheduled collection. The command contracts and startup behavior for 0.1.1 are documented in [Architecture](ARCHITECTURE.md), [Providers](PROVIDERS.md) and [User configuration](CONFIGURATION.md).

The release detects local network interfaces and configured addresses. Active network diagnostics and other expansion modules remain future work. Process and service changes retain explicit confirmation, immediate target validation and a local audit record. Resource diagnostics use timed samples and configurable thresholds.

---

# PART I. PRODUCT SPECIFICATION

## 1. Product vision

NACHT is a unified terminal-based computer management environment.

Its purpose is to provide one consistent interface for monitoring, diagnosing, controlling and understanding a computer.

NACHT is not intended to replace the operating system, Task Manager, Resource Monitor or system administration tools individually. It combines their most useful capabilities into a single, coherent environment.

### Core principles

1. **Informative:** display meaningful system information without unnecessary visual noise.
2. **Modular:** every major subsystem must be independent and extensible.
3. **Cross-platform:** Windows and Linux must use the same application interface.
4. **Reliable:** unavailable metrics and failed operations must never crash the application.
5. **Safe control:** potentially destructive operations require explicit confirmation.
6. **Local-first:** no cloud dependencies, accounts, telemetry uploads or mandatory internet connection.
7. **Extensible:** future modules must be addable without rewriting the core.

## 2. Target environment

Primary development and testing environment:

- Windows 11 x64.
- Fedora Linux x64.
- AMD Ryzen 5 7500F.
- NVIDIA RTX 5050 8 GB.
- 32 GB RAM.
- Multiple storage devices.

The application must also work on other supported Windows and Linux configurations.

macOS is not part of version 0.1.0.

## 3. Application structure

NACHT consists of the following modules.

| Module | Responsibility | Priority |
|---|---|---|
| SYSTEM | Hardware and OS monitoring | P0 |
| PROCESSES | Process monitoring and management | P0 |
| STORAGE | Disk and filesystem information | P0 |
| NETWORK | Network information and diagnostics | P1 |
| DIAGNOSTICS | System health checks | P0 |
| CONTROL | Administrative system operations | P0 |
| DEVELOPMENT | Development environment utilities | P2 |
| TERMINAL | Command registry and aliases | P2 |

P0 modules are mandatory for the initial release. P1 and P2 are architectural expansion targets, not reasons to delay the initial release.

---

# 4. SYSTEM MODULE

The SYSTEM module is the central monitoring component.

It must provide detailed information about the computer in real time.

### 4.1 CPU monitoring

Required information:

- CPU manufacturer.
- CPU model.
- Physical core count.
- Logical core count.
- Total CPU utilization.
- Per-core utilization.
- Current frequency, where available.
- Maximum frequency, where available.
- CPU temperature sensors.
- Fan speeds, where available.
- CPU power consumption, where available.
- Load averages on Linux.

Display utilization as percentages.

Historical information should be available through short graphs or utilization timelines.

### 4.2 RAM monitoring

Required information:

- Total RAM.
- Used RAM.
- Available RAM.
- Cached memory, where available.
- Memory utilization percentage.
- Swap/pagefile total.
- Swap/pagefile usage.

Display both absolute values and percentages.

### 4.3 GPU monitoring

Implement a provider-based GPU monitoring system.

Required information, when supported:

- GPU manufacturer.
- GPU model.
- GPU utilization.
- VRAM total.
- VRAM used.
- VRAM available.
- GPU temperature.
- Fan speed.
- GPU power consumption.
- Core clock.
- Memory clock.
- GPU driver information.

Initial provider support:

**NVIDIA**
- Detect `nvidia-smi`.
- Collect metrics through its query interface.
- Support unavailable individual metrics.
- Do not require a separate NVIDIA management daemon.

**Linux hardware sensors**
- Read available hardware sensor information through supported system interfaces.
- Support hwmon and available gopsutil sensor providers.

**Windows hardware sensors**
- Implement a provider interface for Windows sensor sources.
- Support optional external sensor integration where a reliable, documented interface is available.
- Do not require users to install additional drivers or silently install third-party software.

AMD and Intel GPU providers should be designed for future implementation.

IMPORTANT:

Hardware telemetry is capability-dependent. If a temperature, fan speed or power measurement cannot be retrieved, display `N/A` or `UNAVAILABLE`.

Never invent values or substitute zero for an unavailable measurement.

Hardware monitoring must remain read-only in version 0.1.0. Fan control, overclocking and voltage modification are outside the initial scope.

### 4.4 Storage monitoring

For every accessible storage volume:

- Device or volume name.
- Mount point.
- Filesystem type.
- Total capacity.
- Used capacity.
- Available capacity.
- Usage percentage.

Support multiple disks and partitions.

Distinguish between physical devices and logical volumes when the operating system exposes this information.

### 4.5 Operating system information

Display:

- OS name.
- OS version.
- Kernel version.
- Architecture.
- Hostname.
- Uptime.
- System boot time.
- Current user.
- Number of active processes.

### 4.6 Monitoring performance

- Default refresh interval: 1 second.
- Configurable refresh interval.
- Collectors must operate asynchronously.
- TUI rendering must not block while collecting system data.
- Independent metrics must fail independently.
- Avoid excessive external process creation.
- Cache relatively static hardware information.

---

# 5. PROCESSES MODULE

The PROCESSES module provides process inspection and management.

### 5.1 Process table

Display:

- PID.
- Process name.
- CPU utilization.
- Memory consumption.
- Process status.
- User/owner, where available.
- Start time, where available.

### 5.2 Features

- Search by process name.
- Sort by CPU.
- Sort by RAM.
- Sort by PID.
- Filter running processes.
- Open detailed process information.
- Refresh automatically.
- Select an individual process.

### 5.3 Process management

Support:

- Graceful termination.
- Forced termination.
- Permission and ownership checks.

Before termination, show:

- Process name.
- PID.
- Memory consumption.
- CPU utilization.
- Operation being performed.

Require explicit confirmation.

Protect critical operating-system processes and NACHT itself against accidental termination.

Detect PID reuse where possible by validating process start time before executing an action.

---

# 6. STORAGE MODULE

The STORAGE module provides a unified view of available storage.

### Initial functionality

- Detect storage volumes.
- Display capacity.
- Display used and free space.
- Calculate utilization percentage.
- Identify nearly full volumes.
- Sort volumes by usage.

### Future functionality

- Directory size analyzer.
- Large file finder.
- Duplicate file detection.
- Storage visualization.
- Cleanup recommendations.
- Safe cleanup operations.

Do not implement recursive file deletion in version 0.1.0.

---

# 7. DIAGNOSTICS MODULE

The DIAGNOSTICS module performs non-destructive system checks.

### Initial checks

- System information collector availability.
- CPU and RAM metric availability.
- Storage availability.
- Low disk space.
- Hardware sensor availability.
- NVIDIA provider availability.
- Required system utility availability.
- Permission limitations.
- Operating system compatibility.

### Result categories

- OK — check completed successfully.
- INFO — informational result.
- WARNING — potential issue.
- ERROR — operation failed or a significant issue was detected.
- UNAVAILABLE — required information cannot be retrieved.

Each diagnostic result must contain:

- Check name.
- Status.
- Description.
- Evidence.
- Suggested next step, where applicable.

Do not claim that a system component is defective based solely on a high utilization percentage.

Do not automatically repair the system.

---

# 8. CONTROL MODULE

CONTROL provides advanced system management.

Operations must use dedicated operating-system adapters.

Never construct shell commands by concatenating user-provided strings.

Never execute arbitrary commands through the TUI.

### 8.1 Process control

- Terminate process.
- Force terminate process.
- Inspect process ownership.
- Handle access-denied errors.

### 8.2 Service management

Support service inspection and basic control.

Windows:
- Windows Service Control Manager.

Linux:
- systemd where available.

Required operations:

- List services.
- Inspect service status.
- Start service.
- Stop service.
- Restart service.

Do not assume that every Linux distribution uses systemd.

If the service manager is unavailable, report the feature as unsupported.

### 8.3 Administrative operations

Some operations require elevated permissions.

Rules:

- Never silently elevate privileges.
- Never silently execute privileged operations.
- Explain why elevated permissions are required.
- Support execution when NACHT is explicitly started with the necessary permissions.
- Handle permission failures gracefully.
- Do not retain unnecessary privileged background processes.

A future one-shot elevation mechanism may be implemented separately.

### 8.4 Operation safety

All system-changing actions must pass through a shared operation confirmation layer.

The layer must provide:

1. Operation description.
2. Target identification.
3. Impact summary.
4. Permission validation.
5. Explicit confirmation.
6. Execution.
7. Result reporting.
8. Audit event.

For non-interactive commands, destructive actions must require an explicit confirmation flag.

For service control, never disable or delete services in version 0.1.0.

For process termination, never automatically terminate processes based on diagnostic recommendations.

Power management, registry editing, firewall modification and fan control are not required for 0.1.0.

---

# 9. NETWORK MODULE

The NETWORK module is an expansion target, but its architecture should be anticipated.

Planned capabilities:

- Network interface enumeration.
- IPv4/IPv6 information.
- DNS configuration.
- Default gateway.
- Interface status.
- Connectivity testing.
- Latency measurement.
- Active connection inspection.
- Network throughput monitoring.
- Port inspection.

Avoid modifying network configuration in the initial release.

---

# 10. DEVELOPMENT MODULE

Future development-oriented functionality:

- Project registry.
- Project directory navigation.
- Git repository overview.
- Git status.
- Local development server monitoring.
- Listening port inspection.
- Log viewing.
- Project launching.

The module must not become an IDE or duplicate Rote Coding Fraktion.

Its purpose is system-level development workflow management.

---

# PART II. INTERFACE SPECIFICATION

# 11. Visual identity

NACHT uses an industrial terminal aesthetic.

### Design direction

- Dark, nearly black background.
- Muted phosphor-green primary accent.
- Neutral grey information panels.
- Amber warnings.
- Restrained red error states.
- Monospaced typography.
- Thin separators.
- Compact but readable information.
- Minimal decoration.

Avoid excessive gradients, RGB effects, bright backgrounds and unnecessary animations.

### Visual hierarchy

The interface must prioritize:

1. Important system status.
2. Main metrics.
3. Detailed information.
4. Secondary metadata.

The user must be able to understand the current state of the computer at a glance.

### 11.1 Main dashboard

Suggested layout:

```text
NACHT / SYSTEM CONTROL                         v0.1.0
────────────────────────────────────────────────────────

SYSTEM       PROCESSES       STORAGE       DIAGNOSTICS

SYSTEM OVERVIEW

┌──────────────────────┬───────────────────────────────┐
│ CPU                  │ MEMORY                        │
│ AMD Ryzen 5 7500F    │ 32 GB DDR5                    │
│                      │                               │
│ Usage       12.4 %   │ Used             14.2 GB      │
│ Frequency   4.2 GHz  │ Available        17.8 GB      │
│ Temperature  N/A     │ Usage              44 %      │
├──────────────────────┼───────────────────────────────┤
│ GPU                  │ STORAGE                       │
│ NVIDIA RTX 5050      │ NVMe / SSD / HDD              │
│                      │                               │
│ Usage        8.0 %   │ Total            1.48 TB      │
│ VRAM         2.1 GB  │ Available          820 GB     │
│ Temperature  48 °C  │ Usage              45 %       │
└──────────────────────┴───────────────────────────────┘

SYSTEM ACTIVITY

CPU       ████████░░░░░░░░  12 %
MEMORY    █████████░░░░░░░  44 %
GPU       ██░░░░░░░░░░░░░░   8 %

STATUS: OPERATIONAL

[Tab] Navigate   [Enter] Select   [R] Refresh   [?] Help
```

This is a conceptual layout. Actual values must come from live collectors.

### 11.2 Information density

The application must be informative without becoming cluttered.

Use progressive disclosure:

- Overview displays essential information.
- Module pages display detailed information.
- Detail panels display additional metadata.
- Contextual actions appear only when relevant.

Do not place every available hardware metric on the main dashboard.

### 11.3 Terminal compatibility

The UI must adapt to terminal dimensions.

Suggested behavior:

- Wide terminals: multi-column dashboard.
- Medium terminals: reduced columns.
- Narrow terminals: single-column layout.
- Small terminal height: hide secondary panels.

Do not allow tables or panels to overflow the terminal.

Support Unicode and provide an ASCII fallback where practical.

### 11.4 Navigation

| Key | Action |
|---|---|
| Up / Down | Navigate |
| Left / Right | Switch tabs or panels |
| Enter | Select |
| Tab | Change focus |
| Esc | Back / Close |
| `/` | Search |
| R | Refresh |
| ? | Help |
| Q | Quit |

Shortcuts must be context-aware and displayed in the interface.

All destructive actions must have confirmation dialogs.

---

# PART III. TECHNICAL ARCHITECTURE

# 12. Technology stack

| Component | Technology |
|---|---|
| Language | Go |
| CLI framework | Cobra |
| TUI framework | Bubble Tea |
| Styling | Lip Gloss |
| UI components | Bubbles |
| System information | gopsutil/v4 |
| Configuration | TOML |
| Logging | Go slog |
| Platform-specific APIs | Go standard library / x/sys |
| Testing | Go testing |
| Release packaging | GoReleaser + platform packaging tools |

Use stable compatible dependency versions.

Avoid introducing large dependencies without a concrete reason.

Prefer pure Go dependencies where practical.

# 13. Architecture

Use a modular monolith.

The application should have one executable, one shared core and independent modules.

```text
NACHT
│
├── ENTRY POINT
│
├── APPLICATION CORE
│   ├── Configuration
│   ├── Module Registry
│   ├── Command Registry
│   ├── Operation Manager
│   └── Event / Logging
│
├── INTERFACES
│   ├── CLI
│   └── TUI
│
├── MODULES
│   ├── SYSTEM
│   ├── PROCESSES
│   ├── STORAGE
│   ├── DIAGNOSTICS
│   ├── CONTROL
│   ├── NETWORK
│   └── DEVELOPMENT
│
└── PLATFORM ADAPTERS
    ├── WINDOWS
    └── LINUX
```

### Architectural requirements

- UI must not directly call operating-system APIs.
- Modules must communicate through defined interfaces.
- Platform-specific logic must remain isolated.
- Collectors must return structured data.
- Errors must be explicit and typed where appropriate.
- Collectors must support cancellation and timeouts.
- No global mutable state for application data.
- Avoid unnecessary abstractions and premature microservices.

### Hardware provider abstraction

Create interfaces for:

- CPU telemetry.
- Memory telemetry.
- GPU telemetry.
- Temperature sensors.
- Fan sensors.
- Storage telemetry.

Each provider should expose its availability and supported metrics.

The application must support multiple providers and merge their results without duplicating sensors.

### Data model

Every telemetry metric should have:

- Metric name.
- Value.
- Unit.
- Source.
- Collection timestamp.
- Availability status.
- Optional error.

Distinguish between zero and unavailable values.

---

# 14. Proposed project structure

```text
NACHT/
│
├── cmd/
│   └── nacht/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   ├── registry.go
│   │   └── lifecycle.go
│   │
│   ├── cli/
│   │   ├── root.go
│   │   ├── status.go
│   │   ├── processes.go
│   │   ├── storage.go
│   │   ├── doctor.go
│   │   ├── services.go
│   │   └── power.go
│   │
│   ├── tui/
│   │   ├── app.go
│   │   ├── model.go
│   │   ├── update.go
│   │   ├── view.go
│   │   ├── navigation.go
│   │   ├── components/
│   │   └── styles/
│   │
│   ├── core/
│   │   ├── models/
│   │   ├── interfaces/
│   │   ├── errors/
│   │   └── operations/
│   │
│   ├── collector/
│   │   ├── cpu/
│   │   ├── memory/
│   │   ├── gpu/
│   │   ├── sensors/
│   │   └── storage/
│   │
│   ├── platform/
│   │   ├── windows/
│   │   └── linux/
│   │
│   ├── modules/
│   │   ├── system/
│   │   ├── processes/
│   │   ├── storage/
│   │   ├── diagnostics/
│   │   └── control/
│   │
│   ├── config/
│   └── audit/
│
├── configs/
│   └── default.toml
│
├── docs/
│   ├── TECHNICAL_SPEC.md
│   ├── ARCHITECTURE.md
│   ├── BUILD.md
│   └── DEVELOPMENT.md
│
├── scripts/
│   ├── build.ps1
│   └── build.sh
│
├── tests/
│   ├── integration/
│   └── fixtures/
│
├── .github/
│   └── workflows/
│
├── go.mod
├── go.sum
├── .goreleaser.yaml
├── README.md
└── CHANGELOG.md
```

This structure is a target, not a requirement to create empty packages. Only create directories when they contain actual functionality.

---

# 15. CLI specification

The application must support two primary modes.

### Interactive mode

```bash
nacht
```

Launches the TUI.

### Command mode

```bash
nacht status
nacht processes
nacht storage
nacht doctor
nacht services
nacht version
```

Additional command examples:

```bash
nacht status --json

nacht processes --sort cpu

nacht processes --sort memory

nacht storage --json

nacht doctor --json

nacht service start SERVICE_NAME --yes

nacht service stop SERVICE_NAME --yes

nacht service restart SERVICE_NAME --yes

nacht process terminate PID --yes
```

Commands that modify the system must require explicit confirmation in non-interactive mode.

The JSON output format must be consistent, documented and suitable for external scripts.

Do not mix diagnostic data with progress messages on stdout when JSON output is requested. Send operational messages to stderr.

---

# 16. Configuration

Use TOML.

Configuration location:

- Windows: operating-system user configuration directory.
- Linux: XDG user configuration directory.

Example:

```toml
[general]
theme = "nacht"
refresh_interval = 1
language = "en"
use_unicode = true

[monitoring]
cpu = true
memory = true
gpu = true
storage = true
temperatures = true
fans = true

[monitoring.gpu]
nvidia_smi = true

[interface]
show_graphs = true
compact_mode = false
show_secondary_metrics = true

[diagnostics]
low_disk_warning_percent = 15
```

Use English as the initial interface language, but keep user-facing strings centralized for future localization.

Invalid configuration must produce a readable error and sensible fallback behavior.

Never store passwords, API keys or unrelated secrets.

---

# 17. Logging and audit

Use structured logging.

Logs must contain:

- Timestamp.
- Severity.
- Component.
- Operation.
- Error details.

Audit logs must record system-changing operations:

- Operation type.
- Target.
- Timestamp.
- Result.
- Permission status.

Avoid storing unnecessary process command lines or personal file contents.

Logs and audit history must remain local.

---

# PART IV. MVP IMPLEMENTATION PLAN

# 18. Version 0.1.0 scope

The initial release must deliver:

### SYSTEM
- CPU monitoring.
- RAM monitoring.
- GPU monitoring where supported.
- Hardware sensors where supported.
- Storage overview.
- OS information.
- Real-time updates.

### PROCESSES
- Process listing.
- Sorting.
- Search.
- Detailed inspection.
- Confirmed process termination.

### STORAGE
- Volume detection.
- Capacity information.
- Utilization.
- Multiple volume support.

### DIAGNOSTICS
- Basic system checks.
- Collector availability.
- Disk-space warnings.
- Permission and capability reporting.
- Human-readable results.

### CONTROL
- Service listing.
- Service inspection.
- Start / Stop / Restart.
- Process termination.
- Administrative permission handling.
- Confirmation system.
- Audit logging.

### CLI
- Root command.
- Status.
- Processes.
- Storage.
- Doctor.
- Services.
- JSON output.
- Version information.

### TUI
- Main dashboard.
- Module navigation.
- Hardware panels.
- Process table.
- Storage table.
- Diagnostics view.
- Service management view.
- Search.
- Confirmation dialogs.
- Responsive layout.

---

# 19. Development milestones

## Milestone 1 — Foundation

- Initialize Go module.
- Implement application entry point.
- Add Cobra.
- Add configuration loading.
- Add structured logging.
- Add basic platform detection.
- Verify Windows and Linux compilation.

## Milestone 2 — TUI framework

- Integrate Bubble Tea.
- Implement main application model.
- Implement navigation.
- Create theme system.
- Create reusable UI components.
- Add responsive layouts.

## Milestone 3 — System collectors

- Implement CPU collector.
- Implement memory collector.
- Implement storage collector.
- Implement NVIDIA GPU provider.
- Implement available sensor providers.
- Implement asynchronous refresh.

## Milestone 4 — Process and storage modules

- Implement process enumeration.
- Add sorting and filtering.
- Add process inspection.
- Implement volume enumeration.
- Add storage utilization.

## Milestone 5 — Control and diagnostics

- Implement diagnostics engine.
- Implement process termination.
- Implement Windows service adapter.
- Implement Linux systemd adapter.
- Implement operation confirmation.
- Implement audit logging.

## Milestone 6 — Integration

- Connect collectors to TUI.
- Implement CLI commands.
- Implement JSON output.
- Add error handling.
- Add fallback behavior.

## Milestone 7 — Testing and release

- Unit tests.
- Integration tests.
- Windows build.
- Linux build.
- Portable distributions.
- Installers.
- Documentation.

---

# 20. Testing requirements

Mandatory:

- `go test ./...`
- `go vet ./...`
- Windows x64 compilation.
- Linux x64 compilation.
- Configuration tests.
- Collector tests.
- TUI model tests.
- CLI tests.
- JSON serialization tests.
- Platform adapter tests.

Use mock providers for hardware that is not available in the test environment.

Never run real shutdown, service modification or process termination operations as part of automated tests.

### UI testing

Verify at least:

- 80 × 24 terminal.
- 120 × 40 terminal.
- Narrow terminal.
- Missing hardware metrics.
- Failed collectors.
- Empty process list.
- Large process list.
- Permission errors.

### Reliability

- No crashes when a collector fails.
- No frozen interface during refresh.
- No uncontrolled goroutine creation.
- No race conditions in shared telemetry state.
- Graceful shutdown.
- Proper context cancellation.

---

# 21. Distribution and packaging

Provide both portable binaries and installers.

### Windows

Portable:
- `nacht-windows-amd64.exe`

Installer:
- MSI package.

### Linux

Portable:
- `nacht-linux-amd64`

Installer:
- RPM for Fedora-compatible distributions.
- DEB package where practical.

Use GoReleaser for release orchestration and suitable packaging tools for platform installers.

Requirements:

- Version embedded into binary.
- Consistent executable naming.
- Correct installation paths.
- Documentation for uninstalling.
- No mandatory external runtime.
- No automatic background service installation.

The portable executable must work without installation.

---

# 22. Non-goals for 0.1.0

Do not implement:

- AI assistant.
- Cloud services.
- Account system.
- Telemetry uploads.
- Background daemon.
- Remote computer management.
- Automatic system repair.
- Automatic cleanup.
- Fan speed modification.
- Overclocking or undervolting.
- Registry editing.
- Firewall configuration.
- Full file manager.
- Plugin marketplace.

These features may be considered after the initial release.

---

# PART V. CODEX IMPLEMENTATION TASK

# 23. Main implementation instruction

You are acting as the principal Go engineer responsible for implementing NACHT 0.1.0.

Your task is to implement the application described in this specification inside the current project repository.

Do not treat this as a request to generate a few example files or a visual prototype.

The result must be a functioning, buildable and testable application.

### Step 1 — Repository inspection

Before changing anything:

1. Inspect the repository structure.
2. Identify existing files and project configuration.
3. Check whether a Go project already exists.
4. Check the installed Go version.
5. Identify existing code that should be preserved.
6. Check available build tools.
7. Identify platform-specific limitations.

Do not delete or overwrite existing work without a clear reason.

If the repository is empty, initialize the project using the architecture above.

### Step 2 — Implementation planning

Create a concise implementation plan.

Identify:

- Core components.
- Required interfaces.
- Platform-specific code.
- Dependency choices.
- Testing strategy.
- Build and packaging strategy.

Then proceed with implementation.

Do not stop after producing the plan.

### Step 3 — Architecture implementation

Implement:

- Application entry point.
- CLI router.
- TUI application.
- Core domain models.
- Collector interfaces.
- Platform adapters.
- Module registration.
- Configuration.
- Logging.

Keep dependencies flowing toward the core. UI components must not directly implement operating-system operations.

### Step 4 — Hardware collectors

Implement actual hardware information collection.

Prioritize:

1. CPU.
2. RAM.
3. Storage.
4. NVIDIA GPU.
5. Temperature sensors.
6. Fan sensors.
7. Additional hardware metrics.

Use available system APIs and optional providers.

Do not return fabricated metrics.

If a metric is unsupported, represent it as unavailable.

Do not let one missing sensor prevent the rest of the system dashboard from working.

### Step 5 — TUI implementation

Build the actual interactive interface.

Do not create a static terminal screenshot or a hardcoded dashboard.

Implement real data binding between collectors and the interface.

The UI must:

- Refresh asynchronously.
- Respond to keyboard navigation.
- Handle resizing.
- Show loading and error states.
- Provide useful empty states.
- Avoid unnecessary redraw flicker.
- Maintain consistent visual styling.

Follow the NACHT industrial terminal aesthetic.

Prioritize information hierarchy and usability over decorative effects.

### Step 6 — Process and storage modules

Implement real process and storage enumeration.

Add sorting, searching and inspection.

Implement process termination only through the shared operation manager and confirmation layer.

Do not let the UI directly kill processes.

### Step 7 — Diagnostics and system control

Implement:

- Diagnostics checks.
- Service inspection.
- Service start/stop/restart.
- Windows SCM adapter.
- Linux systemd adapter.
- Permission validation.
- Operation confirmation.
- Audit logging.

Do not silently elevate privileges.

Do not disable or delete system services.

Do not execute arbitrary shell commands.

Use native APIs or direct process execution with fixed executable paths and separate arguments. Never use shell interpolation for user-controlled values.

All system-changing actions must have explicit, testable execution paths.

### Step 8 — CLI implementation

Implement all required commands.

Ensure that:

- Commands have useful help descriptions.
- Invalid arguments produce readable errors.
- Exit codes are meaningful.
- JSON output is valid and stable.
- JSON mode does not contain terminal decoration.
- Destructive operations require explicit confirmation.

### Step 9 — Testing

Add real tests, not placeholder tests.

Use mock platform providers to test failure conditions.

Test the application without requiring actual GPU sensors or administrator permissions.

Do not execute destructive system operations during tests.

Run:

```bash
go test ./...
go vet ./...
go build ./...
```

Additionally, compile for:

```text
windows/amd64
linux/amd64
```

Resolve all build errors and regressions.

### Step 10 — Documentation and release

Create or update:

- README.md
- docs/TECHNICAL_SPEC.md
- docs/ARCHITECTURE.md
- docs/BUILD.md
- docs/DEVELOPMENT.md
- CHANGELOG.md

Add reproducible build scripts for Windows and Linux.

Configure portable releases and installer packaging.

Do not claim that a platform or feature is supported until it has actually been implemented and verified.

---

# 24. Code quality requirements

1. Follow idiomatic Go.
2. Use meaningful package and type names.
3. Avoid unnecessary abstractions.
4. Avoid giant source files.
5. Keep functions focused.
6. Use context cancellation.
7. Handle errors explicitly.
8. Avoid global mutable application state.
9. Keep platform-specific functionality isolated.
10. Add tests for important business logic.
11. Avoid placeholder implementations.
12. Avoid duplicated system collection logic.
13. Do not introduce unnecessary external dependencies.
14. Never swallow errors silently.
15. Do not hardcode hardware readings or pretend an unsupported feature works.

The application must remain understandable and maintainable.

---

# 25. Definition of Done

NACHT 0.1.0 is considered complete only when:

- The application launches in interactive mode.
- The dashboard displays actual system information.
- CPU and RAM monitoring work.
- Storage information is correct.
- NVIDIA GPU information is collected when available.
- Missing sensors are handled gracefully.
- Processes can be searched and sorted.
- Process termination requires confirmation.
- Service information is available.
- Supported service operations work with appropriate permissions.
- Diagnostics produce meaningful results.
- CLI commands work independently of the TUI.
- JSON output is valid.
- Windows and Linux builds succeed.
- Tests pass.
- Documentation is accurate.
- Portable binaries can be built.
- Installer packages can be produced.

If a requirement cannot be completed, document the exact limitation rather than implementing a fake substitute.

---

# FINAL DEVELOPMENT PRIORITY

The most important requirement is not the number of features.

It is the quality of the foundation.

NACHT must feel like one coherent application, not a collection of unrelated scripts wrapped in a terminal interface.

Build the core correctly, establish stable interfaces, make the interface genuinely useful, and then expand the modules.

**NACHT 0.1.0 — Build a reliable foundation.**
