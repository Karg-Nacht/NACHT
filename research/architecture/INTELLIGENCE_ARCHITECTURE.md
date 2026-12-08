# Intelligence Architecture · предложение для 0.3.0

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-INTELLIGENCE-ARCHITECTURE | architecture | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Intelligence Architecture · предложение для 0.3.0 |

## Overview

Целевой срез — Windows-first расширение NACHT 0.2.0 на Go. Сбор выполняется в пользовательском режиме через документированные адаптеры. Основную работу выполняют существующие Registry и Scan Engine, поверх которых появляются field coverage и привязка свидетельств.

## Technical Details

| Слой | Контракт и ответственность |
|---|---|
| Discovery / providers | `core.Registry` и probe/collect. Открывать минимальные права и хранить underlying family, scope, status, timeout. Коллекторы, выбранные конфигурацией, используют существующую селекцию и fallback. |
| Нормализация | Локальные Windows adapters для field key/identity, unit, source time, observation time, quality/status и provenance. Раздельные процесс, файл, service и volume identities. [W22] [S12] [H22] |
| Check context | Текущие `scan.Request/Input` и `scan.Check`, bounded memoization по scope/epoch. Snapshot читается один раз на заданный logical window. |
| Evidence и coverage | Слой рядом с Windows `internal/app` использует `scan.Evidence/Finding/Result` и явное различие количества checked/observed/applicable. Публичный default JSON сохраняется. |
| Правила и корреляция | `internal/security.Evaluate` и спроектированные звенья с bounded history. Различать severity и confidence. Схема декларативных данных отдельная, с версией, validation, size limits и tests. [D01] [D19] |
| Reports и UI | `App.ScanAndStore` применяет `report.Clean` до history persistence. Расширения отчёта — opt-in либо версия схемы. Существующий TUI использует текущие каналы progress/cancel и отображает причины в detail view. |

## Data Sources

Локальные capabilities и источник на поле, явный event/schema version и browser-free local baseline. Временное окно и entity идут с evidence. [W08] [W22] [D14]

## APIs

Точки интеграции и тесты описаны в [Agent Handoff](../01_AGENT_HANDOFF.md). Документация Markdown — справочный слой. Предлагаемые правила только typed records с whitelisted schema operations.

## Permissions

Операции read-only во всех слоях Windows. Никаких новых обязательных сервисов, vendor tools, сторонних драйверов или egress. Текущая конфигурация политики, platform boundary и Linux 0.1.1 freeze обязательны.

## Alternative Methods

Provider fallback при совместимом value contract. Если новый API недоступен, текущие сборщики сохраняют проверяемые значения. Исторический сигнал помещается отдельным evidence, с причинами недоступности direct field.

## Limitations

Асинхронный Go context и native cancel могут не совпасть, нужен bounded concurrency. Field-level ошибки и время ограничены scope. Ретенция evidence, local baseline и redaction подлежат отдельному решению до P2.

## Reliability

Использовать версионные schema/record changes, provenance IDs, atomic save для state и явный cutoff на сбоях. Сопоставление event-time через wall-clock uncertainty. [D14] [D27]

## False Positives

Правила, active posture и оздоровительные checks используют expected scope, confidence и отрицательный корпус. Отказ от доверия в противоречивом эпизоде оценивается как корректно ограниченное поведение.

## NACHT Integration

Предлагаемый порядок. Сначала instrument existing adapters и coverage, затем native data на тех же входах, потом bounded correlation. Правила из Markdown не создаются и не выполняются приложением.

## Testing Strategy

Regression CLI/profile/history/TUI/Linux packages; staged rollback; fixtures для ACL/timeout/совпадений; resource budgets freeze перед включением нового default. См. [валидацию](../testing/VALIDATION.md).

## Предлагаемые проверки

Покрытие полей, per-entity identity, native event history и security posture работают через существующие профили и boundaries.

## Предлагаемые алгоритмы

Версионированный слой нормализации, источников, ограниченного окна и объяснимого результата.

## Связанные документы

[Roadmap 0.3.0](ROADMAP_030.md) · [Algorithm Research](../algorithms/ALGORITHM_RESEARCH.md) · [Agent Handoff](../01_AGENT_HANDOFF.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D14] · NIST SP 800-86 digital forensics guide
- [D19] · Sigma rule specification
- [D27] · NIST SP 800-92 log management
- [H22] · Disk extents IOCTL
- [S12] · FILE_ID_INFO
- [W08] · EvtQuery
- [W22] · GetProcessTimes

[D01]: https://attack.mitre.org/detectionstrategies/
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
