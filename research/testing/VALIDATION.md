# Верификация источников и архитектурных гипотез

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-VALIDATION | testing | 2026-12-05 | DOCUMENTED · VERIFIED · PROPOSED · UNVERIFIED | Верификация источников и архитектурных гипотез |

## Overview

VERIFIED в этом документе означает наблюдение на одной Windows 11 x64, build 26200, стандартный токен. Измерена видимость через встроенные wrappers и COM probe. Результаты не переносятся на native implementation, другие хосты или другие токены. [W01]

## Technical Details

| Проба чтения | Наблюдаемый исход на исследованном стенде | Граница |
|---|---|---|
| CIM Win32_Processor, Win32_PhysicalMemory | Оба дали результаты | Проверка enumerability, без проверки каждого поля. [H02] [H23] |
| SCM Get-Service, Task Scheduler COM root | Доступны | Подтверждение наличия доступного сервиса и корневой папки, без чтения всех объектов. [W04] [W06] |
| Get-WinEvent System / Application | Оба дали читаемую запись | Один исход на канал, без проверки исторического покрытия или native EvtQuery. [W08] [W31] |
| Get-WinEvent Security | Отказ в доступе | Свойство текущего токена/канала. Интерпретация как `restricted`. [W21] [W31] |
| Defender / Sysmon Operational | Тот же инструмент не нашёл видимого лога при запросе метаданных | Не установлены наличие продукта, конфигурация канала и причины отсутствия видимости. [D12] [D13] |
| Get-NetIPConfiguration, Get-PhysicalDisk | Оба дали результаты | Подтверждены только доступные records, без сверки native identity и SMART. [W28] [W29] |

## Data Sources

Прочитан исходный код 0.2.0. Полевые пробы используют Get-CimInstance, Get-Service, Get-WinEvent, Get-NetIPConfiguration, Get-PhysicalDisk и Schedule.Service Connect/GetFolder. В отчёт попали только исходы чтения, без идентификаторов, событий и значений хоста.

## APIs

Следующая стадия использует EvtQuery и WMI/SCM exact queries по одинаковому scope, DXGI, PDH, WUA QueryHistory, Native IOCTL и заявленные optional SDK. API references перечислены в [реестре](../06_SOURCE_REGISTRY.md).

## Permissions

Проверить native API на стандартном токене и, отдельно, elevated в изолированной VM. Не делать автоматическое повышение, audit setup или запись в системную конфигурацию текущего хоста.

## Alternative Methods

Даже успешно независимо выполненный wrapper smoke имеет статус VERIFIED только по wrapper. Сравнение native/wrapper семантики — отдельная проверка.

## Limitations

Отсутствуют физические comparator стенды, Windows ARM64 и controlled adversarial telemetry. В этой фазе тесты реализации и benchmark latency 0.2.0 не запускались.

## Reliability

Будущая release matrix. Golden CLI и JSON, all seven profiles, config migrate/rollback, concurrent/cancel, report redaction and default, ConPTY TUI, Linux parity. Считать p50/p95 CPU, RSS, local state bytes, query count, timeout rate и coverage by scope.

## False Positives

Каждой потенциальной detection fixture назначить verified benign/positive/unknown вручную, меры на holdout. Negative corpus включает policy maintenance, passive Defender и no-data.

## NACHT Integration

Стартовый предлагаемый гейт quick p95 ≤120% измеренного baseline на фиксированной группе хостов; абсолютные check budgets из существующего профиля. Утвердить числа после непустых cold/warm выборок. Separate cap на rows/bytes/events; бюджет проверить при denied/large inputs.

## Testing Strategy

Фиксировать версию Windows, API, права, scope и expected rows, сравнивать output не по имени UI, а по structured IDs. Проверять timeout worker cleanup, cap, duplicate events, PID reuse and file swap, отсутствие изменений системы и сетевых обращений.

## Предлагаемые проверки

Проверить полноту по полю и объекту, event history и условия переключения. Для rules — synthetic replay без реальных образцов.

## Предлагаемые алгоритмы

Статистику качества считать на одинаковом scope с unknown cases и измеренным задержками.

## Связанные документы

[Agent Handoff](../01_AGENT_HANDOFF.md) · [Открытые вопросы](../architecture/RESEARCH_GAPS.md) · [Матрица провайдеров](../05_PROVIDER_MATRIX.md)

## References

- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [H02] · Win32_Processor
- [H23] · Win32_PhysicalMemory
- [W01] · Windows 11 release information
- [W04] · Service security and access rights
- [W06] · Task Scheduler 2.0 interfaces
- [W08] · EvtQuery
- [W21] · Access control model
- [W28] · Get-PhysicalDisk Storage cmdlet
- [W29] · Get-NetIPConfiguration
- [W31] · Event logging channel access

[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[H02]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-processor
[H23]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
[W01]: https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W28]: https://learn.microsoft.com/en-us/powershell/module/storage/get-physicaldisk
[W29]: https://learn.microsoft.com/en-us/powershell/module/nettcpip/get-netipconfiguration
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
