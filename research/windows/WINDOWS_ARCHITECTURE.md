# Архитектура Windows и системные API

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-WINDOWS-ARCHITECTURE | windows | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Архитектура Windows и системные API |

## Overview

Факт. Windows разделяет пользовательский режим и режим ядра. NACHT работает в пользовательском режиме и получает доступ к объектам через документированные интерфейсы и ACL. Цель исследования — Windows 11 x64. Редакция, сборка, архитектура процесса, тип сессии и наличие конкретного компонента проверяются раздельно. [W01] [W02] [W21]

## Technical Details

| Область | Что доступно и где проходит граница |
|---|---|
| Win32 и NT | Win32 — основной контракт. Даже документированные части `NtQuerySystemInformation` сопровождаются предупреждением об изменяемости API, поэтому по каждому классу нужны документированный формат, безопасная обработка неизвестного размера и обоснование перед применением. Кандидатов для 0.3.0 нет. [W13] |
| Registry | Пара HKLM/HKCU и доступные 32/64 представления. Имя ключа, представление и SID scope нужны для дедупликации. Результат ограничен загруженными и читаемыми hive. [W03] |
| Службы | Состояние из SCM, конфигурация из отдельных чтений. При выдаче образа разделять исполняемый хост, полезный модуль и состояние запуска. [W04] [W05] [W32] |
| Задачи | Путь папки и задачи, режим активности, триггеры, действия, последнее известное выполнение. Факт существования задачи отделён от истории запуска. [W06] [D30] |
| WMI/CIM | Значение принадлежит классу, namespace, экземпляру и провайдеру. Namespace ACL и исчерпание бюджета представляют собой разные состояния. [W07] |
| Event Log | Provider, channel, Event ID и version вместе определяют схему. Record ID относится к конкретному журналу. Проверять окно удержания. [W08] [W09] [W31] |
| ETW и PDH | ETW даёт поток событий либо ранее записанный trace. PDH даёт счётчики с собственным типом и состоянием выборки. Для rate-counter нужен расчёт по пригодным выборкам за интервал. [W10] [W11] [W26] |
| Процессы и память | PID вместе с временем создания идентифицирует наблюдаемое воплощение процесса. Commit, RSS, физическая память и кэш — разные метрики. [W12] [W14] [W22] [W30] |
| PnP и драйверы | Дерево устройств, интерфейсы, пакет и состояние службы драйвера — разные слои. Видимые интерфейсы перечисляются по классу. [W15] [W16] [S08] |
| Windows Update | WUA разделяет историю операций и поиск обновлений. Сбор истории в NACHT опирается на `QueryHistory` и хранит операцию и результат. [W17] [G06] |
| NTFS, ReFS, Storage Spaces | Сначала определить ФС и топологию. Наличие API для NTFS не переносит его семантику на ReFS автоматически. В пуле есть отдельные физические и виртуальные диски, а том может иметь несколько extents. [W18] [W19] [W20] [H22] |
| Архитектура безопасности | Эффективный токен, DACL объекта, настройки политики и актуальное поведение фиксируются отдельно. WSC, Defender и firewall отвечают на разные вопросы. [W21] [W33] [W34] |

## Data Sources

Локальные Registry, SCM, Task Scheduler COM, CIM, Event Log, счётчики и PnP — базовые поверхности. WUA history, сведения о загрузке, Storage Spaces и security channels подбираются по edition, build, наличию сервиса и разрешению пользователя на расширенный scope. [W03] [W04] [W06] [W07] [W17] [W20] [W31]

## APIs

`RegOpenKeyExW` и `RegEnumValueW`; `EnumServicesStatusExW`, `OpenServiceW`, `QueryServiceConfigW`; `ITaskService` и `IRegisteredTask`; `IWbemServices`; `EvtQuery/EvtNext/EvtRender`; `PdhAddEnglishCounterW`; `OpenProcess/GetProcessTimes`; `GetPerformanceInfo`; конфигурационные API SetupAPI/CM; `IUpdateSearcher::QueryHistory`. Перед включением сохранять межсборочный тест структуры и кода возврата. [W03] [W04] [W05] [W06] [W07] [W08] [W09] [W11] [W12] [W14] [W15] [W22] [W32] [G06]

## Permissions

Использовать текущий токен. Для Registry запрашивать чтение, для SCM — права перечисления и отдельные права запроса на объект. Доступ к Security channel определяется доступом к каналу, а доступ к полям процессов — правами к процессу и уровнем защиты. Отказ у одного элемента сохраняет остальные. [W03] [W04] [W12] [W21] [W31]

## Alternative Methods

Сохранить существующий `wevtutil` как ограниченный путь к тому же журналу. Сверять инвентаризацию SCM и WMI только в пересекающемся scope. К данным, уже предоставленным вручную, применять парсеры только для изначально заявленного типа. [W04] [W07] [W08] [W31]

## Limitations

ETW, WMI, AppX и аппаратные адаптеры требуют конечного бюджета и отдельной проверки фактической поддержки. Event Log может содержать историю короче запроса. Ни метка события, ни факт регистрации драйвера не устанавливают причину сбоя. [W07] [W10] [W16] [W31] [G05]

## Reliability

Вывод. Один объект может быть виден через разные API с общей зависимостью от ядра, службы или провайдера. Сохранить время, объект, scope и происхождение каждой величины. Степень согласия оценивать после проверки этих полей.

## False Positives

Ручная служба со штатным триггером, фоновый установщик, пользовательская задача, выключенный адаптер и тестовая VM должны иметь штатные контрольные сценарии. Изменения конфигурации учитывать вместе с планом обновления.

## NACHT Integration

Добавлять системные наблюдения к существующему реестру и Scan Engine, сохраняя провайдеры 0.2.0 для совместимости. Подробные контракты в [матрице источников](../05_PROVIDER_MATRIX.md) и [архитектуре 0.3.0](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

Сверить одинаковый scope доступных API под стандартным токеном и администратором в лаборатории. Добавить Windows 11 Home и Pro, разную локаль, PPL, пустые/недоступные журналы, закрытый дочерний раздел Task Scheduler и том без буквы. Записать версии, длительность и источник каждого результата.

## Предлагаемые проверки

Native Event Log с учётом coverage канала, конфигурация SCM, топология PnP и локальная история WUA. [W05] [W08] [W15] [G06]

## Предлагаемые алгоритмы

Связать наблюдения ситуаций по `(boot, PID, creation time)` и хранить несколько оценок охвата в [спецификации корреляции](../algorithms/EVIDENCE_CORRELATION.md). [W22]

## Связанные документы

[Карта покрытия NACHT](../04_COVERAGE_MATRIX.md) · [Event Log, ETW и PDH](EVENT_LOG_ETW_PDH.md) · [SCM, задачи и WMI](SCM_TASKS_WMI.md)

## References

- [D30] · Security audit event 4698
- [G05] · Advanced troubleshooting for Event ID 41
- [G06] · WUA IUpdateSearcher QueryHistory
- [H22] · Disk extents IOCTL
- [S08] · Components of a driver package
- [W01] · Windows 11 release information
- [W02] · User mode and kernel mode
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
- [W13] · NtQuerySystemInformation
- [W14] · GetPerformanceInfo
- [W15] · Device interface enumeration
- [W16] · Windows drivers getting started
- [W17] · Windows Update Agent API
- [W18] · File system functionality comparison
- [W19] · ReFS overview
- [W20] · Storage Spaces overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W26] · Windows per-counter data collection
- [W30] · PERFORMANCE_INFORMATION
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[W01]: https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information
[W02]: https://learn.microsoft.com/en-us/windows-hardware/drivers/gettingstarted/user-mode-and-kernel-mode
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
[W13]: https://learn.microsoft.com/en-us/windows/win32/api/winternl/nf-winternl-ntquerysysteminformation
[W14]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-getperformanceinfo
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W16]: https://learn.microsoft.com/en-us/windows-hardware/drivers/gettingstarted/
[W17]: https://learn.microsoft.com/en-us/windows/win32/wua_sdk/portal-client
[W18]: https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison
[W19]: https://learn.microsoft.com/en-us/windows-server/storage/refs/refs-overview
[W20]: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2
