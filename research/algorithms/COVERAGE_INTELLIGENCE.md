# Coverage Intelligence

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-COVERAGE-INTELLIGENCE | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Coverage Intelligence |

## Overview

Измерение реального наблюдаемого покрытия.

## Technical Details

Coverage = observed / applicable. Если applicability unknown — отдельный U, report uncertainty range [O/(A+U), O/A] когда denominators положительны. Для unknown outcomes сохранять state и count; known N/A исключается только с подтверждённой причиной.

**Выход.** Observed, partial, denied, unsupported, absent device, unseen source, stale, timeout и unknown applicability по полям и объектам. Отдельно выбранный provider path.

**Псевдокод.**

```text
expected = freeze_profile_expected_scope()
for fact in expected: classify(preflight, observed_fact, result_codes)
return per_reason_counts_and_ratios()
```

**Сложность и память.** O(F + R), где F факты, R ответы. Память O(F) идентичностей и O(reason types) summary.

## Data Sources

Expected target facts с identity/scope/time, результаты коллекции per target и причина; текущий scan плюс агрегаты одинаковых сопоставимых профилей.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Доля становится несопоставимой при изменении eligibility или профиля. Учитывать privilege и build. ACL и поддержка возможны на уровне объекта. [W21] [W31]

**Пропуски и противоречия.** Absent device требует inventory evidence. Ошибка канала и пустое окно различаются. Открытый scope означает неизвестное число скрытых объектов и измеряется маркированной нижней границей или отдельным unknown.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Доля становится несопоставимой при изменении eligibility или профиля. Учитывать privilege и build. ACL и поддержка возможны на уровне объекта. [W21] [W31]

## NACHT Integration

`internal/core.Assessment`, `internal/scan.Result`, `scanProviders` и additive diagnostics view. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** O=4, A=5, U=1 → [4/6,4/5]. Denied eligible source не повышает O. Undetermined extra scope уходит в U. A=0 → N/A для O/A.

**Метрики и приёмка.** 100% missing outcomes имеют причину, 0 повышений coverage при удалении attempted fact, counter invariants 0≤O≤A.

## Предлагаемые проверки

Измерение реального наблюдаемого покрытия.

## Предлагаемые алгоритмы

Coverage = observed / applicable. Если applicability unknown — отдельный U, report uncertainty range [O/(A+U), O/A] когда denominators положительны. Для unknown outcomes сохранять state и count; known N/A исключается только с подтверждённой причиной.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [W21] · Access control model
- [W31] · Event logging channel access

[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
