# NACHT Research Initiative · Deep Knowledge Foundation

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-INDEX | research | 2026-12-05 | DOCUMENTED · VERIFIED · PROPOSED · UNVERIFIED | Индекс базы знаний и архитектурной передачи |

Локальная диагностическая база для Windows-first NACHT 0.3.0 и дальнейших релизов. Baseline исходников — Windows 0.2.0, Linux 0.1.1. Источники и проекты реализации читаются независимо. Базовые статусы и условия возобновления описаны в [Research State](RESEARCH_STATE.md).

## Маршруты

| Задача | Документы |
|---|---|
| Архитектор или новый агент | [Agent Handoff](01_AGENT_HANDOFF.md) · [Executive Report](02_EXECUTIVE_REPORT.md) · [Architecture Proposal](architecture/INTELLIGENCE_ARCHITECTURE.md) |
| Реализация конкретной проверки | [Implementation Backlog](03_IMPLEMENTATION_BACKLOG.md) · [Coverage Matrix](04_COVERAGE_MATRIX.md) · [Provider Matrix](05_PROVIDER_MATRIX.md) |
| Проверка источника или гипотезы | [Source Registry](06_SOURCE_REGISTRY.md) · [Верификация](testing/VALIDATION.md) · [Открытые вопросы](architecture/RESEARCH_GAPS.md) |
| Планирование релиза | [Roadmap NACHT 0.3.0](architecture/ROADMAP_030.md) · [Research State](RESEARCH_STATE.md) |

## Тематические документы

| Область | Основной документ | Детализация |
|---|---|---|
| Windows | [Архитектура Windows](windows/WINDOWS_ARCHITECTURE.md) | [Event Log, ETW и PDH](windows/EVENT_LOG_ETW_PDH.md) · [SCM, задачи и WMI](windows/SCM_TASKS_WMI.md) |
| Оборудование | [Аппаратная диагностика](hardware/HARDWARE_RESEARCH.md) | [CPU, GPU и сенсоры](hardware/CPU_GPU_SENSORS.md) · [Storage и NVMe](hardware/STORAGE_NVME.md) |
| ПО | [Программная экосистема](software/SOFTWARE_ECOSYSTEM.md) | [Authenticode и PE](software/AUTHENTICODE_PE.md) |
| Защита | [Защитная телеметрия](security/DEFENSIVE_SECURITY.md) · [Классификация поведения](security/MALWARE_BEHAVIOR.md) | [Технологии обнаружения](security/DETECTION_TECHNOLOGIES.md) · [Ложные срабатывания](security/FALSE_POSITIVES.md) |
| Форензика | [Digital Forensics](forensics/DIGITAL_FORENSICS.md) | [Верификация](testing/VALIDATION.md) |
| Здоровье системы | [System Health](diagnostics/SYSTEM_HEALTH.md) | [План Windows 0.3.0](architecture/ROADMAP_030.md) |
| Алгоритмы | [Algorithm Research](algorithms/ALGORITHM_RESEARCH.md) | Индивидуальные спецификации открываются из каталога, с требованиями к данным и приёмке. |

## Объём на 2026-12-05

39 документов, 128 внешних источников, 22 технологические области, 28 предложений, 22 позиций с новыми или расширенными проверками, 27 линий провайдеров (22 новые или существенно расширяемые) и 12 алгоритмических спецификаций. Эти числа относятся к исследованию и проектам. Полевые подтверждения имеют ограниченный scope. [Статистика и границы](02_EXECUTIVE_REPORT.md#3-research-statistics) · [Полевые пробы](testing/VALIDATION.md)

Тематические файлы и матрицы имеют стабильные ID. При уточнении API обновить source registry и исследовательское состояние. Менять статус на VERIFIED только вместе с описанием метода и границ опыта. [Правила статусов](RESEARCH_STATE.md)
