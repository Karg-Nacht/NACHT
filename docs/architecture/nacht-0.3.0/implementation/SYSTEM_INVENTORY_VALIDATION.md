# System inventory validation

| ID | Source and scope | Validation | Open cases |
|---|---|---|---|
| R007 | SCM enumerates visible Win32 services. Configuration uses `SERVICE_QUERY_CONFIG` separately from enumeration and retains failures on individual service rows. | Standard-token SCM collected configuration including startup types and shared-host metadata. The provider fixtures test missing and denied rows. | Induce WMI failure and SCM success in the same controlled run. Verify service ACL denial and unusual trigger configurations on a second Windows build. |
| R008 | Local Task Scheduler COM traversal returns folder coverage, tasks and actions. PV05 reads seven days of retained Operational and Security events with independent ACL and channel status. | Standard-token traversal retained task actions when it reached its folder budget. The registration fixture verifies event 4698 and task identity without attributing execution. | Verify a denied child with accessible siblings and populated Operational history without changing audit policy on the host. |

SCM retains the configured binary name or shared host and a separate service module when `ServiceDll` is readable. Account observations use account categories. Configuration is scoped to the same case-insensitive service name. The existing WMI driver check continues to cover kernel driver registrations. A restricted SCM object retains available status metadata and the native code.

Task traversal limits include 32 levels, 96 visited folders, 512 registered tasks and 1,024 actions. Folder traversal and task enumeration have separate coverage. Once an inaccessible branch is found, the count tracks that branch and its unavailable descendants as a subtree. It cannot count the hidden tasks inside it. The audit event preserves registration and modification separately from start, completion and execution failure. Task paths used for correlation are represented by process-local pseudonyms in the sidecar.

- [SCM configuration API](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw)
- [Task registration event 4698](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4698)
