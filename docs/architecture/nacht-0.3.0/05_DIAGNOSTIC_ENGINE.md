# 05 · Scan Engine и диагностические проверки

## Baseline-план

Источник — `App.Scans` и `scan.Engine.Scope`. `--include` добавляет ID, `custom --checks` принимает ID и категории. `--plan` выполняет selection без сбора. Расширение строится внутри существующих IDs. Registry, App и Engine не получают параллельного планировщика профилей. [Windows checks](../../../internal/app/scans_windows.go)

| Профиль | Проверки по умолчанию |
|---|---|
| quick (4) | `system.host, hardware.telemetry, storage.volumes, system.providers` |
| full (18) | Четыре quick, `system.environment, system.software, hardware.devices, hardware.drivers, system.events, processes.resources, network.adapters, network.endpoints, startup.registry, startup.services, startup.tasks, startup.wmi, security.policy, integrity.filesystem` |
| security (8) | `hardware.drivers, network.endpoints, startup.registry, startup.services, startup.tasks, startup.wmi, security.processes, security.policy` |
| performance (3) | `storage.volumes, system.providers, performance.observe` |
| network (2) | `network.adapters, network.endpoints` |
| startup (4) | `startup.registry, startup.services, startup.tasks, startup.wmi` |
| custom | Детерминированное объединение указанных scopes в порядке registration. |

`integrity.component, integrity.deep, integrity.sfc` — explicit selection. Сохраняются существующие read-only arguments и сведения об отказе токена. Даты в CBS/servicing logs — отдельный контекст, а не новый результат целостности. Linux не получает Windows profiles. [Compatibility](10_DATA_AND_COMPATIBILITY.md)

## Данные и цикл проверки

1. App разрешает profile, include, scope и policy до старта. Создаёт run ID, manifest, budget и окна. Во v0 сохраняются существующие профильные имена, selection order и descriptions. Для v1 добавляются поля R001, без подмены требуемого baseline.
2. Engine планирует checks. Per-check Windows input описывает разрешённые selections. Context scan memoizes shared sources по `provider+scope+window+epoch+token`. Состояние очереди и точку cutoff можно передать в progress. Разные окна процесса, endpoints и событий имеют собственные timestamps.
3. Collector выдаёт только валидированную часть и status, App публикует immutable batches. Пер-канальный успех, пустой результат и недоступность записываются раздельно. Длительности и проверка a priori определены в [09](09_PERFORMANCE_AND_RELIABILITY.md).
4. По завершении/отмене freeze: собрать все Legacy Results и v1 envelope. Вызвать лёгкие coverage and explanation pass. При budget exhaustion аналитики сохранить валидные данные, сформировать `abstain` для непройденных required predicates. Поздняя запись не меняет готовый результат.
5. `ScanAndStore` выполняет redaction и атомарно записывает v0. v1 имеет собственный capability marker в истории. Отчёт и CLI разделяют scan outcome и ошибка записи. Existing settings `security.enabled` блокирует профиль Security как раньше.

## Активация работ в checks

| Работа | Проверка | Реализация и критерий |
|---|---|---|
| R001/R004 | все | Все expected slots получают typed outcome post-cutoff. Отсутствие результата не является PASS. Запланированный порядок и cap 23 v0. |
| R002 | `system.events` | Полный legacy slice — System/Application, уровни 1/2, семь дней, до 30 на канал, reverse chronology. v1 фиксирует начало/конец окна, count cap, disabled/denied/partial/stale и log coverage. Новые allowlisted P1 datasets идут как поля той же проверки или bounded dependency в связанной startup-проверке без добавления channel в legacy Data. |
| R003 | `network.endpoints` и shared process inventory | Четыре family outcomes, bracketed ProcessRef. UDP не получает remote peer, IPv6 scope IDs сохранены. |
| R005 | `security.processes, startup.registry/services/tasks` | `security.Inventory` вызывает один reusable file inspection snapshot, hash ceiling и trust policy на per-run context. |
| R007/R008 | `startup.services/tasks` | Service config per object плюс ACL. Task coverage per folder, action type и состояние, последние task events из R002 только при потребности и доступе. |
| R009 | `hardware.telemetry, performance.observe` | CPU topology и commit/headroom как v1 fields. Дорогой DIMM probe отложен. Usage и commit scope и units сохранены. |
| R014/R015 | `system.events` | History WUA по update identity/revision и bounded WER/WHEA/TDR metadata episodes. Подтверждённое WUA recovery следует за failure в том же scope. Event 41 — restart symptom. Аппаратная причинная атрибуция ждёт R011/R012. |
| R017 | `security.policy` | Поля WSC, Defender mode и Firewall active profiles, каждый с provenance и applicability. Managed/passive/third-party — состояния, не автоматически failure. |
| R020 | Снимок после check aggregation | Scope/freshness/conflicts, exact/contextual edges внутри scan и explainable summaries. Без новых profile, check IDs и повторного чтения источников. |

## Отображение итогов

Legacy `PASS/INFO/WARNING/ERROR/UNAVAILABLE/SKIPPED/TIMEOUT` и `COMPLETED/PARTIAL/FAILED` проецируются по сохранённой семантике и legacy scope. Изменение реального результата от совместимого fallback допустимо. Optional v1 gaps не изменяют scope v0 и коды только своим присутствием. При отмене показать выполненные checks, незапущенные и незавершённые slots отдельно. Структурированное объяснение содержит тезис, релевантные наблюдения, severity, confidence, пробелы, конфликты и следующий read-only шаг. [Evidence](03_EVIDENCE_AND_IDENTITY.md) · [Algorithms](07_INTELLIGENCE_ALGORITHMS.md)
