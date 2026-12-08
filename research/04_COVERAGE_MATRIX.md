# Карта возможностей и UNAVAILABLE

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-04-COVERAGE-MATRIX | research | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Карта возможностей и UNAVAILABLE |

## Overview

Основой служат статические точки входа 0.2.0. Существование API подтверждено первоисточником и отличается от проверки доступности конкретного провайдера. Каждая строка — исследованная технология или группа тесно связанных поверхностей.

## Technical Details

| Технология | Уже собирается | Частично либо ещё не собирается | Причины пробела и граница | Источники и критерий проверки | Первичный контракт |
|---|---|---|---|---|---|
| OS architecture and build | Host, identity, release baseline | Native API/edition confirmation varies by scope | Release differences, virtualised OS | PV01 PV12. Version/standard and W11 build fixture | [W01] [H01] |
| Registry and WOW64 | Uninstall/Run in visible views | Scope and redaction may hide foreign profiles | Denied vs profile not loaded | PV01 PV21. 32/64 view and per-user fixture | [W03] [S06] |
| SCM | Status and security scan service config via WMI | Status-only fallback under WMI failure | Per-service ACL can hide data | PV02. WMI down + configured SCM service | [W04] [W05] [W32] |
| Task Scheduler | Native COM inventory and XML parsing | Incomplete folders/actions and limited history | Task/folder ACL; no data if no audit | PV03 PV05. Denied descendant reported, available tasks preserved | [W06] [D30] |
| WMI and CIM | WMI system app and subscription binding reads | No complete provenance/cancellation model | ACL, provider hung or class unsupported | PV04. Induce provider timeout in test stub | [W07] |
| Event Log | Limited System/Application errors via utility | Native rendering, per-channel, retained history | Audit config, ACL, retention | PV05 PV26. Same bounded event filter and event IDs | [W08] [W09] [W31] |
| ETW | No dedicated import or trace consumer in scan registry | Offline ETL and provider coverage absent | ETL not recorded and event schema unavailable | PV06. Fixture lost records and stale window | [W10] |
| Performance Counters | Resource snapshots and observations | No broad Windows PDH collector path | Counter config, version, groups and sampling | PV07 PV09. PDH en-US/ru-RU and warmup | [W11] [W26] |
| Process management | Toolhelp/gopsutil plus separate endpoint listing | Attribution by PID lacks stable creation time join | Protected processes and short lifetimes | PV08 PV20. Reuse PID, known start-only and PPL | [W12] [W22] [W23] |
| Memory | Physical RAM and pagefile | Commit/cache/DIMM not in unified telemetry | Architecture/NUMA and firmware visibility | PV09 PV13. Same sample windows under commit pressure | [W14] [W30] [H23] |
| CPU | CPU identity/usage/frequency/core count; sensor coverage partial | Topology and clocks by group, Windows watts/throttling | Vendor measurements inaccessible | PV07 PV12 PV16. 64+ LP, boost, sensor type and sleep | [H01] [H03] [H04] [H13] [H14] [H15] |
| GPU | Display inventory + NVIDIA telemetry where available | Cross-vendor WDDM counters and telemetry mapping | Driver/remote context, iGPU and unsupported sensor | PV14 PV15. Hybrid adapters and process memory semantics | [H08] [H09] [H10] [H11] [H12] [H28] |
| PnP, PCIe and USB | PnP classes/drivers via WMI | Native graph, service association and telemetry of bus | Unknown driver fields and inactive device | PV10 PV17. Hot disconnect and duplicate display name | [W15] [W16] [S08] |
| UEFI, board and battery | System power and sensors limited to current provider graph | Structured SMBIOS and battery status proposals | VM SMBIOS contextual, absent battery valid | PV13 PV19. AC power/unknown battery/VM | [H05] [H06] [H20] [H24] |
| Physical storage | Volumes and backing when visible, WMI counters | SMART/NVMe/SATA health absent across sources | Device ACL, USB bridge, RAID and VM | PV17 PV18. NVMe direct/SATA/USB bridges/VM | [H16] [H17] [H18] [H19] [H22] |
| NTFS/ReFS/Storage Spaces | Filesystem type, capacity and WMI dirty indicator | Native scope and pooling topology | Unsupported FS, bytes by quota, locked volume | PV17 PV25 PV27. Mount-only, dirty/clean, spaces multi-extents | [W18] [W19] [W20] [G17] |
| Network | Native IP Helper: local interfaces, TCP/UDP owner PID | Process join and time-aware route/DNS observations | Snapshot/family/compartment and access limitations | PV08 PV20. Dual-stack, UDP, VPN and short-lived endpoints | [W22] [W23] [W24] [W25] [W27] |
| Windows Update/servicing | Opt-in DISM/SFC as System32 tools | No WUA history; native DISM proof pending | Profile/time/elevation; retention/context | PV11 PV25. retry/success, denied, staged update | [G01] [G02] [G06] [G16] [G18] |
| Software inventory and trust | Registry inventory, process targets and bounded trust/hash | MSIX/MSI coverage and stable file identity | Unreadable files, portable apps and offline chain | PV21 PV22. Signed/catalog/unsigned, MSIX boundary and TOCTOU | [S04] [S07] [S12] [S14] [S19] |
| Security configuration | UAC scoped registry inventory | Effective AV/firewall/TPM/boot/FVE absent in scan registry | SKU, rights and product modes | PV23 PV24. Passive AV, mixed profiles, vTPM/BIOS | [W33] [W34] [H29] [D25] [D26] [D29] |
| Defensive detection and forensics | Local process/startup checks and history output | No unified normalized channels, timeline or scoped correlation | Audit/event retention, tracing and no required vendors | PV05 PV06 PV26 PV27. Synthetic normalized clean/positive and missing fields | [D01] [D12] [D13] [D14] [D22] [D27] |
| System health/reliability | Resource thresholds and some recent error/service results | WHEA/WER marked trends and per-component health | No evidence for RCA when only restart or scope deficient | PV05 PV07 PV09 PV11 PV17. Episode dedup; Event 41 unknown cause | [G04] [G05] [G07] [G11] [G12] |

## Data Sources

Отметка существования берётся из `internal/app/scans_windows.go`, `providers.go`, `inventory_windows.go`, `network_windows.go`, `tasks_windows.go`, `security_windows.go` и `internal/core/registry.go`. Системные проверки текущего хоста сведены в [валидации](testing/VALIDATION.md).

## APIs

Линии PV01–PV27 описаны в [матрице источников](05_PROVIDER_MATRIX.md). Отдельно проверять статус API, status в возвращаемой записи и полноту поля.

## Permissions

Рассматривать capability, поле и entity. ACL отдельны для Registry, SCM, процесса, канала, устройства и namespace. [W03] [W04] [W07] [W12] [W15] [W21] [W31]

## Alternative Methods

При получении эквивалентного значения после сбоя primary увеличивается наблюдаемое покрытие. При косвенном результате увеличивается доступный контекст, а исходное поле сохраняет пропуск. Status API и capability compatibility сохраняются.

## Limitations

Профиль может намеренно отключать источник. История не появляется задним числом при отсутствии аудита. Hard limits — no device, protected source, unsupported platform/FS, sensor not exposed и запись вне retention. [W12] [W18] [W31] [H16] [D12]

## Reliability

Классификация причин для отчёта. Неприменимость — подтверждённое отсутствие устройства или scope. `permission_restricted` — отказ чтения. `unavailable` — запрос не дал значения с причиной source unseen, transient error, malformed или timeout. `stale`, `disabled`, `partial` и `unsupported` — существующие отдельные состояния Core. Сопоставление причин — предложение, т.к. scan и core имеют разные модели.

## False Positives

Изменение только статуса, уменьшение списка обязательных полей, импорт stale sample или подстановка 0 искусственно улучшают coverage. Сравнение возможно по фиксированному scope и сохранённому знаменателю.

## NACHT Integration

Сравнивать 0.2.0 и кандидата одинаковым профилем, токеном и хостом. Знаменатель — применимые capability/field/entity и scope, неизвестная применимость отображается отдельно. При ограниченном Access Denied известна только нижняя граница инвентаря.

## Testing Strategy

Стабильный набор source outages и missing fields. Проверять, что один denied object не теряет остальные, а отсутствие события не покрывает неизвестное временное окно. Bench 0.2.0 → кандидат по валидным полям на хост.

## Предлагаемые проверки

Подтвердить причины UNAVAILABLE ложным отсутствием на известных доступных hosts и положительным coverage в целевых конфигурациях.

## Предлагаемые алгоритмы

Считать измеренное покрытие и причины отдельно, сохранять неизменяемый scope manifest сравнения.

## Связанные документы

[Реестр предложений](03_IMPLEMENTATION_BACKLOG.md) · [Спецификация Coverage Intelligence](algorithms/COVERAGE_INTELLIGENCE.md) · [Пробелы](architecture/RESEARCH_GAPS.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D14] · NIST SP 800-86 digital forensics guide
- [D22] · Change journals
- [D25] · Secure Boot and Trusted Boot
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D27] · NIST SP 800-92 log management
- [D29] · Win32_EncryptableVolume
- [D30] · Security audit event 4698
- [G01] · DISM Repair a Windows Image
- [G02] · SFC verification
- [G04] · Windows Hardware Error Architecture
- [G05] · Advanced troubleshooting for Event ID 41
- [G06] · WUA IUpdateSearcher QueryHistory
- [G07] · Windows Error Reporting
- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [G16] · DismCheckImageHealth
- [G17] · FSCTL_IS_VOLUME_DIRTY driver contract
- [G18] · Windows Update log files
- [H01] · GetLogicalProcessorInformationEx
- [H03] · GetSystemTimes
- [H04] · PROCESSOR_POWER_INFORMATION
- [H05] · GetSystemFirmwareTable
- [H06] · SMBIOS standards
- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [H09] · DXGI_ADAPTER_DESC3
- [H10] · NVML Device Queries
- [H11] · AMD ADLX performance monitoring
- [H12] · Intel Graphics Control Library
- [H13] · AMD uProf
- [H14] · Intel Performance Counter Monitor
- [H15] · Arm WindowsPerf documentation
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H18] · IOCTL_STORAGE_QUERY_PROPERTY
- [H19] · IOCTL_ATA_PASS_THROUGH
- [H20] · Battery information
- [H22] · Disk extents IOCTL
- [H23] · Win32_PhysicalMemory
- [H24] · System power status
- [H28] · GPUs in Task Manager
- [H29] · Tbsi_GetDeviceInfo
- [S04] · WinVerifyTrust
- [S06] · Windows Installer uninstall registry key
- [S07] · PackageManager FindPackagesForUser
- [S08] · Components of a driver package
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [S19] · MsiEnumProductsExW
- [W01] · Windows 11 release information
- [W03] · Registry keys, access rights and WOW64
- [W04] · Service security and access rights
- [W05] · EnumServicesStatusExW
- [W06] · Task Scheduler 2.0 interfaces
- [W07] · Access to WMI namespaces
- [W08] · EvtQuery
- [W09] · EvtRender
- [W10] · About Event Tracing
- [W11] · PdhAddEnglishCounterW
- [W12] · Process security and access rights
- [W14] · GetPerformanceInfo
- [W15] · Device interface enumeration
- [W16] · Windows drivers getting started
- [W18] · File system functionality comparison
- [W19] · ReFS overview
- [W20] · Storage Spaces overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W23] · GetExtendedTcpTable
- [W24] · GetAdaptersAddresses
- [W25] · GetIfTable2
- [W26] · Windows per-counter data collection
- [W27] · GetExtendedUdpTable
- [W30] · PERFORMANCE_INFORMATION
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D01]: https://attack.mitre.org/detectionstrategies/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D22]: https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals
[D25]: https://learn.microsoft.com/en-us/windows/security/operating-system-security/system-security/secure-the-windows-10-boot-process
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[D29]: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G02]: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G07]: https://learn.microsoft.com/en-us/windows/win32/wer/windows-error-reporting
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[G16]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism/dismcheckimagehealth-function?view=windows-11
[G17]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ifs/fsctl-is-volume-dirty
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[H01]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
[H03]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getsystemtimes
[H04]: https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str
[H05]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemfirmwaretable
[H06]: https://www.dmtf.org/standards/smbios
[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[H09]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_6/ns-dxgi1_6-dxgi_adapter_desc3
[H10]: https://docs.nvidia.com/deploy/nvml-api/latest/api/group__nvmlDeviceQueries.html
[H11]: https://gpuopen.com/manuals/adlx/adlx-sdk-references/adlx-interfaces/performance-monitoring/iadlxperformancemonitoringservices/
[H12]: https://github.com/intel/drivers.gpu.control-library
[H13]: https://www.amd.com/en/developer/uprof.html
[H14]: https://github.com/intel/pcm
[H15]: https://learn.arm.com/install-guides/wperf/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H18]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_storage_query_property
[H19]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddscsi/ni-ntddscsi-ioctl_ata_pass_through
[H20]: https://learn.microsoft.com/en-us/windows/win32/power/battery-information
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H23]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
[H24]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getsystempowerstatus
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[H29]: https://learn.microsoft.com/en-us/windows/win32/api/tbs/nf-tbs-tbsi_getdeviceinfo
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S06]: https://learn.microsoft.com/en-us/windows/win32/msi/uninstall-registry-key
[S07]: https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[S19]: https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msienumproductsexw
[W01]: https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information
[W03]: https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry-key-security-and-access-rights
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W05]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-enumservicesstatusexw
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W07]: https://learn.microsoft.com/en-us/windows/win32/wmisdk/access-to-wmi-namespaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W10]: https://learn.microsoft.com/en-us/windows/win32/etw/about-event-tracing
[W11]: https://learn.microsoft.com/en-us/windows/win32/api/pdh/nf-pdh-pdhaddenglishcounterw
[W12]: https://learn.microsoft.com/en-us/windows/win32/procthread/process-security-and-access-rights
[W14]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-getperformanceinfo
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W16]: https://learn.microsoft.com/en-us/windows-hardware/drivers/gettingstarted/
[W18]: https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison
[W19]: https://learn.microsoft.com/en-us/windows-server/storage/refs/refs-overview
[W20]: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W23]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable
[W24]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getadaptersaddresses
[W25]: https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-getiftable2
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W27]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedudptable
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2


## Wave 05 coverage update

| Area | Delivered | Open coverage |
|---|---|---|
| CPU | Reported clock buffer sized for active processors. Existing CPU monitoring, topology and optional attributed temperature feed hardware views. | Physical multi-group test, package power, effective clock and thermal indicators. |
| GPU | LUID-scoped native driver readings, scoped memory usage, NVML and optional NVIDIA utility. | AMD/Intel vendor runtimes, hybrid validation and linked nodes. |
| Storage | NVMe health counters/thresholds and ATA/SATA prediction. | Device-specific attributes, bridge/RAID and elevated coverage. |
| Firmware | BIOS date and advertised empty DIMM slots. | Diverse SMBIOS providers and firmware fixtures. |
| Health | Same-capture thresholds and exact opt-in storage counter growth. | Live hardware fault replay and multi-host adaptive holdout. |

[Wave 05 validation](../docs/architecture/nacht-0.3.0/implementation/HARDWARE_VALIDATION.md)
