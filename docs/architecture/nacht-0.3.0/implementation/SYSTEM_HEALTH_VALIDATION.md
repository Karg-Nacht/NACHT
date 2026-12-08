# System health validation

| ID | Source | Verified | Remaining |
|---|---|---|---|
| R014 | WUA local `QueryHistory` in 32-entry pages, with a 128-entry limit and 30-day lookback. PV05 reads bounded System/Setup servicing events separately. | Host returned `ERROR_SERVICE_DISABLED` through WUA. An independent local COM probe confirmed the service error. The application persisted the reason and servicing channel coverage. A chronology fixture matches failure and retry results by GUID, revision and operation. | Successful live history, multiple revisions, failure → retry → success through the native COM collector and a host with populated servicing logs. Per-operation reboot requirement is unavailable from the history interface. |
| R015 | Fixed Event Log filters over seven days of retained System/Application history. | Standard-token query and history round-trip. Fixtures verify repeated same-entity observations, record deduplication and separation of different device identities. | Live WHEA, WER, display recovery and rollover fixtures on a separate system with known injected event histories. |

WUA chronology uses update ID, revision and operation. Servicing event rows provide their own timestamps and native event references. WER application metadata and WHEA PCI tuples use allowlisted fields. Episodes group the same channel, provider, event schema and entity across up to 24 hours. Events within one minute of the preceding record stay in one episode. Clusters retain a small selection of original event references. An Event 41 restart remains unattributed and may reference a nearby observed transition request as context. The query’s completion applies to retained records matching the bounded filter.

- [Windows Update local history contract](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-uamg/4f64f49e-e6dc-4dbb-bbfb-7fb92654ba46)
- [Windows Hardware Error Architecture events](https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/whea-hardware-error-events)
