# Wave 05 CPU telemetry

| Domain | Source and interpretation | Status |
|---|---|---|
| Identity and topology | Existing CPU provider and Windows PV12 topology evidence. The system retains per-logical CPU times and reports physical/logical counts. | IMPLEMENTED · VERIFIED on one six-core host |
| Reported clock | Read-only PowrProf ProcessorInformation. The frequency buffer uses the active count across processor groups and stays bounded. CurrentMHz represents the reported setting under current throttling policy. | IMPLEMENTED · VERIFIED on one group. Multi-group live behavior UNVERIFIED. |
| CPU temperature | Existing sensor input with a recognized CPU identity and valid units. The dashboard explains missing attribution. | PARTIAL · live attributed sensor UNVERIFIED |
| Effective MHz, package watts, throttle state | Requires a compatible measured domain and supported local provider. A low reported clock alone carries no thermal or failure diagnosis. | BLOCKED for generic Windows collection |

Intelligence evaluates CPU utilization with the existing Wave 04 baseline. It can evaluate reported clock and attributed temperature when at least two fresh equal-source readings span the observation window and CPU activity can be binned. Power and saver state must agree on both ends of the window. An outlier describes workload-relative deviation. WHEA observations retain their existing attribution gates.

[Processor information fields](https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str) · [Processor group semantics](https://learn.microsoft.com/en-us/windows/win32/procthread/processor-groups) · [Baseline algorithm](BASELINE_ENGINE_SPECIFICATION.md)
