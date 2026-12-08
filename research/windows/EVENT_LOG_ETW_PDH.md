# Windows Event Log, ETW и PDH

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-EVENT-LOG-ETW-PDH | windows | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Windows Event Log, ETW и PDH |

## Overview

Event Log предназначен для событий и ретенции, ETW — для трассировки, PDH — для числового sampling. Семантика недоступности у каждого источника зависит от текущего контекста. [W08] [W10] [W11] [W31]

## Technical Details

Event Log. Структурированный XML извлекается даже при недостающем render сообщения, если доступна запись. Нормализуются ProviderName/GUID, channel, Event ID, Version, RecordId и XML поля. Ключ копии включает источник и контекст эпохи журнала. [W08] [W09] [W31]

ETW. Анализировать заранее доступный ETL, фиксируя providers, потери, карту схемы и интервалы. Проектирование live session отложить до отдельного решения по нагрузке и правам. [W10]

PDH. Использовать английский путь там, где API гарантирует такой ввод, и отдельно разрешать wildcard instances. Валидировать status каждой выборки и требования counter type. [W11] [W26]

## Data Sources

System/Application, целевые Operational channels и выбранный EVTX, доверенный ETL, PDH namespaces без обязательных внешних компонентов. [W08] [W10] [W31]

## APIs

`EvtQuery/EvtNext/EvtRender`, `EvtClose`, `PdhAddEnglishCounterW`, `PdhCollectQueryData`, `PdhGetFormattedCounterValue`. `EvtQuery` handle используется потоком, на котором он создан. [W08] [W09] [W11] [W26]

## Permissions

Доступы канала и counter ACL проверять независимо. ETW provider и ранее сохранённый файл имеют собственные permissions. [W10] [W21] [W31]

## Alternative Methods

`wevtutil qe` для того же scope как совместимый путь. Get-WinEvent как лабораторная сверка. Если rate-counter отсутствует, сохранить альтернативный первичный snapshot с единицами и интервалом. [W08] [W26]

## Limitations

Ротация и сброс RecordID, missing event message resource, локализация instance, пустой начальный sample и различия в состоянии disabled и denied. [W08] [W09] [W11] [W26] [W31]

## Reliability

Дедуплицировать копии события. Отказ ветви XPath/канала сохранять per-channel. Нужна проверка event-time и observation-time, особенно во время смены часов.

## False Positives

Установка драйвера, одиночный TDR, Kernel-Power 41 и startup event после обслуживания дают контекст. При ограниченном окне не увеличивать severity. [G05] [G14]

## NACHT Integration

Подменить существующее чтение Event Log на native adapter с прежними limit и scopes в совместимом режиме. PDH подключить по группам counters через registry и shared batch.

## Testing Strategy

Проверить фильтр и сортировку на одинаковом EVTX, EN/RU PDH, missing resources, counter resets, denied и wrapped log. Сверить число событий на фиксированном интервале.

## Предлагаемые проверки

Native System/Application и per-channel coverage с прежним fallback.

## Предлагаемые алгоритмы

Ограничивать селекцию provider/ID/time и сохранять реальное доступное окно канала.

## Связанные документы

[Архитектура Windows](WINDOWS_ARCHITECTURE.md) · [Верификация](../testing/VALIDATION.md)

## References

- [G05] · Advanced troubleshooting for Event ID 41
- [G14] · WDDM Timeout Detection and Recovery
- [W08] · EvtQuery
- [W09] · EvtRender
- [W10] · About Event Tracing
- [W11] · PdhAddEnglishCounterW
- [W21] · Access control model
- [W26] · Windows per-counter data collection
- [W31] · Event logging channel access

[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G14]: https://learn.microsoft.com/en-us/windows-hardware/drivers/display/timeout-detection-and-recovery
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W10]: https://learn.microsoft.com/en-us/windows/win32/etw/about-event-tracing
[W11]: https://learn.microsoft.com/en-us/windows/win32/api/pdh/nf-pdh-pdhaddenglishcounterw
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
