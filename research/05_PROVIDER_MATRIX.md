# Матрица провайдеров и переключения

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-05-PROVIDER-MATRIX | research | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Матрица провайдеров и переключения |

## Overview

Каталог линий сбора для Windows 11 x64. «✦» означает новую основную линию, интерфейс или расширение набора полей, которого статический аудит не нашёл как отдельный путь в scan/registry 0.2.0. Несколько продуктов в одной строке — одна линия оценки. Платформа и версия конкретного optional runtime требуют проверки отдельно. [W01]

## Technical Details

| ID · источник | Первичный контракт | Альтернатива и необязательные инструменты | Права | Единицы / данные | Стартовый бюджет и кэш | Когда переключать | Источник |
|---|---|---|---|---|---|---|---|
| PV01 · Win32 Registry | HKCU/HKLM, WOW64, typed values | 16/32/64 views document scope; existing inventory code | read keys | enum/count per view | 0.5 s, session TTL 30 s | Required view denied → scoped state. Autoruns export is context only. | [W03] [S06] [S16] |
| PV02 · SCM native config/status ✦ | EnumServicesStatusEx + QueryServiceConfigW | WMI Win32_Service for config and current SCM status-only on failure | enumerate and service per-item query ACL | state/config field counts | 1 s, status TTL ≤5 s | Reconcile per same service name. Avoid misattributing a hosted DLL. | [W04] [W05] [W32] |
| PV03 · Task Scheduler COM | Schedule.Service and folder/task objects | existing COM XML path, user-selected XML or bounded schtasks for known task | folder/task ACL | tasks per readable scope | 2 s, session only | XML equivalent for configuration only. Keep denied child folder. | [W06] [D30] |
| PV04 · Scoped WMI/CIM | class, namespace and provider identity | Get-CimInstance / current COM transport; Event Log historical context | namespace and provider ACL | class fields/records | 2 s, TTL by class ≤30 s | Wrappers share provider. Cancel waiting, cap in-flight and time. | [W07] |
| PV05 · Native Windows Event Log ✦ | EvtQuery/EvtRender XML | current wevtutil query; optional selected EVTX via same API | ACL per channel/file | events per channel/window | 1–2 s/channel, window cache per scan | Fallback same filter and bounds. Export is historical, retain source and time. | [W08] [W09] [W31] [D23] |
| PV06 · Existing ETL ✦ | ETW consumer on an explicitly selected ETL | Event Log only for shared documented event semantics | trace file ACL, schema visibility | events and lost-event count | 5 s chunk, no default cache | Unavailable trace → source unseen. Consider live ETW only after separate design. | [W10] |
| PV07 · PDH per group ✦ | PdhAddEnglishCounterW and coherent batch | native interval counters where same metric; Get-Counter as laboratory tool | counter-dependent | counter-specific, per group/engine | first sample plus bounded interval ≥ predicate minimum | Warm-up, missing counter, per-instance ACL. Never substitute policy or GPU budget for utilization. | [W11] [W26] [H28] |
| PV08 · Process identity ✦ | OpenProcess minimal rights + GetProcessTimes | available process creation events, existing enumeration for visible names | per-process/PPL | PID, creation time, error per field | 0.5 s batch, per scan | Creation time and boot must align with process snapshot. Do not join by name or PID alone. | [W12] [W22] [D24] |
| PV09 · PSAPI commit and cache ✦ | GetPerformanceInfo | PDH Memory counters when semantics match | current token if available | bytes via page size, page/handle counts | 0.2 s, TTL one sampling interval | Check value times and denominator. Distinguish commit from RSS. | [W14] [W26] [W30] |
| PV10 · PnP SetupAPI/CM ✦ | read device interfaces / drivers in scope | present WMI inventory and optional manual device export | object property rights | instance ID, status, package identity | 1.5 s, session TTL 30 s | Confirm present vs installed interface and driver relationship. | [W15] [W16] [S08] |
| PV11 · WUA history ✦ | IUpdateSearcher::QueryHistory locally | WindowsUpdateClient events, selected exported servicing log | current token or object ACL | operations per update identity/revision | 2 s, TTL per scan | Events supplement windows. No online search as implicit fallback. | [W17] [G06] [G18] |
| PV12 · CPU Win32 topology ✦ | GetLogicalProcessorInformationEx | Win32_Processor inventory, current/native frequency path | current process | groups, core counts, cache bytes | 0.5 s, TTL until topology change or rescan | WMI summary is partial. Keep scope under groups and affinity. | [H01] [H02] [H03] [H04] |
| PV13 · SMBIOS and memory ✦ | GetSystemFirmwareTable RSMB, DIMM/board/BIOS identity | WMI Win32_PhysicalMemory/Win32_BIOS | current token and namespace | inventory, bytes and manufacturer fields | 1 s, session TTL 30 s | VM data can be synthetic. Drop serials from routine reports. | [H05] [H06] [H23] [H27] |
| PV14 · DXGI and GPU PDH ✦ | LUID, dedicated/shared, per-engine windows | current display enumeration, vendor data where semantics match | WDDM session/provider rights | bytes, % per engine | 1 s identity and separate sampling interval | QueryVideoMemoryInfo budget is process-scoped. Source disagreement kept visible. | [H08] [H09] [H28] |
| PV15 · Vendor GPU APIs ✦ | NVML, AMD ADLX, Intel IGCL | current NVIDIA CSV for applicable fields; no substitute for absent temperature | installed compatible runtime/driver, field support | °C, W, MHz, rpm/% by domain | 1 s/provider, short sample TTL | Switch by adapter+field, preserve N/A and match identifiers. P2 gated. | [H10] [H11] [H12] |
| PV16 · Vendor CPU and OEM telemetry ✦ | optional Intel PCM, AMD uProf, ARM WindowsPerf and OEM export | ACPI zones, native power status only by matching domain | tool/driver and model-specific | meter-specific W/°C/event count | bench before choosing cap, no background invocation | Research only; no broad sensor fallback when absent. | [H13] [H14] [H15] [H21] [H26] |
| PV17 · Storage properties / NVMe ✦ | DeviceIOControl descriptor, extents and health log | Storage CIM/Get-StorageReliabilityCounter; vendor export optional | readable device handle/IOCTL, per bus | bytes, °C, flags, 128-bit counters | 2 s/device capped, health TTL 30 s | Per-field equivalence and exact device identity. RAID/bridge may remain unavailable. | [H16] [H17] [H18] [H22] [H25] |
| PV18 · SATA / USB transport ✦ | ATA pass-through technical evaluation after safe interface review | standalone Storage CIM, documented bridge vendor export | driver accepts supported handle and caller rights | vendor counter units, health states | existing scope only; measure in lab | No generic equality of vendor attributes. Keep unsupported/blocked. | [H17] [H19] |
| PV19 · Power / battery ✦ | GetSystemPowerStatus, optional battery information | ACPI/OEM already exposed fields | power/battery API, device permission for deeper fields | percent, time, design/full charge capacities as supported | 0.3 s, TTL ≤10 s | No battery and percentage unknown are distinct. A 255 value can encode unknown. | [H20] [H21] [H24] |
| PV20 · IP Helper | current GetAdaptersAddresses, GetIfTable2, TCP/UDP APIs | NetTCPIP cmdlets for comparison; pre-existing ETW source for history | usual local visibility; field-dependent process/read scopes | bytes, endpoints by family, interface IDs | 1 s, per-snapshot cache | Network tables and process lifetimes sampled together. UDP local binds differ from TCP state. | [W23] [W24] [W25] [W27] [W29] |
| PV21 · MSI/MSIX inventory ✦ | MsiEnumProductsExW and PackageManager selected user | existing uninstall Registry; MSIX app installer settings context | known context and cross-user ACL | packages per scope, version | 2 s/technology, TTL 30 s | Dedup by package technology/id/context, Registry does not fill MSIX absence. | [S06] [S07] [S15] [S19] |
| PV22 · Local file trust and identity | current WinVerifyTrust family + catalog, FileIdInfo and SHA-256 | embedded/catalog candidates for policy; manual sign result only with same trust mode | file/target and catalog read scope | signature status, hash bits, file identity | per file ≤0.5 s planned, caps independently | No cache across file churn, policy change, stale registry. Offline context explicit. | [S04] [S05] [S10] [S11] [S12] [S14] |
| PV23 · AV and firewall posture ✦ | WSC, Defender status, INetFwPolicy2 | already present Defender cmdlet, Defender Operational history | per COM/channel/namespace permission | per AV and active profile states | 1.5 s per source, TTL 15 s | WSC aggregates; Defender passive and absent not equivalent. Firewall scopes profile-specific. | [W33] [W34] [D13] [D26] |
| PV24 · Boot, TPM and volume protection ✦ | Secure Boot evidence, TBS Tbsi_GetDeviceInfo, Win32_EncryptableVolume | already accessible OS cache / documented manual state exports | EFI privilege, TBS and FVE scopes independent | state per platform/volume | 2 s, TTL by scope ≤30 s | UEFI off, BIOS, denied and stale cache differ. Encrypting/locked/suspended separate. | [D25] [H29] [D29] |
| PV25 · Integrity and servicing ✦ | native volume dirty / optional DISM state | current CIM/verify-only tools and bounded attributable CBS context | volume ACL; servicing requires authorised token | state per volume/image | quick status ≤2 s; existing opt-in profile for deep | Dirty bit and full verification differ. WRP and DISM answer different questions. | [G01] [G02] [G03] [G16] [G17] |
| PV26 · Existing security events ✦ | already installed Sysmon and accessible Defender/Audit channels | bounded historical evidence or current snapshots with scoped semantics | channel ACL and audited/loaded event configuration | events by source + version + interval | split channel budget with PV05 | No install. Coverage per event class, direction and required fields. | [D12] [D13] [D24] [D26] [D30] |
| PV27 · USN read-only journal ✦ | selected volume/journal API or already exported evidence | ordinary events and snapshots as context | per-volume read rights and supported filesystem | USN sequence and change reason | P3 bench per explicit request, TTL by journal ID | Wrap/reset require new episode. No create/reset/delete journal; no PID attribution from USN. | [D22] [W18] |

## Data Sources

Применимость каждого API начинается с Windows 11 x64 и таблицы Requirements его источника. Поддержка фактического канала, драйвера, устройства, FS или SKU определяется probe. Windows Arm64 и Server используют отдельный план. [W01] [H30] [W19] [W31]

## APIs

Контракты API приведены построчно. Перед регистрацией зафиксировать native DLL/COM, код ошибки, build scope и семантику поля.

## Permissions

Использовать текущий токен, описывать права на объект, namespace, channel и handle. Различать denied, absent и not_applicable. [W21]

## Alternative Methods

Эквивалентный fallback допускается для одинакового объекта, единицы, времени и scope. Исторический контекст, агрегат и косвенный показатель — самостоятельные evidence. Путь запуска инструмента фиксирован, аргументы типизированы, командная строка из исследованной конфигурации не исполняется.

## Limitations

Бюджеты в таблице — стартовые предположения для пробы под лимитом профиля, включая warm-up и cleanup. Кэши по (provider, field, entity, context, epoch) без замены таймаута готовым старым значением.

## Reliability

Уровень прямого evidence присваивается успешному измерению в собственном контракте. Wrapper с тем же underlying provider помогает в совместимости и учитывается как один источник в confirmation. Сходство единиц само по себе не доказывает эквивалентность.

## False Positives

WSC aggregate и Defender mode, ACPI zone и CPU package °C, DXGI process budget и GPU usage, dirty bit и полная проверка не заменяют друг друга. [W33] [D26] [H08] [H21] [G03] [G17]

## NACHT Integration

Registry poll/selection — место регистрации семантически эквивалентных линий. Scan check может присоединять альтернативное supporting evidence по отдельному ключу.

## Testing Strategy

Per-provider fixtures с одинаковым lexical и семантическим scope. Права standard/elevated в изолированном наборе. Таймауты измерять от cold start и на повторе; p95 budget, счетчики output rows и частичный результат при отказе.

## Предлагаемые проверки

Прогнать каждую линию в соответствующей среде Windows 11 на наличии сущности, доступе и результате запроса.

## Предлагаемые алгоритмы

Переключать источник после classified status и только внутри одной семантики. Сохранять исходный код ошибки.

## Связанные документы

[Карта покрытия](04_COVERAGE_MATRIX.md) · [Программа верификации](testing/VALIDATION.md)

## References

- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D22] · Change journals
- [D23] · EvtExportLog
- [D24] · Security event 4688 process creation
- [D25] · Secure Boot and Trusted Boot
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D29] · Win32_EncryptableVolume
- [D30] · Security audit event 4698
- [G01] · DISM Repair a Windows Image
- [G02] · SFC verification
- [G03] · CHKDSK
- [G06] · WUA IUpdateSearcher QueryHistory
- [G16] · DismCheckImageHealth
- [G17] · FSCTL_IS_VOLUME_DIRTY driver contract
- [G18] · Windows Update log files
- [H01] · GetLogicalProcessorInformationEx
- [H02] · Win32_Processor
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
- [H21] · ACPI specification
- [H22] · Disk extents IOCTL
- [H23] · Win32_PhysicalMemory
- [H24] · System power status
- [H25] · NVMe specifications
- [H26] · Thermal Management Implementation
- [H27] · Win32_BIOS
- [H28] · GPUs in Task Manager
- [H29] · Tbsi_GetDeviceInfo
- [H30] · Develop for Windows on Arm
- [S04] · WinVerifyTrust
- [S05] · CryptCATAdminCalcHashFromFileHandle2
- [S06] · Windows Installer uninstall registry key
- [S07] · PackageManager FindPackagesForUser
- [S08] · Components of a driver package
- [S10] · CertGetCertificateChain
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [S15] · MSIX app installer update settings
- [S16] · Sysinternals Autoruns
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
- [W17] · Windows Update Agent API
- [W18] · File system functionality comparison
- [W19] · ReFS overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W23] · GetExtendedTcpTable
- [W24] · GetAdaptersAddresses
- [W25] · GetIfTable2
- [W26] · Windows per-counter data collection
- [W27] · GetExtendedUdpTable
- [W29] · Get-NetIPConfiguration
- [W30] · PERFORMANCE_INFORMATION
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D22]: https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals
[D23]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtexportlog
[D24]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4688
[D25]: https://learn.microsoft.com/en-us/windows/security/operating-system-security/system-security/secure-the-windows-10-boot-process
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D29]: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G02]: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
[G03]: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/chkdsk
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G16]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism/dismcheckimagehealth-function?view=windows-11
[G17]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ifs/fsctl-is-volume-dirty
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[H01]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
[H02]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-processor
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
[H21]: https://uefi.org/specifications
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H23]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
[H24]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getsystempowerstatus
[H25]: https://nvmexpress.org/specifications/
[H26]: https://learn.microsoft.com/en-us/windows-hardware/drivers/kernel/thermal-management-implementation
[H27]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-bios
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[H29]: https://learn.microsoft.com/en-us/windows/win32/api/tbs/nf-tbs-tbsi_getdeviceinfo
[H30]: https://learn.microsoft.com/en-us/windows/arm/overview
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S05]: https://learn.microsoft.com/en-us/windows/win32/api/mscat/nf-mscat-cryptcatadmincalchashfromfilehandle2
[S06]: https://learn.microsoft.com/en-us/windows/win32/msi/uninstall-registry-key
[S07]: https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[S10]: https://learn.microsoft.com/en-us/windows/win32/api/wincrypt/nf-wincrypt-certgetcertificatechain
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[S15]: https://learn.microsoft.com/en-us/windows/msix/app-installer/update-settings
[S16]: https://learn.microsoft.com/en-us/sysinternals/downloads/autoruns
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
[W17]: https://learn.microsoft.com/en-us/windows/win32/wua_sdk/portal-client
[W18]: https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison
[W19]: https://learn.microsoft.com/en-us/windows-server/storage/refs/refs-overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W23]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable
[W24]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getadaptersaddresses
[W25]: https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-getiftable2
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W27]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedudptable
[W29]: https://learn.microsoft.com/en-us/powershell/module/nettcpip/get-netipconfiguration
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2


## Wave 05 implementation status

PV14 now adds WDDM performance by exact DXGI LUID and scopes DXGI budget to NACHT's process. PV07 supplements the engine sample with adapter dedicated/shared memory. PV15-nvml supports the installed NVIDIA runtime, including driver and API version and field-level availability. PV17 adds standard NVMe fields and the SATA failure prediction flag. Direct ADLX/IGCL and universal CPU sensor coverage remain open. [Wave 05 provider and audit matrix](../docs/architecture/nacht-0.3.0/implementation/HARDWARE_PROVIDER_MATRIX.md)
