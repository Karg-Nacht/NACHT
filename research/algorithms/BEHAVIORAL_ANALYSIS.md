# Behavioral Analysis

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-BEHAVIORAL-ANALYSIS | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Behavioral Analysis |

## Overview

Объяснимые цепочки наблюдаемого поведения без активных действий.

## Technical Details

Конечный автомат на наблюдаемых состояниях. Срабатывание при выполнении обязательных последовательных переходов в W по стабильному entity. Состояние `indeterminate` при неизвестном переходе, когда его отсутствие зависит от coverage.

**Выход.** Эпизод, переходы и identifiers supporting records, optional context и denied sources. Match относится к правилам, а не к семейству угроз.

**Псевдокод.**

```text
for obs in stabilized_stream:
    advance_matching_automata_for_entity(obs)
    expire_windows_and_emit_outcomes()
```

**Сложность и память.** O(n·r + e) worst case для n событий, r релевантных правил, e matches. Память O(active states + B), capped per entity.

## Data Sources

События процессов, файлов, сети и настроек с provenance, rule version, scoped baseline и удержание ≥ W правила. [D01] [D12] [D20]

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Повседневные обновления и инсталляторы могут повторять видимую последовательность. Pattern match без дополнительного контекста — наблюдение.

**Пропуски и противоречия.** Отключенный источник ломает обязательный переход. При timestamp overlap признавать partial order, не додумывать направление.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Повседневные обновления и инсталляторы могут повторять видимую последовательность. Pattern match без дополнительного контекста — наблюдение.

## NACHT Integration

`internal/security` поверх проверенных `scan` observations и normalized provenance. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Синтетика task-change → known process без подтверждения trust выдаёт observation. Duplicate events не ускоряют переход. Источник из другого окна не подходит.

**Метрики и приёмка.** Precision для каждого правила, event drop resilience, предел active states и FP на host-day.

## Предлагаемые проверки

Объяснимые цепочки наблюдаемого поведения без активных действий.

## Предлагаемые алгоритмы

Конечный автомат на наблюдаемых состояниях. Срабатывание при выполнении обязательных последовательных переходов в W по стабильному entity. Состояние `indeterminate` при неизвестном переходе, когда его отсутствие зависит от coverage.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D12] · Sysinternals Sysmon
- [D20] · Sigma correlation specification

[D01]: https://attack.mitre.org/detectionstrategies/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D20]: https://sigmahq.io/sigma-specification/specification/sigma-correlation-rules-specification.html
