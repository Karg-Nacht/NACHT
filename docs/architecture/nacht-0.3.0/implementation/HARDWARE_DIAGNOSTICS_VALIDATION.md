# Hardware diagnostics validation

| ID | Standard-token run | Deterministic fixtures | Open cases |
|---|---|---|---|
| R009 | Windows topology, commit and RSMB each returned observations. | Two processor groups and 70 logical processors, invalid NUMA length, system page size, commit headroom, malformed SMBIOS and serial exclusion. | Multi-group physical host, missing pagefile and intentionally high commit pressure. |
| R010 | DXGI enumerated two LUIDs. WDDM sampled process-engine instances and retained the sample interval. | Separate LUIDs, malformed instance names and sampling availability. | Adapter removal and alternate language builds. Validate engine scopes under a controlled GPU workload. |
| R011 | SetupAPI enumerated device nodes and their associated installed packages. Some properties were unavailable. | Native error and partial-row fixtures. | Physical hot-unplug, alternate driver catalog state and package signature verification. Existing signed-driver inventory remains available separately. |
| R019 | Power manager reported AC online and no system battery. Battery device enumeration returned no applicable interface. | AC charging, no battery, unknown flags/percentage and native missing fields. | Per-battery IOCTLs on a laptop with multiple batteries, battery operation and sleep/resume. |

Commit values use system pages multiplied by page size. Current physical usage and pagefile capacity remain in their existing domains. RSMB collects DIMM size, type, locator, configured speed and limited firmware information. Unknown speed uses a missing reason. DIMM serial fields are excluded.

The WDDM adapter association uses the complete LUID from the English PDH instance key. Each utilization reading represents a process-engine instance during the reported interval. Dedicated video, dedicated system and shared system bytes are separate DXGI fields. PnP keeps presence, Configuration Manager status, service and installed package facts separate. Loaded-driver and catalog state remain unknown where the source provides no matching observation.

- [Processor topology](https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex)
- [DXGI adapter description](https://learn.microsoft.com/en-us/windows/win32/api/dxgi/ns-dxgi-dxgi_adapter_desc1)
- [PDH formatted counter arrays](https://learn.microsoft.com/en-us/windows/win32/api/pdh/nf-pdh-pdhgetformattedcounterarrayw)
- [Windows battery interfaces](https://learn.microsoft.com/en-us/windows/win32/power/battery-information)
