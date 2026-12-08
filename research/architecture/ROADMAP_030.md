# Дорожная карта NACHT 0.3.0

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-ROADMAP-030 | architecture | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Дорожная карта NACHT 0.3.0 |

## Overview

Предложение для архитектора. Начать с гейтов совместимости и измеримости. New collectors добавляются лишь после проверки в заявленном Windows scope. Архитектуру и этапы согласовать по результатам практических экспериментов.

## Technical Details

| Этап | Содержание | Гейт |
|---|---|---|
| 0 · Baseline | NACHT-R-006, утверждение новых типов причин и evidence, фиксация абсолютных бюджетов и минимальных сборок | Сохранены 23 IDs, семь профилей и default JSON, зафиксирован хостовый baseline. |
| 1 · P0 | NACHT-R-001…005: качество status/cancel, Event Log, process/file identity и trust | Равная семантика fallback, no false join, scopes/Ctrl+C и read-only регрессии. |
| 2 · P1 Windows | NACHT-R-007…019: SCM, задачи, hardware/topology, NVMe/FS, WUA/health, MSI/MSIX, posture и батарея | Для каждой проверки есть один повторяемый verified Windows сценарий и negative/denied fixtures, есть p95 и real coverage. |
| 3 · P2 после базовых входов | NACHT-R-020…025: Correlation, Confidence, trends, root cause, local reputation, vendor sensors | Необязательные source routes, gated history, ясно измеренное поведение на false positives. |
| 4 · Эксперимент / будущий релиз | NACHT-R-026…028: bounded artifact import, Arm64/vendor CPU/SATA и rule import | Отдельные решения по runtime, лицензии, максимальному масштабу и appliance coverage. |

## Data Sources

Тестовые хосты Windows 11 standard/elevated в лаборатории; parity Windows 0.2.0; отдельная Linux 0.1.1 freeze. [W01]

## APIs

Точки подключения перечислены в [архитектуре](INTELLIGENCE_ARCHITECTURE.md), интерфейсы источников — в [матрице](../05_PROVIDER_MATRIX.md).

## Permissions

При запуске продукт использует существующую архитектуру прав. Advanced opt-in checks и дополнительные данные требуют scope, применимый к конкретному профилю.

## Alternative Methods

Если компонент P1 не проходит gate, сохранить baseline collector и причину в roadmap gaps. Допустить поэтапный релиз P0 и подтверждённых P1.

## Limitations

Нет wall-clock плана до измерений. P2/P3 — кандидаты будущих релизов. P0/P1 разбиваются по существующим профилям и потребности данных.

## Reliability

Каждый этап оставляет replayable fixtures, source/permission matrix, версии и измерение регрессий. Release evidence хранится без личных метаданных.

## False Positives

Сравнивать реальные действительные поля при неизменном scope, проверять ложные match и отказные сценарии до default.

## NACHT Integration

Перед выпуском пройти CLI, scan/history/report и TUI. Linux stack и ранее выпущенные artifacts остаются за Windows changes boundary.

## Testing Strategy

Windows 11 x64 smoke, standard/elevated matrix, golden contracts, failure/cancellation, redaction и latency/cost gates. Проверить перенос профилей и config migration.

## Предлагаемые проверки

Первый инженерный срез — общий scope/reasons, native Event Log и надежные идентификаторы.

## Предлагаемые алгоритмы

Расширять сбор по данным проверенных budget/counter semantics, затем корреляцию, thresholds и исторические модели.

## Связанные документы

[Реестр задач](../03_IMPLEMENTATION_BACKLOG.md) · [Открытые вопросы](RESEARCH_GAPS.md) · [Executive Report](../02_EXECUTIVE_REPORT.md)

## References

- [W01] · Windows 11 release information

[W01]: https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information
