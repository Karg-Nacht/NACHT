# Wave 05 hardware architecture

## Wave 05A plan

1. Reuse Windows PV12/PV13/PV14/PV07/PV10/PV17 and the existing CPU, memory and optional NVIDIA paths. Keep Linux 0.1.1 and legacy output contracts.
2. Expose native inventory improvements through the existing Windows evidence datasets. Keep native collection and the TUI as Registry consumers with per-provider scopes and timeouts.
3. Discover supported vendor drivers automatically when a matching adapter is present. Use installed, documented read queries and preserve unavailable fields. Never join adapters by their descriptions, and keep vendor-specific observations independently addressable when the Windows relationship cannot be established.
4. Extend NVMe and SATA checks in the existing Scan Engine. Evaluate health rules against same-device evidence, retain original units and keep uncertainty visible.
5. Present normalized measurements with provenance and freshness. Reuse Wave 04 baseline eligibility and opt-in history where comparable device/regime context exists.
6. Extend the existing Hardware tab and square graph renderer, replay CLI and history contracts, compare the released Wave 04.1 executable, and state live coverage separately from fixture results.

See the [source audit](HARDWARE_PROVIDER_MATRIX.md).


## Integration delivered

Hardware uses the existing diagnostic source descriptors and Registry. Startup issues a background graphics collection over PV14, PV07 and optional PV15-nvml. A focused Hardware tab refreshes graphics and requests PV13, PV17, PV10 and bounded PV05-failures inventory. A scan can join the same in-flight attempts. Existing config preferences, admission, cancellation, state and partial checkpoints apply. Quick keeps its existing scope. The native graphics path stays available when vendor queries fail. Windows read-only permissions are determined by the current token and each device, channel or API.

The collection and analysis paths use these existing ownership boundaries.

```mermaid
flowchart TD
    T["Hardware tab"] --> R["Autonomous Core Registry"]
    S["Scan Engine"] --> R
    R --> P["Windows, NVIDIA and optional sensor providers"]
    P --> D["Scoped diagnostic evidence"]
    D --> H["Health checks and Hardware details"]
    D --> I["Intelligence and opt-in baselines"]
```

Evidence-v1 keeps its version and existing check IDs. It adds optional collection duration and allowlisted hardware fields. Private vendor UUID and serial-bearing identity input are omitted from diagnostic serialization. LUID is capture/boot scoped. The optional driver routing and high-rate UI updates do not add another service, registry, scheduler or persistent learner.

[Intelligence and sensor integration](SENSOR_MODEL_SPECIFICATION.md) · [Measured and open validation](HARDWARE_VALIDATION.md)
