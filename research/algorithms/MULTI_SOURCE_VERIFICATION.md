# Multi-Source Verification

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-MULTI-SOURCE-VERIFICATION | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Multi-Source Verification |

## Overview

Сверка измерений одного поля по источникам с одинаковой семантикой.

## Technical Details

Для чисел условие согласия |a − b| ≤ max(ε_abs, ε_rel · max(|a|, |b|)), при пересечении интервалов и совпадении сущности/scope. Для булевых и enum — точное сравнение. Размер допусков задаёт контракт конкретной метрики.

**Выход.** Одна группа наблюдений с `confirmed`, `single_source`, `conflict` или `insufficient` и причинами. Для >2 семейств проверять диапазон всей группы, а не только пары к выбранному медианному значению.

**Псевдокод.**

```text
keys = group_by_semantic_key(observations)
for window in keys:
    reps = collapse_shared_providers(valid_and_aligned(window))
    report(compare_all(reps), exclusion_reasons(window))
```

**Сложность и память.** O(n log n) с сортировкой по окну; O(n) для одного готового интервала. Память O(n) или O(active keys) при потоковом окне.

## Data Sources

Наблюдения с capability, entity, source family, interval, unit, scope, status, value. Нужно одно перекрывающееся окно с ≥2 независимыми доступными семействами для `confirmed`.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Не применять к DXGI process budget и GPU device VRAM или к historical event и live state. Числовые tolerances требуют стендовой калибровки. [H08] [W26]

**Пропуски и противоречия.** Если остался ровно один источник, `single_source`. Эквивалентные wrappers сворачивать по underlying family. Противоречия и несовпадающий scope сохраняются как причины, а не решаются голосованием.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Не применять к DXGI process budget и GPU device VRAM или к historical event и live state. Числовые tolerances требуют стендовой калибровки. [H08] [W26]

## NACHT Integration

`internal/core.Sample` и provider observations, нормализация в Windows adapter перед использованием `internal/scan`. Существующий selector не меняет смысл приоритета. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Одновременные 50 и 51 при допуске 2 сходятся. 50 и 90 дают конфликт. Native 50 и wrapper 50 дают один источник. 50 до сна и 51 после сна не образуют пару.

**Метрики и приёмка.** Доля проверок с двумя независимыми источниками, conflict rate, 0 ложных confirmed для wrapper-only и несовместимых единиц.

## Предлагаемые проверки

Сверка измерений одного поля по источникам с одинаковой семантикой.

## Предлагаемые алгоритмы

Для чисел условие согласия |a − b| ≤ max(ε_abs, ε_rel · max(|a|, |b|)), при пересечении интервалов и совпадении сущности/scope. Для булевых и enum — точное сравнение. Размер допусков задаёт контракт конкретной метрики.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [W26] · Windows per-counter data collection

[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
