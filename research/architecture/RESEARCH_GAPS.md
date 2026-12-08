# Пробелы исследования и необходимые стенды

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-RESEARCH-GAPS | architecture | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Пробелы исследования и необходимые стенды |

## Overview

Состояние на 2026-12-05. Существование API проверялось по первоисточникам, доступность через отдельные пробы одного стандартного Windows токена. Внедрение provider routes и их производительность остаются UNVERIFIED.

## Technical Details

| Пробел | Эксперимент | Связь |
|---|---|---|
| Разные ACL и SKU | Win11 Home/Pro/Enterprise, local/domain policy, стандартный и elevated токены; фиксированные expected scopes | R001 R002 R007 R008 R017 R018 [W01] [W21] [W31] |
| Native event/API fallbacks и зависшие вызовы | API vs current utility, thread lifetime, WMI stalled, cleanup и time skew | R002 R004 R020 [W07] [W08] [W10] |
| Процесс и файл исчезают во время чтения | PID reuse/terminal process; file replacement, PPL, test trust policy и revocation off-line | R003 R005 R022 [W12] [W22] [S04] [S12] [S14] |
| Storage path и видимость health | NVMe/SATA/USB/RAID/Spaces, locked/writable ACL, endurance flags, cold boot, cross-layer identity | R012 R013 R026 R027 [W20] [H16] [H19] [H22] [H25] |
| Вендорные и OEM сенсоры | AMD/Intel/NVIDIA, mixed GPUs, OEM fans, CPU package W/°C, Arm64 separate; сравнить единицы и SDK/legal terms | R009 R010 R019 R025 R027 [H10] [H11] [H12] [H13] [H14] [H15] [H30] |
| Безопасность | Sysmon optional, Defender passive/alternate product, enforced policy, vTPM/legacy BIOS, BitLocker state & ACL | R017 R018 R024 [W33] [W34] [D12] [D25] [D26] [D29] [H29] |
| Update и системное здоровье | Known failure/retry/recovery, CBS race, DISM full vs metadata and wrappers | R014 R015 R023 [G01] [G06] [G16] [G18] |
| Истории и качество правил | Чистый корпус, границы workload, min sample calibration, bounded retention и датировки; release/host-day метрики | R020 R021 R024 R028 [G11] [G12] [G13] [D19] |
| Реальное сравнение release | Зафиксировать 0.2.0 p50/p95 на одинаковых профилях, latency/overhead и schema goldens; повторить Linux 0.1.1 | R006 |

## Data Sources

Матрица привязана к [реестру идей](../03_IMPLEMENTATION_BACKLOG.md) и [провайдерам](../05_PROVIDER_MATRIX.md). Команды smoke лаборатории и observed results описаны в [верификации](../testing/VALIDATION.md).

## APIs

Требуют gate: Native PnP/SCM и EvtQuery, DXGI/PDH, documented storage IOCTL, WUA History, WSC/FVE, package enumerator в доступном Windows scope.

## Permissions

Результат под elevated токеном в VM устанавливает различие доступа. Продукт по умолчанию использует текущий токен. Не переносить возможности лаборатории в core assumptions.

## Alternative Methods

Ветка эксперимента использует управляемый стенд или malformed/wrapped fixtures, когда нужный hardware не доступен. Явно отмечать simulation.

## Limitations

Объекты внутри RAID/USB bridge, закрытые каналы, unsupported editions и другая platform из принятых ограничений обусловливают остаточные UNAVAILABLE.

## Reliability

Для каждого незакрытого пробела записать точный build, видимость source, состояние entity, error/status и воспроизведимый тест.

## False Positives

Denied and missing data, profile disabled, no compatible driver, Power mode и unknown baseline не подразумевают malfunction.

## NACHT Integration

Владелец реализации закрывает пробелы по backlog IDs в согласованной архитектуре и поднимает уровень статуса только в границах полученного evidence.

## Testing Strategy

Начать с ACL, таймаутов и stable identity. Далее очередь P1. P2 и P3 использовать собственные exit gates.

## Предлагаемые проверки

Повторить безопасную проверку доступности и совместимости на лабораторных Windows конфигурациях.

## Предлагаемые алгоритмы

Классифицировать пробел как data, rights, transport, test, semantics or scope с наблюдаемой причиной.

## Связанные документы

[Состояние](../RESEARCH_STATE.md) · [Дорожная карта](ROADMAP_030.md)

## References

- [D12] · Sysinternals Sysmon
- [D19] · Sigma rule specification
- [D25] · Secure Boot and Trusted Boot
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D29] · Win32_EncryptableVolume
- [G01] · DISM Repair a Windows Image
- [G06] · WUA IUpdateSearcher QueryHistory
- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [G13] · NIST Engineering Statistics Handbook proportions
- [G16] · DismCheckImageHealth
- [G18] · Windows Update log files
- [H10] · NVML Device Queries
- [H11] · AMD ADLX performance monitoring
- [H12] · Intel Graphics Control Library
- [H13] · AMD uProf
- [H14] · Intel Performance Counter Monitor
- [H15] · Arm WindowsPerf documentation
- [H16] · Windows NVMe devices
- [H19] · IOCTL_ATA_PASS_THROUGH
- [H22] · Disk extents IOCTL
- [H25] · NVMe specifications
- [H29] · Tbsi_GetDeviceInfo
- [H30] · Develop for Windows on Arm
- [S04] · WinVerifyTrust
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [W01] · Windows 11 release information
- [W07] · Access to WMI namespaces
- [W08] · EvtQuery
- [W10] · About Event Tracing
- [W12] · Process security and access rights
- [W20] · Storage Spaces overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W31] · Event logging channel access
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[D25]: https://learn.microsoft.com/en-us/windows/security/operating-system-security/system-security/secure-the-windows-10-boot-process
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D29]: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[G13]: https://www.itl.nist.gov/div898/handbook/prc/section2/prc241.htm
[G16]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism/dismcheckimagehealth-function?view=windows-11
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[H10]: https://docs.nvidia.com/deploy/nvml-api/latest/api/group__nvmlDeviceQueries.html
[H11]: https://gpuopen.com/manuals/adlx/adlx-sdk-references/adlx-interfaces/performance-monitoring/iadlxperformancemonitoringservices/
[H12]: https://github.com/intel/drivers.gpu.control-library
[H13]: https://www.amd.com/en/developer/uprof.html
[H14]: https://github.com/intel/pcm
[H15]: https://learn.arm.com/install-guides/wperf/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H19]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddscsi/ni-ntddscsi-ioctl_ata_pass_through
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H25]: https://nvmexpress.org/specifications/
[H29]: https://learn.microsoft.com/en-us/windows/win32/api/tbs/nf-tbs-tbsi_getdeviceinfo
[H30]: https://learn.microsoft.com/en-us/windows/arm/overview
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[W01]: https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information
[W07]: https://learn.microsoft.com/en-us/windows/win32/wmisdk/access-to-wmi-namespaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W10]: https://learn.microsoft.com/en-us/windows/win32/etw/about-event-tracing
[W12]: https://learn.microsoft.com/en-us/windows/win32/procthread/process-security-and-access-rights
[W20]: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2
