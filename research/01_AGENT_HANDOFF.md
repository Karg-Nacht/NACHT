# Agent Handoff · NACHT 0.3.0

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-AGENT-HANDOFF | architecture | 2026-12-05 | DOCUMENTED · VERIFIED · PROPOSED · UNVERIFIED | Передача архитектору и разработчику |

## A. Project Context

NACHT — локальная диагностика, мониторинг и read-only System Intelligence для Windows. Целевой baseline — Windows 11 x64 и Go, версия NACHT 0.2.0. Linux 0.1.1 находится на freeze. Windows-first development, существующий Autonomous Core, встроенные OS APIs прежде сторонних компонентов. Zero mandatory external runtime dependencies означает, что базовые возможности опираются на компоненты Windows и встроенную в Go-бинарник среду выполнения; Sysmon, vendor tooling и внешние rule engines остаются необязательными.

*Проверка репозитория.* Рабочее дерево содержит исходники и репозиторные документы, но отсутствуют доступные Git metadata. Факты о baseline в этой базе относятся к прочитанной копии и существующим контрактам, smoke — к одному Windows 11 build 26200 под стандартным токеном. Сборки и тесты новой реализации относятся к следующей фазе. [Программа верификации](testing/VALIDATION.md)

Существующие контракты включают discovery/capability registry, provider selection, пользовательский preference и fallback, независимый Scan Engine, семь профилей и 23 check IDs, history/report redaction, config migration, CLI и Bubble Tea TUI. Windows блокирует изменения через команды управления. Linux сохраняет собственную platform implementation.

## B. Research Summary

- Ядро и scan уже умеют передавать ограничения, но coverage полезно детализировать по полю, сущности, окну и навигационной области. `UNAVAILABLE` следует сокращать только при получении нового наблюдения. [Карта покрытия](04_COVERAGE_MATRIX.md)
- Native IP Helper и Task Scheduler COM уже применяются. Event Log native adapter, stable process/file identity, bounded WMI и config SCM закрывают конкретные пробелы, без второго набора сборщиков. [Матрица провайдеров](05_PROVIDER_MATRIX.md)
- Windows 0.2.0 следует раньше всего расширить в областях WUA history, WER/WHEA, commit/DIMM, GPU identity, NVMe и posture. GPU process budget, device usage, CPU power и gauges иллюстрируют опасность подмены значения близкой метрикой. [Architecture Proposal](architecture/INTELLIGENCE_ARCHITECTURE.md)
- Security Inspector начинает с provenance, обязательных входов, scopes и условий воздержания. Доверие к издателю, локальный exact match, state posture и классификация наблюдаемого поведения должны оставаться отдельными слоями. [Защитная телеметрия](security/DEFENSIVE_SECURITY.md)

## C. Reading Order

**Mandatory**

1. Прочитать текущий Handoff и [Executive Report](02_EXECUTIVE_REPORT.md), начиная с разделов 2–5 и 10–17 для выбранного этапа.
2. Найти свой `NACHT-R-xxx`, входные prerequisites, тест и условия приёмки. Привязать задачу к [реестру реализации](03_IMPLEMENTATION_BACKLOG.md).
3. Открыть релевантные строки проверки и перейти к её source IDs. [Coverage Matrix](04_COVERAGE_MATRIX.md) · [Provider Matrix](05_PROVIDER_MATRIX.md) · [Validation](testing/VALIDATION.md)

**Task-specific**

- Event Log, ETW и счётчики — [Windows Event Log](windows/EVENT_LOG_ETW_PDH.md).
- SCM, задачи и WMI — [SCM, Task Scheduler и WMI](windows/SCM_TASKS_WMI.md).
- Диски и память — [Storage и NVMe](hardware/STORAGE_NVME.md) · [Аппаратная диагностика](hardware/HARDWARE_RESEARCH.md).
- Trust и программный инвентарь — [Authenticode и PE](software/AUTHENTICODE_PE.md) · [Программная экосистема](software/SOFTWARE_ECOSYSTEM.md).
- Algorithm workstream — [Каталог алгоритмов](algorithms/ALGORITHM_RESEARCH.md).
- Security / forensics — [Защитная телеметрия](security/DEFENSIVE_SECURITY.md) · [Форензика](forensics/DIGITAL_FORENSICS.md).

**Optional reference**

[Source Registry](06_SOURCE_REGISTRY.md) · [Research State](RESEARCH_STATE.md) · [Gaps](architecture/RESEARCH_GAPS.md) · [Общий индекс](00_INDEX.md).

## D. Integration Map

| Компонент | Существующий entry point и изменяемые структуры | Сохраняемый контракт и риск |
|---|---|---|
| Provider capabilities / coverage | `internal/app/providers.go` — `buildRegistry`, `sampleFor` · `internal/core/registry.go` — `Registry.RegisterCapability/Register/Poll/Capabilities`, `assess`, `Sample`, `Assessment`, `Observation`, `Provider.Probe/Collect`. Предложение R001/R004 подключается здесь и через `scanProviders`. | ID, preference, fallback, partial/stale/null, per-provider budgets. Риски — coarse coverage, дерганое переключение, stuck native call. |
| Windows event and identity | `internal/app/inventory_windows.go` — `scanEvents`, `systemUtility` · `internal/app/network_windows.go` — `endpoints`, `endpointTable`, `decodeEndpoints` · `internal/processes/platform_windows.go`. R002/R003 расширяют источники, общий snapshot enriches process and endpoint data. | Формат существующего результата и bounded filter, IPv6/UDP families. Риски — PID reuse, clocks, duplicate record, partial channel/access. |
| Startup/SCM/WMI | `internal/app/tasks_windows.go` — `scanTasks`, `collectTaskScheduler`, `visitTaskFolder` · `internal/app/security_windows.go` — `scanServices`, `scanStartupEntries` · `internal/control/platform_windows.go`. R007/R008 добавляют configuration, reasons and events. | Текущие scopes, право на inspection, отказ Windows control. Риски — folder ACL, trigger-start и служба без прямого executable. |
| Hardware and systems health | `internal/telemetry/model.go`, `native_windows.go`, `graphics_windows.go` · `internal/app/scans_windows.go` — `scanHardware`, `scanStorage`, `scanPerformance` · `inventory_windows.go`. R009–R015/R019 развивают сущности и source adapters. | Windows-specific implementation; baseline fields доступны через старые wire types. Риски — sensor/domain mismatch, physical/virtual identity, data races и excess sample latency. |
| Trust / rules | `internal/security/file_windows.go` — `InspectFile`, `File` · `internal/security/rules.go` — `Object`, `Rules/Evaluate` · `internal/app/security_windows.go` — `scanSecurityProcesses`, `scanSecurityPolicy`, `securityInventory`. R005/R016–R018/R022/R024 используют те же paths. | Existing rule IDs, pathname privacy, typed failure and scan default. Риски — TOCTOU, trust cache reuse, unsigned-only finding, managed protection modes. |
| Scan, storage и evidence | `internal/app/scans_windows.go` — `Scans`, `RunScan`, `ScanAndStore` · `internal/scan/scan.go` — `Engine`, `Request`, `Check`, `Result`, `Evidence`, `Finding`, `Record` · `internal/report/report.go` и `history.go` — `Clean`, `Decode`, `Store`, `Compare`. R020–R024 добавляют объяснимые результаты в совместимую/версионированную форму. | Read-only checks, deadlines, cancellation with partial record, atomic history подход, provenance redaction до persistence. Риски — new PII fields, schema drift, reordering and time budget. |
| TUI/CLI/config | `internal/cli/intelligence_windows.go`, `internal/tui/intelligence.go`, `intelligence_view.go`, `internal/config/bootstrap.go`, `schema_windows.go`, `config.go`. R006 сохраняет пути и проверяет additive changes. | Existing flags/exit codes, default JSON, keyboard/setup flow and TOML migration/backup. Риски — unwired check, output changed by default, Windows changes affect Linux. |

## E. Architectural Restrictions

- Расширять Autonomous Core через существующие provider/check interfaces. Повторно использовать snapshots, парсеры, Windows handles scope и историю.
- Проверять Windows ACL на реальном объекте текущего токена. Изменения состояния ОС, повышение, внешние сервисы и обязательные компоненты выходят за пределы базовой диагностики.
- Сохранять CLI, JSON, TUI, config migration и Linux 0.1.1. Учитывать failed or timed-out steps, retries и parallel scans.
- Сохранять измеримые наблюдения, пропуски и причины. Markdown не исполняется. Правила из отдельных файлов требуют принятой схемы, семантики, валидации, versioning и fixtures.

## F. Unresolved Questions

1. Какой opt-in или versioned путь вывода нужен для evidence fields без изменения legacy CLI/JSON?
2. Какие native Win11 build/SKU, system Channel ACL и storage/EFI/token ограничения будут проверены в release matrix?
3. Как обеспечить per-call timeout и event-handle thread ownership при Go/COM, включая зависшую операцию?
4. Как связывать hardware vendor IDs с DXGI LUID и storage identities в гибридных/виртуальных конфигурациях?
5. Какие local retention, redact и caps по времени/размеру допустимы для baseline и форензики?
6. Какие p95 бюджеты и минимальный прирост real coverage утверждает архитектор после стендового сравнения?
7. Какие fixtures и license по optional SDK/rules дают право включить их в будущую поставку?

## Wave 04 implementation

The current workspace adds the opt-in R020–R024 engine and separate local report history. For implementation scope, validation, and unresolved source joins, see [Wave 04 implementation](../docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_04.md) and [known limitations](../docs/architecture/nacht-0.3.0/implementation/KNOWN_LIMITATIONS.md).

## References

[Архитектура](architecture/INTELLIGENCE_ARCHITECTURE.md) · [Roadmap](architecture/ROADMAP_030.md) · [Source Registry](06_SOURCE_REGISTRY.md) · [Верификация](testing/VALIDATION.md)


## Wave 05 implementation checkpoint

R025 gained the optional System32 NVML path with CUDA UUID-to-LUID confirmation on one NVIDIA GPU. AMD/Intel currently depend on supported WDDM fields. Existing PV17, PV13 and PV10 supply storage, motherboard and device evidence. Use the existing Registry, Scan Engine and Intelligence store when extending coverage. The next acceptance gates require ADLX/IGCL compatibility and reliable live per-device association. [Wave 05 report](../docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_05.md)
