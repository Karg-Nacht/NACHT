# Алгоритмы NACHT и границы применимости

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-ALGORITHM-RESEARCH | algorithms | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Алгоритмы NACHT и границы применимости |

## Overview

Каталог 12 проектных спецификаций. Каждый результат сохраняет используемые данные, охват, условия воздержания и синтетический сценарий. Статистические методы опираются на robust scale, EWMA и оценку долей в первичных источниках NIST. [G11] [G12] [G13]

## Technical Details

| Спецификация | Выход и основной gate |
|---|---|
| [Multi-Source Verification](MULTI_SOURCE_VERIFICATION.md) | Сверка измерений одного поля по источникам с одинаковой семантикой. |
| [Evidence Correlation](EVIDENCE_CORRELATION.md) | Связь событий, snapshots и артефактов в прозрачные эпизоды. |
| [Temporal Anomaly Detection](TEMPORAL_ANOMALY.md) | Поиск устойчивого отклонения на сопоставимых интервалах. |
| [Baseline Learning](BASELINE_LEARNING.md) | Локальный baseline с фиксируемой версией происхождения. |
| [Coverage Intelligence](COVERAGE_INTELLIGENCE.md) | Измерение реального наблюдаемого покрытия. |
| [Confidence Assessment](CONFIDENCE_ASSESSMENT.md) | Объяснимая уверенность в конкретном утверждении. |
| [Root Cause Correlation](ROOT_CAUSE_CORRELATION.md) | Ранжирование диагностических гипотез по совпадению сущности, времени и контекста. |
| [Software Reputation Engine](SOFTWARE_REPUTATION.md) | Локальная идентификация и доверие к файлу с явным источником. |
| [Hardware Health Analysis](HARDWARE_HEALTH.md) | Состояние измеримых компонентов и деградация по стабильному identity. |
| [Behavioral Analysis](BEHAVIORAL_ANALYSIS.md) | Объяснимые цепочки наблюдаемого поведения без активных действий. |
| [System Health Analysis](SYSTEM_HEALTH_ANALYSIS.md) | Диагностика конкретного симптома и объяснение полноты. |
| [Defensive Security Detection](DEFENSIVE_DETECTION.md) | Защитные выводы с scope и прозрачным уровнем уверенности. |

## Data Sources

Версионированные provider observations, timestamps с происхождением, stable identity, состояние ACL/coverage и набор версионированных правил. [W22] [D14] [D19]

## APIs

Чистые алгоритмы получают нормализованные inputs. Native parts остаются у Windows adapters. Источники и закреплённые версии рассмотрены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Использовать данные, доступные сервису и выбранному профилю. Отказ чтения остаётся значимым результатом.

## Alternative Methods

Статическая диагностическая проверка с объяснением prerequisites полезна, когда статистическая baseline или causal timeline пока не применимы.

## Limitations

Окна с отказами, out-of-order, changed process identity, policy mix и configuration drift требуют воздержания. Корреляция поддерживает или ослабляет гипотезу, не устанавливая причину. [D14] [G05]

## Reliability

Стабильный event/source identity, test fixtures and holdout раздельно. Метрики с размеченным знаменателем, uncertainty, sample size и версиями. [G13]

## False Positives

Обслуживание, IDE, package updates, reset counters, VM and VPN проверяются как штатные структуры. Оценивать частоту over host-day и знать видимый scope.

## NACHT Integration

Начать с Coverage, Multi-Source и Evidence join. Confidence использует эти результаты. Алгоритмы с историей используют gates окна, времени и наполнения.

## Testing Strategy

Fixtures и модель угроз ложной атрибуции находятся в каждом файле. В release gate отдельно проверить budget, incomplete inputs, compatibility и privacy.

## Предлагаемые проверки

Добавлять проверки по утверждённому scope и стабильной идентичности. Определить качество данных до сравнения coverage.

## Предлагаемые алгоритмы

Порядок инженерного proof — корректность входов, детерминированные joins, калибровка history, интерпретация.

## Связанные документы

[Профиль тестирования](../testing/VALIDATION.md) · [Интеграция](../architecture/INTELLIGENCE_ARCHITECTURE.md)

## References

- [D14] · NIST SP 800-86 digital forensics guide
- [D19] · Sigma rule specification
- [G05] · Advanced troubleshooting for Event ID 41
- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [G13] · NIST Engineering Statistics Handbook proportions
- [W22] · GetProcessTimes

[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[G13]: https://www.itl.nist.gov/div898/handbook/prc/section2/prc241.htm
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
