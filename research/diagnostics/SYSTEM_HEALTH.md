# Диагностика здоровья Windows

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-SYSTEM-HEALTH | diagnostics | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Диагностика здоровья Windows |

## Overview

Состояние компонентов, устойчивость во времени и возможная первопричина оцениваются отдельно. Журнал подтверждает наблюдаемый эпизод и требует привязки к сущности и версии системы. [D27] [G01] [G05] [G07]

## Technical Details

| Класс | Диагностический алгоритм | Ограничение · тест |
|---|---|---|
| Системные файлы | При явном запросе и подходящем токене использовать `sfc /verifyonly`, оценить завершение и атрибутируемую часть CBS; классифицировать verified clean, evidence of violation, ambiguous, denied. [G02] | Проверить clean, truncated output, старый CBS, другой язык, отсутствие прав. |
| Component store | Проверка уже известного статуса и полное сканирование — разные режимы. Candidate `DismCheckImageHealth` сохраняет результат и выбранный режим. [G01] [G16] | Два режима, cancel/end race, non-elevated, timeout и неоднозначный CLI output. |
| Сбой драйвера | Привязать WHEA/PnP или WDDM TDR к классу и конкретному устройству, сверить версии и повторы после запуска/обновления. [G04] [G14] [W15] | Hot unplug, переход питания, разные адаптеры и event GUID. |
| Файловая система | Идентифицировать volume GUID и тип ФС. При поддержке читать dirty state, дополнять событиями ФС и Storage. Для ручной диагностики допустима прежняя read-only проверка. [W18] [W19] [G03] [G17] | NTFS clean/dirty, ReFS, locked, mount-only, не считать dirty результатом полного скана. |
| Деградация диска | Разобрать SMART/NVMe и storage errors, выделить явные critical flags и изменения стабильных счётчиков на том же носителе. [H16] [H17] [H25] | USB bridge, новые прошивки, reset/disconnect, отсутствие counters. |
| Memory pressure | Несколько последовательных окон низкой available physical + commit/limit high, отдельный paging signal. Хранить долю валидных окон. [W14] [W30] [W26] | Вариант без pagefile, benign cache fill, нулевой denominator, resume. |
| Ресурсные утечки | Для идентичного процесса robust slope private bytes и handles, повтор нескольких окон, контекст work phase. [W22] [G10] [G15] [G12] | Перезапуск, bounded cache warmup, длительные задачи и GC. |
| CPU/IO перерасход | Рассчитать delta по стабильным process identity и системе; сравнить с baseline одинакового режима. [W22] [W26] [H03] [G12] | Antivirus scan, компиляция, scheduler burst, нестабильные окна. |
| Сбои приложений | Кластер WER по signature/version и временным окнам; отдельно сходный модуль и частота на хосте. [G07] [D27] | Повторы одной записи, смена locale/version и совпадение имён. |
| Windows Update | Группировать `QueryHistory` по update identity/revision/operation. Повторный отказ и последующий успех отображать по порядку. [W17] [G06] [G18] | Supersedence, пустая история, WSUS и изменения после reboot. |
| Службы | Сопоставить конфигурацию, статусы и доступную историю отказов. Проверять автоматический/trigger start и текущую фазу загрузки. [W04] [W05] [W32] | Manual stopped, delayed auto, service recovery и отказ ACL. |
| Нестабильность системы и шум | Связать unexpected restart/WHEA с наблюдаемым окном загрузки и независимыми симптомами. Группировать provider/ID/version и считать эпизоды, а не только event count. [G04] [G05] [D27] | Один Kernel-Power 41 не раскрывает причину. Проверить rollover, clock correction и benign shutdown. |
| Сеть | Сопоставить per-interface link, IP, route/DNS config и выдаваемые метрики. Выделить локальное несоответствие и scope. [W24] [W25] [W29] | VPN, disconnected NIC, отложенные маршруты, языки и изолированные сегменты. |

## Data Sources

Event Log, WER, Setup/Windows Update history, SCM, volume/device, PDH, IP Helper и уже доступные служебные журналы. [W05] [W08] [W17] [W25] [G07] [G18]

## APIs

EvtQuery/EvtRender, WUA `QueryHistory`, DISM documented API, `FSCTL_IS_VOLUME_DIRTY` для подходящего тома, `GetPerformanceInfo`, process timing/memory APIs. Будущие adapters фиксируют параметры чтения. [W08] [W09] [W14] [W22] [G06] [G10] [G16] [G17]

## Permissions

Часть каналов и handles доступны только при подходящем ACL. Проверки SFC/DISM выполняются вручную в поддерживаемом режиме при полномочиях. NACHT не включает режим ремонта и не меняет службы. [W21] [W31] [G01] [G02]

## Alternative Methods

Сохранить текущие системные утилиты как opt-in path и ограниченно использовать доступную историю. Старый CBS или высокий disk IO дают диагностический контекст. [G01] [G02] [G18]

## Limitations

History source и latch state зависят от retention и версии. Большинство диагностик устанавливает локальный симптом. Сравнение baseline применимо только при сопоставимом режиме нагрузки.

## Reliability

Подтверждать симптом прямой метрикой или независимым событием, выводить время, объект и возможную альтернативу. Условные пороги откалибровать на baseline, сравнимом по hardware/OS.

## False Positives

Первый запуск после обновления, maintenance window, idle power saving, VM snapshot, disk hot swap, patch retries, повтор сервиса по trigger и сохранённый crash report.

## NACHT Integration

Общие snapshots между профилями, локальные правила поверх typed findings. P0 — события и причины состояний. P1 — health по компонентам и объекты storage/PnP. P2 — тренды и причинные кандидаты.

## Testing Strategy

Детерминированные временные fixtures для всех строк таблицы, trusted reference environment для SFC/DISM, Windows 11 standard/elevated в VM и offset validation для storage. Измерить p95 и долю partial results.

## Предлагаемые проверки

Добавить Windows Update history, WER clusters, WHEA/TDR, commit pressure и network config. [G04] [G06] [G07] [G14] [W30] [W29]

## Предлагаемые алгоритмы

Связанные гипотезы ранжировать по совместимости сущности и времени. Вывод сопровождается наблюдениями и пробелами.

## Связанные документы

[System Health Analysis](../algorithms/SYSTEM_HEALTH_ANALYSIS.md) · [Storage и NVMe](../hardware/STORAGE_NVME.md)

## References

- [D27] · NIST SP 800-92 log management
- [G01] · DISM Repair a Windows Image
- [G02] · SFC verification
- [G03] · CHKDSK
- [G04] · Windows Hardware Error Architecture
- [G05] · Advanced troubleshooting for Event ID 41
- [G06] · WUA IUpdateSearcher QueryHistory
- [G07] · Windows Error Reporting
- [G10] · GetProcessMemoryInfo
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [G14] · WDDM Timeout Detection and Recovery
- [G15] · GetProcessHandleCount
- [G16] · DismCheckImageHealth
- [G17] · FSCTL_IS_VOLUME_DIRTY driver contract
- [G18] · Windows Update log files
- [H03] · GetSystemTimes
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H25] · NVMe specifications
- [W04] · Service security and access rights
- [W05] · EnumServicesStatusExW
- [W08] · EvtQuery
- [W09] · EvtRender
- [W14] · GetPerformanceInfo
- [W15] · Device interface enumeration
- [W17] · Windows Update Agent API
- [W18] · File system functionality comparison
- [W19] · ReFS overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W24] · GetAdaptersAddresses
- [W25] · GetIfTable2
- [W26] · Windows per-counter data collection
- [W29] · Get-NetIPConfiguration
- [W30] · PERFORMANCE_INFORMATION
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW

[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G02]: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
[G03]: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/chkdsk
[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G07]: https://learn.microsoft.com/en-us/windows/win32/wer/windows-error-reporting
[G10]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-getprocessmemoryinfo
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[G14]: https://learn.microsoft.com/en-us/windows-hardware/drivers/display/timeout-detection-and-recovery
[G15]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesshandlecount
[G16]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism/dismcheckimagehealth-function?view=windows-11
[G17]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ifs/fsctl-is-volume-dirty
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[H03]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getsystemtimes
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H25]: https://nvmexpress.org/specifications/
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W05]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-enumservicesstatusexw
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W14]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-getperformanceinfo
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W17]: https://learn.microsoft.com/en-us/windows/win32/wua_sdk/portal-client
[W18]: https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison
[W19]: https://learn.microsoft.com/en-us/windows-server/storage/refs/refs-overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W24]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getadaptersaddresses
[W25]: https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-getiftable2
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W29]: https://learn.microsoft.com/en-us/powershell/module/nettcpip/get-netipconfiguration
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
