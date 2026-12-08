# Baseline Learning

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-BASELINE-LEARNING | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Baseline Learning |

## Overview

Локальный baseline с фиксируемой версией происхождения.

## Technical Details

Кольцевой буфер B, median, MAD и число валидных. Обновлять baseline только из валидных окон при согласованном режиме, разделять обучение и holdout по времени. [G12]

**Выход.** Версионированный baseline с epoch, context, effective count, observed dates, median, MAD, пропусками и `warming_up` или `ready`.

**Псевдокод.**

```text
key = select_epoch_and_mode(sample)
if clean_and_eligible(sample): push_bounded(key, sample)
return summary_or_warmup(key, valid_fraction)
```

**Сложность и память.** O(1) вставка, O(B log B) пересчёт в конце окна, O(K·B) память для лимитированных K strata.

## Data Sources

Агрегаты по entity+metric, build, driver/software epoch, power/session/workload mode. Для первой версии ≥15 валидных окон на страту как гипотеза.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Малая и смещённая история с текущими проблемами не задаёт норму. Конфигурации на разных хостах не объединять без дизайна transfer. [G12]

**Пропуски и противоречия.** При смене build или источника открыть новый epoch. При конфликте измерение отдельно пригодно для отчёта, но отклоняется из обучающей истории.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Малая и смещённая история с текущими проблемами не задаёт норму. Конфигурации на разных хостах не объединять без дизайна transfer. [G12]

## NACHT Integration

`internal/scan`/`internal/report`, отдельная версионированная Windows history при утверждении. Существующую миграцию config и retention сохранить. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Build A: 15 окон доступны. Build B: 1 окно → warm-up. 15 точек, половина unknown → warm-up. Один выброс в стабильной истории не меняет медиану.

**Метрики и приёмка.** Coverage valid windows, drift rate, train/holdout leakage = 0, cap memory в adversarial-cardinality fixture.

## Предлагаемые проверки

Локальный baseline с фиксируемой версией происхождения.

## Предлагаемые алгоритмы

Кольцевой буфер B, median, MAD и число валидных. Обновлять baseline только из валидных окон при согласованном режиме, разделять обучение и holdout по времени. [G12]

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [G12] · NIST Engineering Statistics Handbook measures of scale

[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
