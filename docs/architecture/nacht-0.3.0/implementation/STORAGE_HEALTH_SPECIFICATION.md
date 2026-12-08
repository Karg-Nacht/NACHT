# Wave 05 storage and device health

PV17 keeps the existing overlapped Windows disk and volume queries, bounded handle scopes and partial checkpoints. The NVMe health page carries warning bits, composite Kelvin, spare and threshold, wear estimate, data units read/written in 512,000-byte units, host commands, controller busy minutes, power cycles/hours, unsafe shutdowns, media errors and error information entries. Cumulative 128-bit values retain exact decimal representations. Identify supplies warning and critical composite thresholds when reported. Health and Identify can fail independently.

ATA and SATA devices may provide the Windows storage-class SMART prediction flag. The 512 vendor-specific bytes have device-dependent semantics and are discarded. Successful zero reports no active prediction in the captured scope. Unsupported transports and denied handles retain typed reasons.

Device rows retain disk numbers for volume extent correlation in the current capture. Intelligence uses a locally keyed pseudonym based on the driver-reported descriptor identity for longitudinal counters. Serial strings stay out of JSON and presentation. Disks without an adequate descriptor identity skip cross-capture comparison. A declining counter can indicate reset or replacement and does not produce a growth warning. A media error increase requires exact same-drive observations in two opt-in reports within seven days.

| Evaluation | Evidence and window | Outcome |
|---|---|---|
| NVMe read-only | Active standardized bit in the current health page | CRITICAL |
| NVMe flags | Active standardized bits from the current health page | WARNING |
| Spare threshold | Same-page valid available spare below available threshold | WARNING |
| Temperature | Current valid composite Kelvin at or above same-controller Identify threshold | WARNING or CRITICAL |
| SATA prediction | Successful storage-class query reporting an active prediction | WARNING |
| Media error growth | Two exact comparable unsigned 128-bit values for one drive | WARNING |
| Missing health | Unsupported, denied, stale, malformed or missing prerequisites | INSUFFICIENT_DATA where health cannot be evaluated |

The first five checks use current scan evidence and include source, device reference, timestamp and triggering fields. The dashboard shows their captured scope and reports missing fields separately. Presence and ConfigMgr problem codes remain device status observations. WHEA and display recovery events are retained under the existing verified device and time-window rules.

[NVMe SMART/Health layout](https://learn.microsoft.com/en-us/windows/win32/api/nvme/ns-nvme-nvme_health_info_log) · [NVMe Identify temperatures](https://learn.microsoft.com/en-us/windows/win32/api/nvme/ns-nvme-nvme_identify_controller_data) · [Windows SMART prediction](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddstor/ni-ntddstor-ioctl_storage_predict_failure)
