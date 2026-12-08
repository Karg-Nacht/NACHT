# Temporal Anomaly Detection

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-TEMPORAL-ANOMALY | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Temporal Anomaly Detection |

## Overview

Поиск устойчивого отклонения на сопоставимых интервалах.

## Technical Details

Базовый robust residual z = 0.67449·(x−median)/MAD. При MAD≈0 использовать физический допуск δ. EWMA m_t = α x_t + (1−α)m_{t−1}; если статистическая модель не подтверждена, EWMA только описательная. [G11] [G12]

**Выход.** Отклонение, тип критерия, длительность, reference points, raw residual и availability. Warm-up явно.

**Псевдокод.**

```text
baseline = select_compatible_history(mode, epoch, unit)
if sample_coverage_insufficient: abstain()
else emit_after_k_consecutive(residual(sample, baseline), threshold)
```

**Сложность и память.** O(N log N) для пересчёта robust baseline простым способом, O(1) update EWMA. Память O(N) для окрестности контекста.

## Data Sources

Метрика, epoch, mode, period, N окон; прототип min 15 baseline windows и 3 валидных окна подряд для сигнала, с калибровкой по профилю.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Неприменим при малом N, oversampling autocorrelation, сдвинутом режиме, пропусках, изменении sampling period или смешении счётчиков. [G11] [G12]

**Пропуски и противоречия.** Gap разрывает цепочку, counters reset открывает epoch, conflicted inputs исключаются с причины и не заполняются предыдущим измерением.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Неприменим при малом N, oversampling autocorrelation, сдвинутом режиме, пропусках, изменении sampling period или смешении счётчиков. [G11] [G12]

## NACHT Integration

`internal/app/scans_windows.go` performance observe, имеющиеся snapshots и отдельное ограниченное локальное хранение после проверки privacy. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Baseline [10,10,…], δ=2. 20 один раз не даёт устойчивый сигнал. [20,21,22] даёт сигнал. [20,missing,20] не даёт. После sleep новый warm-up.

**Метрики и приёмка.** FP на host-day, delay, abstain rate. Гейты: 0 выводов при short history и после gap; пороги принимаются на holdout по режимам.

## Предлагаемые проверки

Поиск устойчивого отклонения на сопоставимых интервалах.

## Предлагаемые алгоритмы

Базовый robust residual z = 0.67449·(x−median)/MAD. При MAD≈0 использовать физический допуск δ. EWMA m_t = α x_t + (1−α)m_{t−1}; если статистическая модель не подтверждена, EWMA только описательная. [G11] [G12]

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale

[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
