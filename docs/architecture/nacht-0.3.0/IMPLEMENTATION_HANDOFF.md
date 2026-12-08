# Передача реализации · NACHT 0.3.0

Цель первого будущего этапа — **R006, воспроизводимый Windows 0.2.0 baseline и защита контрактов**. Эта папка описывает архитектуру. Текущая рабочая копия без Git metadata, исходник Windows 0.2.0 и Linux 0.1.1. План включает elapsed perf и platform gates, которые предстоит измерить. [Master](00_MASTER_ARCHITECTURE.md) · [ADR](14_ARCHITECTURAL_DECISIONS.md)

## Прочитать перед работой

1. [Audit and system design](01_SYSTEM_DESIGN.md), затем [Roadmap](12_RELEASE_ROADMAP.md) и конкретный [Backlog ID](13_IMPLEMENTATION_BACKLOG.md).
2. [Research Index](../../../research/00_INDEX.md), [Research Handoff](../../../research/01_AGENT_HANDOFF.md), [Provider Matrix](../../../research/05_PROVIDER_MATRIX.md), [Source Registry](../../../research/06_SOURCE_REGISTRY.md). К конкретному ID открыть [исследовательскую задачу](../../../research/03_IMPLEMENTATION_BACKLOG.md) и зарегистрированные первоисточники. Проверить, к чему относится статус каждого факта.
3. [Compatibility](10_DATA_AND_COMPATIBILITY.md) и [Validation](11_TESTING_AND_VALIDATION.md) до разработки. Для R001/R004 затем открыть [Core](02_AUTONOMOUS_CORE_INTEGRATION.md), [Evidence](03_EVIDENCE_AND_IDENTITY.md), [Budgets](09_PERFORMANCE_AND_RELIABILITY.md).
4. Для Windows adapters сверить [Providers](04_PROVIDER_ARCHITECTURE.md), [Scan Engine](05_DIAGNOSTIC_ENGINE.md) и существующие функции в `internal/app`. Для R020 — [Security](06_SECURITY_INSPECTOR.md), [Algorithms](07_INTELLIGENCE_ALGORITHMS.md) и [TUI](08_TUI_UX_SPECIFICATION.md).

## Первый milestone

Взять [NACHT-R-006](13_IMPLEMENTATION_BACKLOG.md#nacht-r-006). Зафиксировать исходные check/profile IDs, SHA-256 дерева исходников и имеющихся portable baseline. Снять эталонные запросы и структурные результаты с отдельным state/config. Проверить аргументы, explicit include, custom scope, отмену, JSON/stdout/stderr, коды завершения, старые записи, review/rotation и миграцию конфигурации. Сделать парные измерения на Win11 x64 со стандартным токеном и отдельную проверку Linux 0.1.1. Матрица стендов, объём выборки и метрики производительности описаны в [11](11_TESTING_AND_VALIDATION.md). Для каждой незакрытой проверки записать способ воспроизведения.

## Порядок после фиксации baseline

- **R001.** Добавить field descriptors/expected slots, причины и независимую v0 projection. Первый вертикальный пример — Quick `system.providers` и одна scoped family, тесты denied/stale/malformed/partial, legacy JSON shape и open denominator.
- **R004.** Ввести scoped call admission и cutoff. Сымитировать stuck provider до подключения нового Windows API. Затем перенести существующие potentially blocking routes с отлаженным owner lifecycle.
- **R002, R003, R005.** Три независимые ветви поверх подтверждённого R004. R002 тот же `system.events` и эквивалентный wrapper. R003 существующий IP Helper + shared process identity. R005 одна security file inspection, verify/close и bounded cache.
- **P1.** Включать каждый из выбранных IDs только при его regression/permission gate. Дорогие или менее проверенные ветви остаются отложенными. Экспонировать дополнительные поля исключительно через расширенный режим.
- **R020.** Интегрировать схему evidence-v1, explanations и views после freeze и проверки identity. В UI подтвердить обе глубины просмотра и context back. При rollbacks сохранять v0 reports и settings.

## Границы, которые проверяет ревью

- Тот же Registry, Scan Engine, Cobra, Bubble Tea, square graph, report Store и Windows platform boundary.
- Семь профилей, 23 legacy check IDs, settings defaults/preferences, parser JSON и exit codes одинаково доступны существующим automation/CLI/TUI. Свежий факт может изменить наблюдаемое значение и итог проверки.
- Linux 0.1.1 сохраняет tags, version, package workflow и behaviour. Новые Windows-only entrypoints за соответствующими files. Shared types аддитивны и покрыты Linux fixtures.
- Read-only local inspection с текущим токеном. Состояние ОС не меняется. Локальные report/config/review входят в состояние приложения. Никаких обязательных внешних runtime и новых зависимостей без открытого ADR.
- Workstation checks выполняются только для доступных scope. Наблюдение с нулём отличается от неизвестного, wrappers не голосуют дважды, конфликт виден, P0 и release latency измеряются отдельно от обещаний.

## Как проверять следующий этап

Запустить существующие `go test ./...` и `go vet ./...` в целевой Windows среде, затем targeted tests по ID, ConPTY workflow и Linux regression на исходном 0.1.1 contract. На Ubuntu `go test -race ./...` соответствует текущему CI. Состав тестов, измерения и packaging smoke описаны в [11](11_TESTING_AND_VALIDATION.md). При недоступном стенде сохранить UNVERIFIED, указать build, token, API, fixture и ожидаемый outcome. Релизный артефакт допускается только после отдельного этапа выпуска и его gate.

В отчёте следующего этапа указать task ID, source/fixture evidence, наблюдаемые status и scope, параметры профиля и missing cases. Для 0.3.0 допустима явно суженная P1 область при сохранении проверенных P0 и v0 контрактов. [Точечная приёмка](13_IMPLEMENTATION_BACKLOG.md)

## Wave 04 implementation handoff

The Windows analysis entry points and current verification are documented in [Wave 04 implementation](implementation/IMPLEMENTATION_WAVE_04.md). Use the existing collection and native execution budgets when adding a witness. Device and boot attribution for live failure events, MSI/MSIX executable membership, and a multi-host benign corpus are pending. Keep the synthetic gating fixtures and the legacy JSON checks in the release matrix.

## Wave 02 implementation handoff

The [Wave 02 report](implementation/IMPLEMENTATION_WAVE_02.md) records the current R002 and R003 contracts, Windows validation and performance comparison. Follow the [known limitations](implementation/KNOWN_LIMITATIONS.md) for elevated and alternate-build verification before extending the channel set, hardware collectors or provider inventory.

## Wave 05 handoff

The Windows amd64 preview is in `dist/0.3.0-wave05`. Use the audit matrix to find PV14/PV07/PV15-nvml for GPU work, PV17 for storage, and the unchanged adaptive store for learning. Use standard and authorized elevated tokens on a second Windows build with AMD and Intel devices before adding ADLX and IGCL. Exercise hybrid GPU churn, missing driver runtimes, bridged/RAID disks and a real WHEA/TDR incident. Compare GPU-enabled working-set peaks and separate driver load from collection and rendering costs. [Wave 05 report](implementation/IMPLEMENTATION_WAVE_05.md) · [Validation](implementation/HARDWARE_VALIDATION.md) · [Known limitations](implementation/KNOWN_LIMITATIONS.md)
