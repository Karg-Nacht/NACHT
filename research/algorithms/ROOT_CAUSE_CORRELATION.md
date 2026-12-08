# Root Cause Correlation

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-ROOT-CAUSE-CORRELATION | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Root Cause Correlation |

## Overview

Ранжирование диагностических гипотез по совпадению сущности, времени и контекста.

## Technical Details

Для каждой гипотезы вектор из applicable, prerequisites met, independent corroboration, temporal ordering и contradictions. Сортировать сначала по выполнению обязательных предикатов, затем по независимым подтверждениям, с отдельным списком contradictions.

**Выход.** Отсортированные гипотезы с тем, какими observations поддерживаются или опровергаются. Результат может быть «объяснение не установлено».

**Псевдокод.**

```text
for hypothesis in hypotheses_for(symptom):
    attach_entity_and_time_evidence(hypothesis)
    record_prerequisites_support_and_contradictions(hypothesis)
return stable_rank(hypotheses)
```

**Сложность и память.** O(h·e + h log h) при bounded e на гипотезу. Память O(e·h) в отчёте с cap; хранить IDs вместо копирования payloads.

## Data Sources

Симптомы и события с readiness, entity graph, known limits, temporal windows, независимые источники и список конкурирующих гипотез.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Корреляция допускает confounders, например обновление одновременно запускает нагрузку и несколько событий. Проверять causal claims отдельным стендом. [D14] [G05]

**Пропуски и противоречия.** Без временного порядка или точной принадлежности связь `possible`. Противоречие ключевому условию отводит гипотезу. Единственный перезапуск не определяет причину. [G05]

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Корреляция допускает confounders, например обновление одновременно запускает нагрузку и несколько событий. Проверять causal claims отдельным стендом. [D14] [G05]

## NACHT Integration

`internal/app` и `scan.Result` как часть диагностики, выделить повторно используемый timeline без модификации core. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** WHEA на другом device не подтверждает сбой диска. Два pre-crash события на том же device усиливают кандидата. Event 41 без иных данных → unknown cause.

**Метрики и приёмка.** Top-k recall на независимых сценариях, 0 выводов guaranteed cause, recall доступного контрдоказательства.

## Предлагаемые проверки

Ранжирование диагностических гипотез по совпадению сущности, времени и контекста.

## Предлагаемые алгоритмы

Для каждой гипотезы вектор из applicable, prerequisites met, independent corroboration, temporal ordering и contradictions. Сортировать сначала по выполнению обязательных предикатов, затем по независимым подтверждениям, с отдельным списком contradictions.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [D14] · NIST SP 800-86 digital forensics guide
- [G05] · Advanced troubleshooting for Event ID 41

[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
