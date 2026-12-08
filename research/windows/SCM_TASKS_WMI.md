# Службы, Task Scheduler и WMI

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-SCM-TASKS-WMI | windows | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Службы, Task Scheduler и WMI |

## Overview

Конфигурация и состояние существуют на разной гранулярности. Доступ на перечисление контейнера не гарантирует чтение каждой записи. [W04] [W05] [W06] [W07]

## Technical Details

SCM. EnumServicesStatusEx может перечислять доступную подвыборку. Для конфигурации читать каждый service handle с SERVICE_QUERY_CONFIG. Конфигурация запуска, состояние, process image и driver package остаются отдельными объектами. [W04] [W05] [W32] [S08]

Task Scheduler. Хранить canonical task path, enabled, trigger/action type и результат последнего запуска если доступен. COM Handler хранить как идентификатор действия. [W06]

WMI. Указывать namespace/class и возвращать видимые части при сбое одного поля или класса. Отбор свойств и количества объектов ограничивает нагрузку. [W07]

## Data Sources

SCM local, Schedule.Service COM, доступные WMI namespaces, исторические события и пользовательский экспорт. [W04] [W06] [W07] [D30]

## APIs

`OpenSCManagerW`, `EnumServicesStatusExW`, `OpenServiceW/QueryServiceConfigW`, `ITaskService`, `ITaskFolder`, `IRegisteredTask`, `IWbemServices`. Все handles и COM references закрываются. [W04] [W05] [W06] [W07] [W32]

## Permissions

Минимальные enumerate/query rights, без изменяющих capabilities. Task folder ACL отдельны. Kill-on-timeout допустим только для принадлежащей NACHT fallback-утилиты, не для источника ОС. [W04] [W06] [W07]

## Alternative Methods

WMI дополняет конфигурационный контекст SCM. XML выбранной задачи — snapshot и зависит от того же ACL. CIM wrapper портируем по transport, а происхождение остаётся WMI. [W06] [W07] [W32]

## Limitations

Задача может быть отключена, скрыта и недоступна на уровне folder. WMI может ждать провайдера; ограничение внешнего ожидания не доказывает, что зависшая COM-операция остановлена. [W06] [W07]

## Reliability

Вывод. Отделить timeout ожидания от завершения native call, на входе ограничить concurrency, на выходе сохранить scope. Изменение во время обхода помечать как churn.

## False Positives

Штатные service recovery, trigger startup, software updater и служба для per-user session. Denied scope не считать пустым.

## NACHT Integration

Доработка существующих `internal/app/tasks_windows.go`, `internal/app/security_windows.go`, `internal/control/platform_windows.go`, без второго дерева задач. SCM config усиливает status fallback.

## Testing Strategy

Синтетические COM результаты и интеграционный тест hidden/disabled/denied; service staged deployment, смена статуса, namespace denied, timeout и bounded cleanup.

## Предлагаемые проверки

Закрыть SCM config gap и показать точную область обхода Task Scheduler.

## Предлагаемые алгоритмы

Сохранять независимые state/config и не извлекать историю из текущего состояния.

## Связанные документы

[Архитектура Windows](WINDOWS_ARCHITECTURE.md) · [Покрытие](../04_COVERAGE_MATRIX.md)

## References

- [D30] · Security audit event 4698
- [S08] · Components of a driver package
- [W04] · Service security and access rights
- [W05] · EnumServicesStatusExW
- [W06] · Task Scheduler 2.0 interfaces
- [W07] · Access to WMI namespaces
- [W32] · QueryServiceConfigW

[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W05]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-enumservicesstatusexw
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W07]: https://learn.microsoft.com/en-us/windows/win32/wmisdk/access-to-wmi-namespaces
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
