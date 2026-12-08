# Confidence Assessment

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-CONFIDENCE-ASSESSMENT | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Confidence Assessment |

## Overview

Объяснимая уверенность в конкретном утверждении.

## Technical Details

Детерминированная решётка состояний. `insufficient` при missing required. `conflicting` при material conflict. `supported` при всех predicates и корректной direct observation. `confirmed` только при двух independently admissible groups, когда правило требует corroboration. Статистическое качество правил оценивать по размеченному корпусу. [G13]

**Выход.** Уровень, список выполненных/пропущенных условий, контрсвидетельства, scope и состояние покрытия. Уровень не выражает вероятность угрозы.

**Псевдокод.**

```text
evidence = validate_sources_inputs(rule, observations)
return evaluate_ordered_predicates(rule, evidence, coverage)
```

**Сложность и память.** O(r + n) после индексации r predicates и n observations. O(n + r) память для explanations.

## Data Sources

Rule version, обязательные evidence predicates, независимые source families, identity, freshness, coverage и конфликты. Окно определяется утверждением.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Не использовать уровни для ранжирования внешней угрозы без проверки калибровки; provenance доверенного поставщика относится к этому свидетельству. [D14]

**Пропуски и противоречия.** При scope conflict доказательства не суммировать. Снижение freshness переводит поддерживающий вход в unknown. Duplicate source не меняет уровень.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Не использовать уровни для ранжирования внешней угрозы без проверки калибровки; provenance доверенного поставщика относится к этому свидетельству. [D14]

## NACHT Integration

`internal/security`, типы `scan` и output после redaction. Оставить прежнюю rule severity и confidence независимыми. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Две копии одного события не дают confirmed. Direct evidence с disabled telemetry unrelated сохранил scoped supported. Contradictory matching row выдаёт conflicting.

**Метрики и приёмка.** Monotonic duplicate invariance, 0 confirmed при missing required, review agreement и precision с интервалом на tagged fixtures. [G13]

## Предлагаемые проверки

Объяснимая уверенность в конкретном утверждении.

## Предлагаемые алгоритмы

Детерминированная решётка состояний. `insufficient` при missing required. `conflicting` при material conflict. `supported` при всех predicates и корректной direct observation. `confirmed` только при двух independently admissible groups, когда правило требует corroboration. Статистическое качество правил оценивать по размеченному корпусу. [G13]

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [D14] · NIST SP 800-86 digital forensics guide
- [G13] · NIST Engineering Statistics Handbook proportions

[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[G13]: https://www.itl.nist.gov/div898/handbook/prc/section2/prc241.htm
