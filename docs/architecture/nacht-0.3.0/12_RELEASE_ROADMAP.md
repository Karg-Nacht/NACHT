# 12 · Дорожная карта 0.3.0

Переход между этапами требует прохождения приёмки текущего. Исследовательские IDs и приоритеты сохранены, границы 0.3.0 сужены до scope, на котором можно проверить полезность и семантику источников. [Исследовательская дорожная карта](../../../research/architecture/ROADMAP_030.md) · [Backlog](13_IMPLEMENTATION_BACKLOG.md)

## P0 · Основа

| Шаг | Работа | Выход из этапа |
|---|---|---|
| A | R006 baseline, золотые контракты, лабораторный протокол | Повторяемые показатели и artifacts manifest, profile/CLI/TUI/Store/Config/Linux coverage. |
| B | R001 field spec, expected scope, reasons, связанная v1 модель | Нет потерянных mandatory outcomes, frozen manifest и отдельная проекция. |
| C | R004 bounded ownership/cancel и publication cutoff | Native stall не размножает workers, partial остаётся доступным в UI/Store. |
| D | R002, R003, R005 | Совместимый event scope, безопасные exact process/file joins и независимая проверка permissions, privacy и no egress. |

## P1 · Диагностика

| ID | 0.3.0 | Ценность, доступность, цена и ограничения |
|---|---|---|
| R007 SCM | Включить | Высокая значимость для startup. Обычно доступен SCM context, per-object ACL. Небольшие config reads. Проверенное совпадение WMI/SCM полей. Manual/trigger не дают ложной тревоги. |
| R008 Tasks | Включить ограниченно | Folders/visible actions через существующий COM, bounded traversal. История при доступном operational channel. Wrapper не подтверждает hidden scope. Средняя сложность, event registration отделена от execution. |
| R009 CPU/RAM | Включить CPU groups и commit | Native чтение обычно дешёвое с текущим токеном. DIMM через WMI — отдельная следующая часть, а отсутствующие DIMM данные не выводят hardware issue. |
| R010 GPU | После 0.3.0 | Высокая ценность для нескольких GPU, требует LUID, counters warm-up, OS/driver/VM matrix и явных budgets. Vendor fallback не эквивалентен всем полям. |
| R011 PnP | После 0.3.0 | Нейтральная к драйверу topology полезна. Требуется проверка hotplug, ACL, instance lifetimes и identity mapping. Существующий WMI inventory остаётся доступен. |
| R012 Storage | После 0.3.0 | Высокая ценность NVMe health/extents, hardware ACL/USB/RAID делает универсальность и cost UNVERIFIED. Capacity fallback покрывает только том. |
| R013 FS/Spaces | После R012 | Дополнительные поля нужны для ReFS, virtual pools и locked volumes, но далеко не на каждом хосте. Цена multi-extents validation выше текущего релиза. |
| R014 WUA | Включить локальную историю | Полезны failure/retry/recovery, bounded COM и per-context ACL. Вывод о servicing только по наблюдаемому полю. Event metadata как контекст. |
| R015 WER/WHEA/TDR | Включить metadata episodes | Общий R002 и ограниченный event scope. Без R011/R012 нет device-level attribution и root cause. Полное R015 следует hardware identity. |
| R016 MSI/MSIX | После 0.3.0 | Проверка package/context полезна для catalog/reputation, APIs отличаются по ACL/пользователю. Inventory не требует процесса Windows Installer или перерегистрации. |
| R017 Posture | Включить scoped AV/Firewall | Пользовательская ценность высокая. COM/WSC обычно доступны, Defender mode имеет особые контексты. Нужны baseline/replay и текущий профиль. Registry остаётся отдельным фактом. |
| R018 Boot/TPM/FVE | После R012 | Read-only native availability зависит от firmware, SKU/token и volume. Польза высокая, требуется отдельная матрица ACL/VM/locked. |
| R019 Power | После 0.3.0 | Недорогой процент и AC/DC для supported mobile devices, desktop и VM дают N/A. Watts route требует отдельного датчика и scale. |

Дополнительные P1 observations включаются в Windows TUI и evidence-v1. Если native route не прошёл семантический, permission или resource gate, сохраняются прежние совместимые поля, а route остаётся в backlog с точным наблюдаемым ограничением. Stable P0, manifest и legacy projection обязательны при любом отсечении P1. [Чеки и профили](05_DIAGNOSTIC_ENGINE.md)

## P2 · Интерпретация

| ID | Решение |
|---|---|
| R020 | В 0.3.0. Coverage уже введён в R001. Schema/UI, multi-source verification, intra-scan graph и объяснимый confidence о scoped факте. |
| R021 | Следующий этап. Local baseline и temporal anomaly после измерений, warm-up, opt-in persistence и holdout. |
| R022 | Следующий этап после R016/R005. Local trust/reputation с provenance каталога. |
| R023 | Следующий этап с R011/R012/full R015. Hypothesis ranks и device health только с verified identities. |
| R024 | Следующий этап. Защитные predicates и temporal rules подтверждаются benign holdout и known-positive fixtures. |
| R025 | Следующий этап за R010, per-vendor support/license/latency gates, zero mandatory runtime. |

## P3 · Исследовательские ветки

R026 — ingestion выбранных EVTX/ETL/USN с квотами, provenance и visibility/loss gates. R027 — OEM/CPU/ARM64 и bridge matrix в лаборатории. Release route проверяется отдельно. R028 — фиксированная schema/dialect, license и bounded parsing/validation прежде импорта. Markdown никогда не является исполняемым правилом. Подключение P3 не является зависимостью базового сканирования.

## Граф критических зависимостей

```mermaid
flowchart TD
  R006["R006: baseline"] --> R001["R001: coverage"]
  R001 --> R004["R004: bounded calls"]
  R004 --> R002["R002: Event Log"]
  R004 --> R003["R003: process identity"]
  R004 --> R005["R005: file identity"]
  R004 --> R007["R007: SCM"]
  R004 --> R009["R009: CPU + commit"]
  R002 --> R008["R008: Tasks"]
  R002 --> R014["R014: WUA history"]
  R002 --> R015["R015: event episodes"]
  R002 --> R017["R017: posture"]
  R002 --> R020["R020: evidence explanations"]
  R003 --> R020
  R005 --> R020
  R009 --> R021["R021: temporal baselines"]
  R020 --> R021
  R016["R016: MSIX/MSI"] --> R022["R022: reputation"]
  R020 --> R022
  R011["R011: PnP"] --> R012["R012: storage"]
  R012 --> R023["R023: hypotheses"]
  R015 --> R023
  R020 --> R023
  R017 --> R024["R024: detection"]
  R020 --> R024
  R010["R010: DXGI"] --> R025["R025: vendor GPU"]
  R012 --> R013["R013: FS and Spaces"]
  R012 --> R018["R018: boot posture"]
  R020 --> R026["R026: forensics"]
  R012 --> R027["R027: hardware lab"]
  R024 --> R028["R028: rule import"]
```

Граф показывает главные зависимости. Полный DAG и требования к срезам привязаны к каждому task ID в backlog. Блокеры релиза: надежная thread ownership и cancellation, dual-token permission matrix, v0/v1 goldens, no false joins, verified quick budget и реальное сравнение покрытия. Когда блокер касается только enrichment scope, уменьшать заявленную область с сохранением explicit outcomes.
