# System Health Analysis

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-SYSTEM-HEALTH-ANALYSIS | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | System Health Analysis |

## Overview

Диагностика конкретного симптома и объяснение полноты.

## Technical Details

Проверки как функции над наборами фактов. Собирать counts per `(provider, id, entity, epoch)` и сопоставлять повтор с event window. Выход health-known / warning / unknown per subsystem, исходы с полными prerequisite reasons.

**Выход.** Класс симптома, первые/последние события, count independent episodes, conflicting/recovery records и следы покрытия.

**Псевдокод.**

```text
events = normalize_and_dedup(history)
for health_check in enabled_checks:
    evaluate_preconditions_then_severity(health_check, events, samples)
```

**Сложность и память.** O(n log n + n·c) worst case, bounded seen keys и history O(n). Common indexes уменьшают повторные проходы.

## Data Sources

SCM, WER, WUA, commit, ETL/EVTX метаданные, файловые и драйверные evidence. Одно окно для состояния и сравнимые окна для повторяемости. [W30] [G04] [G06] [G07]

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Корректность требует identity/clock continuity и не покрывает все виды деградации. System busy, short CPU bursts — штатные варианты. [G05] [G11]

**Пропуски и противоречия.** Скан DISM без прав остаётся unknown, stale CBS только контекст. Состояние WUA «успешная повторная попытка» не отменяет факта предыдущего сбоя. [G01] [G06]

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Корректность требует identity/clock continuity и не покрывает все виды деградации. System busy, short CPU bursts — штатные варианты. [G05] [G11]

## NACHT Integration

`internal/app/scans_windows.go`, `internal/app/inventory_windows.go`, `internal/scan` и нынешнее history storage. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Update U fail→success имеет resolved history. Manual stopped service не finding. Commit ratio 0/0 → unknown. WER duplication counts один эпизод.

**Метрики и приёмка.** 0 false healthy при required missing, WUA sequence fidelity, p95 на лимитированном наборе.

## Предлагаемые проверки

Диагностика конкретного симптома и объяснение полноты.

## Предлагаемые алгоритмы

Проверки как функции над наборами фактов. Собирать counts per `(provider, id, entity, epoch)` и сопоставлять повтор с event window. Выход health-known / warning / unknown per subsystem, исходы с полными prerequisite reasons.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [G01] · DISM Repair a Windows Image
- [G04] · Windows Hardware Error Architecture
- [G05] · Advanced troubleshooting for Event ID 41
- [G06] · WUA IUpdateSearcher QueryHistory
- [G07] · Windows Error Reporting
- [G11] · NIST Engineering Statistics Handbook EWMA
- [W30] · PERFORMANCE_INFORMATION

[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G07]: https://learn.microsoft.com/en-us/windows/win32/wer/windows-error-reporting
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
