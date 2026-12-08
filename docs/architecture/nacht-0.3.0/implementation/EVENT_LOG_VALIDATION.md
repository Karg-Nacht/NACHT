# R002 Event Log validation

## Channel set v1

| Channel | Query |
| --- | --- |
| System | Retained records in the chosen UTC window, newest first |
| Application | Retained records in the chosen UTC window, newest first |
| Security | Optional, restricted to Microsoft-Windows-Security-Auditing 4688 |

| Window | Lookback | Record limit per channel |
| --- | ---: | ---: |
| Quick | 15 minutes | 48 |
| Standard | 24 hours | 128 |
| Extended | 7 days | 192 |

`EvtOpenChannelEnum` and `EvtNextChannelPath` discover registered channels with a 2,048-entry cap. Coverage lists the fixed channels individually and counts discovered channels outside the supported set. `EvtOpenChannelConfig` and `EvtGetChannelConfigProperty` record enablement independently of query access. A successful empty query is distinct from a denied, disabled, missing, timed-out, truncated or malformed read. Query completion describes exhaustion of retained matching records. Retention before the oldest usable record and continuity across clearing or overwrite are unknown. [Microsoft Event Log channel enumeration](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtopenchannelenum)

Each local query uses `EvtQuery` with a fixed UTC start and end, `EvtNext` waits of at most 75 ms per call, a 1.1 s channel context and an extra row to establish truncation. The Registry owns the 5 s provider budget. The maximum rendered record is 128 KiB. Checkpoints preserve the latest eight-row batch and the outcome of each channel. Event and query handles belong to the locked Windows thread until closed. A cancellation callback uses `EvtCancel` on an existing result handle and is drained before close. A native operation that has not returned retains its admitted slot. [Query](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery) · [Enumeration](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtnext) · [Rendering](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender) · [Cancellation](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtcancel)

The default check uses the native seven-day System/Application critical and error query, up to 30 per channel. If the required native exports are unavailable, the Windows utility receives the same fixed query and cap. The default result retains the historical event header shape. The broader opt-in scope has no wrapper fallback.

## Normalization and interpretation

The canonical record contains UTC creation and collection time, channel, record number, provider name and optional GUID, event ID/version, level, opcode, task, keywords, emitter PID/TID and activity IDs when present. Its identity combines a digest of the origin computer name, channel, event record number, provider, event ID, creation time and activity IDs. Overlapping queries yield the same identity. A reused record ID with a different creation time stays distinct. Identical metadata across a log replacement cannot be distinguished. The collector reads live channels only. Historical file import and log generation bookmarks are outside this wave.

| Provider / channel / event | Expected fields and fixture | Interpretation and limits |
| --- | --- | --- |
| Microsoft-Windows-Kernel-Power / System / 41 | Provider GUID and numeric `BugcheckCode` when valid. Synthetic 41 case in `TestWave02EventNormalization`. | Reports an unclean prior shutdown. The record alone establishes neither the cause nor the time of the power loss. [Microsoft Event 41](https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart) |
| Microsoft-Windows-Security-Auditing / Security / 4688 | Provider GUID, versions 0–2 and one hexadecimal `NewProcessId`. Synthetic 4688 fixture including conflicting and unknown schema cases. | Reports audited process creation. Emitter PID and creator `ProcessId` have different meanings. Auditing and access may be incomplete. [Microsoft Event 4688](https://learn.microsoft.com/windows/security/threat-protection/auditing/event-4688) |

Other schemas retain structured system metadata and the count of uninterpreted EventData fields. Raw XML, messages, usernames, command lines, executable paths, arbitrary EventData values and the raw hostname are dropped before the record leaves the collector. No event category assigns a malware verdict or an event level to a security risk.

## Verification

- **VERIFIED** on Windows 11 x64 build 26200, standard token. System and Application were readable. A successful empty Application window was observed. Security returned Win32 5, classified as `permission_restricted`.
- **TESTED** fixed cutoff query equivalence, malformed XML, provider and version gating, duplicates, record ID reuse, disabled/missing channels, truncated batches, cancellation after publication and handle count across repeated collections.
- **UNVERIFIED** elevated Security, live 4688 correlation, other Windows builds, an actual host log clear or rewrite, and a genuinely stuck Event Log RPC. Simulated restrictions and cancellation use the same normalization or caller paths where applicable.


## Windows smoke snapshot

The final CLI discovered 1,167 registered channels. Channel set v1 supported three and queried only those three. Counts below describe the specific local scan windows.

| Window | System | Application | Security |
| --- | --- | --- | --- |
| Quick | 7, complete | 2, complete | Restricted, Win32 5 |
| Standard | 128, truncated | 100, complete | Restricted, Win32 5 |
| Extended | 192, truncated | 192, truncated | Restricted, Win32 5 |