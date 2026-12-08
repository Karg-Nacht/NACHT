# Defensive Security Detection

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-DEFENSIVE-DETECTION | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Defensive Security Detection |

## Overview

Защитные выводы с scope и прозрачным уровнем уверенности.

## Technical Details

Правило с `required`, `supporting`, `contradicts` и scope qualifications. Использовать трёхзначную логику known true, known false, unknown. Открыть finding при выполненных required, проверенной identity и нужном corroboration. Сформулировать тип наблюдаемого поведения.

**Выход.** Rule ID и version, expected scope, finding/observation/abstain и независимые evidence. ATT&CK label только как классификация поведения. [D01]

**Псевдокод.**

```text
require_coverage(rule)
match = evaluate_predicates(rule, evidence_index)
return report_match_abstain_or_conflict(match, reasons, evidence_ids)
```

**Сложность и память.** O(r·p + e) с индексом и bounded windows, где p – число predicates, e – объём совпадений. Память O(n + active_window).

## Data Sources

Версионированные predicates, security/audit readings, file/process identity и telem availability. Для state checks достаточно current poll, для корреляции заявленное окно W. [D01] [D12] [D13] [D19]

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Правило зависит от telemetry configuration/runtime и слепых зон. Штатные software deployment и пассивный Defender — обязательные benign случаи. [D12] [D26]

**Пропуски и противоречия.** Если журнал не виден, вернуть abstain для зависимого входа. Противоречие между app identity и snapshot удерживает статус observation/explanation.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Правило зависит от telemetry configuration/runtime и слепых зон. Штатные software deployment и пассивный Defender — обязательные benign случаи. [D12] [D26]

## NACHT Integration

`internal/security`, Windows scan profiles, report/redaction. Внешние правила только с validated schema и симуляцией на fixtures. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Unsigned benign без иных input → observation. Недоступный Security Event Log → abstain. Vendor confirmed event + эквивалентный scoped observation → finding по выбранной rule.

**Метрики и приёмка.** 0 unsupported coverage treated as pass, minimum precision на утверждённом benign holdout задаётся до включения. Recall ограничен сценариями с необходимым coverage.

## Предлагаемые проверки

Защитные выводы с scope и прозрачным уровнем уверенности.

## Предлагаемые алгоритмы

Правило с `required`, `supporting`, `contradicts` и scope qualifications. Использовать трёхзначную логику known true, known false, unknown. Открыть finding при выполненных required, проверенной identity и нужном corroboration. Сформулировать тип наблюдаемого поведения.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D19] · Sigma rule specification
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus

[D01]: https://attack.mitre.org/detectionstrategies/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
