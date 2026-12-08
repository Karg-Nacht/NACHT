# 01 · Системный дизайн и аудит

## Проверенный срез

Источник фактов — текущая папка Windows 0.2.0. В `cmd/nacht/version_windows.go` и `version_linux.go` отдельные версии, ОС изолируются суффиксами Windows/Linux и явными ограничениями сборки. Git metadata отсутствуют. Исследовательский индекс перечисляет провайдеры в матрице, отдельной папки `research/providers/` нет. Просмотрены обязательные материалы, предметные группы, матрицы, все 28 позиций и 12 спецификаций. [Master](00_MASTER_ARCHITECTURE.md) · [Index](../../../research/00_INDEX.md) · [Provider Matrix](../../../research/05_PROVIDER_MATRIX.md)

| Подсистема и точки входа | DOCUMENTED в текущем дереве | Расширение и риск |
|---|---|---|
| Go, entry point, сборка | `go.mod` использует Go 1.24.0, Cobra, Bubble Tea/Bubbles/Lip Gloss/ANSI, TOML, x/sys, x/term, gopsutil, WMI и go-ole. `cmd/nacht/main_windows.go` учитывает запуск в Windows. `.github/workflows/ci.yml` проверяет Windows/Ubuntu, race на Linux и cross-build. `scripts/build.ps1`, `build.sh`, `.goreleaser.yaml` и `scripts/package-windows.ps1` собирают portable, deb/rpm и MSI через WiX. | Сохраняем toolchain и входы. Измерить ABI/cleanup на x64, сохранить Linux package path и версию. CI workflow сам по себе не доказывает текущий успешный релиз. |
| Core и composition root | `internal/core/registry.go`, `internal/app/providers.go`. Probe/Collect, health, предпочтение, fallback, интервалы и лимит workers. `Observation` содержит Samples и Data. `assess` выбирает провайдера на capability. | Добавить выбор по определённому полю и сущности, сохранить v0 режим. Поздний результат и сцепление всех выборок с одним источником — отдельные риски. |
| Scan Engine | `internal/app/scans_windows.go` регистрирует 23 проверки, `scan.Engine` выбирает семь профилей, слоты ограничивают реальные checks. `RunScan` даёт отдельный общий deadline Full/Security. `ScanAndStore` сохраняет частичный результат при отмене. | Ввести frozen plan и per-run context. Текущий check возвращает один результат, поздние части могут потеряться. Статусы и register order входят в v0. |
| Инвентаризация Windows | `inventory_windows.go` читает реестр установок, WMI PnP/drivers/dirty/perf/bindings, `wevtutil qe` System/Application и ограниченные integrity utilities. `security_windows.go` читает registry/startup и WMI SCM с native fallback. | Расширять существующие адаптеры. Остановка WMI не подтверждает отсутствие объектов. Event Summary, грязный том и признаки обслуживания имеют разный scope. |
| Task Scheduler | `tasks_windows.go` уже обходит Task Scheduler COM и fallback `schtasks /query`, разбирает инвариантный XML и ограничивает размер. | Добавить per-folder outcome и историю из общего Event Log provider. Частично закрытая папка сохраняет прочитанные siblings. |
| Сеть и процессы | `network_windows.go` уже читает adapters/routes и TCP/UDP IPv4/IPv6 через IP Helper. Заявленные owner PID и краткий PID/cache snapshot дают слабый join. `processes/platform_windows.go` и `processes.go` владеют снимком процессов. | Добавить к одному снимку identity и окно. Сбои семейства и reuse нельзя объединить в пустой список. Оставить поля портов, scope ID IPv6 и семантику UDP. |
| Live telemetry | `telemetry/model.go` хранит nullable readings. `native_windows.go` обслуживает host/CPU/RAM/disks. `graphics_windows.go` содержит Windows inventory, `gpu.go` — optional provider. `snapshot_gpu.go` делает v0 presentation. | Семантика на уровне поля. Сохранить кэши, интервалы и графики. Проверить дублирование и соответствие адаптеров до гибридного слияния. |
| Security Inspector | `security/file_windows.go` — PE, bounded hash, WinVerifyTrust embedded/catalog и базовый race check. `rules.go` — `Object`, `Evaluate`, идентификаторы правил и fingerprint. `control/policy_windows.go` блокирует управляющие операции. | Общий snapshot файла, отдельные posture, trust, software identity и correlation. Legacy rule projections и review сохраняют идентичность. |
| Хранение | `report/report.go` `Clean/Decode` и локальные renderer. `history.go` — `Store`, rotation, lifecycle, compare, review. `localfile` — atomic write и lock. | Встроить расширение в тот же Store. Неполные scope нельзя трактовать как исчезновение проблемы в новой схеме. Старые records читаются без реконструкции. |
| CLI и TUI | `cli/root.go`, `telemetry.go`, `autonomous.go`, `intelligence_windows.go`, Linux stub. `tui/model.go`, `intelligence.go`/`intelligence_view.go`: выбор профиля, очередь progress, detail/history и keyboard flow. | Добавить opt-in read model и context views. Не переносить правила в Cobra или Bubble Tea. Прежние назначения клавиш и layout сохраняются. |
| Настройки | `config/bootstrap.go`, `config/config.go`, `intelligence.go`, `schema_windows.go`. Windows схема 2, Linux отдельная. Есть validation, миграция и backup. | Проверить сохранение предпочтений и v1→v2. План обходится без новой обязательной миграции. Не вводить Windows knobs в Linux. |
| Проверки и fixtures | `registry_test.go`, `scan_test.go`, `report_test.go`, `schema_windows_test.go`, `intelligence_windows_test.go` (CLI/TUI), `cmd/nacht/conpty_windows_test.go` и platform-specific tests. | Расширять детерминированными fixtures и лабораторными матрицами. Windows non-admin отдельно от elevated. Тесты реализации 0.3.0 здесь не запускались. |

## От запроса до готового отчёта

```mermaid
flowchart LR
  UI["Cobra или Bubble Tea"] --> APP["app: scope, token, deadline"]
  APP --> SC["scan.Engine: checks и progress"]
  SC --> CORE["core.Registry: discovery, выбор и health"]
  CORE --> WIN["Windows adapters"]
  WIN --> CORE
  CORE --> OBS["Снимок типизированных наблюдений"]
  SC --> OBS
  OBS --> EV["Покрытие, identity и выводы"]
  EV --> REP["report: redaction и Store"]
  REP --> V0["Record v0"]
  REP --> V1["Evidence v1 и детали TUI"]
```

```mermaid
sequenceDiagram
  participant A as App
  participant E as Scan Engine
  participant R as Registry
  participant W as Windows Adapter
  participant S as Report Store
  A->>E: Scope и frozen expectations
  E->>R: Field requirements с cutoff
  R->>W: Scoped Probe или Collect
  W-->>R: Валидированные batches и native outcomes
  R-->>E: Выбор по полям и попытки
  E-->>A: Завершённые данные плюс typed gaps
  A->>A: Identity edges, coverage и детерминированные findings
  A->>S: Очищенный v0 плюс evidence v1
  S-->>A: Итог локального сохранения
```

## Владение и ошибки

- **App** владеет временем/профилем одного запуска, reusable-снимками по logical epoch и публикацией итогового анализа. Неудавшаяся инициализация scope возвращает прежнюю ошибку до открытия providers.
- **Registry** владеет состоянием provider across scans и временным допуском. На входе — поля и декларации источников, на выходе — выбранные наблюдения и причины попыток. Политика в [02](02_AUTONOMOUS_CORE_INTEGRATION.md).
- **Adapter** владеет API, дескриптором и очередью. Передаёт только проверенные данные и bounded diagnostic codes. Raw XML, COM и handle не покидают адаптер.
- **Engine** владеет check slots, валидирует read-only metadata, замораживает принятые batches на cutoff и отмечает все запланированные результаты. Внутренние ошибки одной проверки не прерывают другие.
- **Анализатор** читает снимок и возвращает ссылки, а не вызывает ОС. Максимальные fan-out, время и память ограничены. При выбытии необходимого evidence вывод становится ограниченным или воздерживается.
- **Report и TUI** получают очищенное представление и код ошибки сохранения отдельно. [Модель](03_EVIDENCE_AND_IDENTITY.md) · [Бюджеты](09_PERFORMANCE_AND_RELIABILITY.md) · [Контракты](10_DATA_AND_COMPATIBILITY.md)
