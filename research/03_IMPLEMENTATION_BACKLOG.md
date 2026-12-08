# Реестр реализации

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-03-IMPLEMENTATION-BACKLOG | research | 2026-12-05 | DOCUMENTED · PROPOSED | Реестр реализации |

## Overview

Все позиции имеют статус PROPOSED. Столбец «Проверка» в сводке отмечает пользовательскую диагностическую проверку или существенно расширяемую существующую. Служебные изменения и proof-of-concept оцениваются отдельно.

## Technical Details

| ID | Приоритет | Категория | Предложение | Проверка |
|---|---|---|---|---|
| [NACHT-R-001](#nacht-r-001) | P0 | Основание | Типизированные причины неполноты | — |
| [NACHT-R-002](#nacht-r-002) | P0 | Windows | Нативные системные события и coverage канала | да |
| [NACHT-R-003](#nacht-r-003) | P0 | Сеть | Идентичность процесса для TCP/UDP | да |
| [NACHT-R-004](#nacht-r-004) | P0 | Windows | Ограничение native/provider ожидания | — |
| [NACHT-R-005](#nacht-r-005) | P0 | Безопасность | Общая идентичность файла и offline trust | да |
| [NACHT-R-006](#nacht-r-006) | P0 | Совместимость | Гейты контрактов и baseline профилей | — |
| [NACHT-R-007](#nacht-r-007) | P1 | Windows | Конфигурация SCM в fallback | да |
| [NACHT-R-008](#nacht-r-008) | P1 | Windows | Покрытие задач и истории | да |
| [NACHT-R-009](#nacht-r-009) | P1 | Оборудование | Топология CPU, commit и DIMM | да |
| [NACHT-R-010](#nacht-r-010) | P1 | Оборудование | DXGI идентичность и WDDM counters | да |
| [NACHT-R-011](#nacht-r-011) | P1 | Оборудование | PnP граф устройств и драйверов | да |
| [NACHT-R-012](#nacht-r-012) | P1 | Storage | Идентичность томов, extents и индивидуальные health fields | да |
| [NACHT-R-013](#nacht-r-013) | P1 | Storage | Состояние ФС и Storage Spaces | да |
| [NACHT-R-014](#nacht-r-014) | P1 | Health | Windows Update history и servicing signals | да |
| [NACHT-R-015](#nacht-r-015) | P1 | Health | Проверки повторных WER/WHEA/TDR | да |
| [NACHT-R-016](#nacht-r-016) | P1 | Software | MSIX/MSI inventory и context | да |
| [NACHT-R-017](#nacht-r-017) | P1 | Безопасность | AV/Defender и firewall posture | да |
| [NACHT-R-018](#nacht-r-018) | P1 | Безопасность | Secure Boot, TPM и BitLocker posture | да |
| [NACHT-R-019](#nacht-r-019) | P1 | Оборудование | Профиль батареи и семантика мощности | да |
| [NACHT-R-020](#nacht-r-020) | P2 | Алгоритмы | Версионированный evidence, correlation и confidence | — |
| [NACHT-R-021](#nacht-r-021) | P2 | Алгоритмы | Базовые линии и стабильные отклонения ресурсов | да |
| [NACHT-R-022](#nacht-r-022) | P2 | Алгоритмы | Локальная репутация приложений | да |
| [NACHT-R-023](#nacht-r-023) | P2 | Алгоритмы | Root-cause candidates по компонентам | да |
| [NACHT-R-024](#nacht-r-024) | P2 | Безопасность | Версионированные защитные проверки поведения | да |
| [NACHT-R-025](#nacht-r-025) | P2 | Оборудование | Опциональная vendor GPU telemetry | да |
| [NACHT-R-026](#nacht-r-026) | P3 | Форензика | Разбор выбранного EVTX/ETL/USN и неполного журнала | да |
| [NACHT-R-027](#nacht-r-027) | P3 | Платформа | Лабораторные CPU/OEM, SATA bridge и ARM64 | — |
| [NACHT-R-028](#nacht-r-028) | P3 | Правила | Оценка YARA и Sigma import | — |

## Data Sources

PV IDs соответствуют [матрице источников](05_PROVIDER_MATRIX.md). Оценка стоимости по позициям предварительная, с сохранением ограничений профиля.

## APIs

В каждой позиции указан путь к конкретному provider contract. Существующие типы и пакеты указаны до предполагаемых изменений.

## Permissions

Результаты зависят от того же ACL, что и у источников. Права перечислены по карточке.

## Alternative Methods

Связанные fallback и overlapping scope задаются в [матрице провайдеров](05_PROVIDER_MATRIX.md) и ещё проверяются на стенде.

## Limitations

Порядок P0 → P1 → P2 → P3 определяет приоритет, зависимости между ID обязательны для согласованной архитектуры, а не для выполнения документа.

## Reliability

Карточки содержат исходный факт, измеряемый критерий приёмки и ссылку на первичный контракт. Практическая верификация касается только отмеченных наблюдений в отчёте стенда.

## False Positives

Для каждой позиции ниже указаны ограничения интерпретации и отдельные отрицательные сценарии.

## NACHT Integration

Слой интеграции и сохранение существующих контрактов описаны в [Agent Handoff](01_AGENT_HANDOFF.md).

## Testing Strategy

Проверки запускаются сначала на синтетических данных. Полевые гейты и сравнение baseline описаны в [валидации](testing/VALIDATION.md).

## Предлагаемые проверки

### NACHT-R-001

**Типизированные причины неполноты** · P0 · Основание · PROPOSED

- **Состояние и ограничение.** core и scan умеют status/reason с разными уровнями детализации.
- **Изменение.** Ввести компактные причины поля и измеритель покрытия с фиксированным scope; хранить родной error code.
- **Источники и права.** PV01 PV04 PV05 · текущий токен, ACL по источнику.
- **Интеграция.** `internal/core, internal/app, internal/scan, internal/report`. **Зависимости.** Нет позиции-предшественника.
- **Польза и стоимость.** Увеличение доверия к отчёту, O(N) counts.
- **Безопасность и ложные срабатывания.** Скрытие raw error/личных путей; denied ≠ empty.
- **Тест и критерий приёмки.** Fixture eligible/denied/absent/stale/partial; 100% missing с причиной, неизменный legacy JSON.
- **Основания.** [Покрытие](04_COVERAGE_MATRIX.md) [W21] [W31]

### NACHT-R-002

**Нативные системные события и coverage канала** · P0 · Windows · PROPOSED

- **Состояние и ограничение.** system.events — ограниченное чтение утилитой.
- **Изменение.** Добавить EvtQuery/EvtRender и прежний fallback, обеспечить coverage по каналу/версии/окну.
- **Источники и права.** PV05 · ACL канала, стандартный токен first.
- **Интеграция.** `internal/app/inventory_windows.go, internal/scan`. **Зависимости.** NACHT-R-001.
- **Польза и стоимость.** Больше доступных структурированных свидетельств, не более двух bounded attempts.
- **Безопасность и ложные срабатывания.** Обрезать payload, потеря/очистка журнала не означает историю без ошибок.
- **Тест и критерий приёмки.** Сверка с тем же query; прежний 7d/30 per channel сохраняется в совместимом режиме, denied не даёт false pass.
- **Основания.** [Event Log](windows/EVENT_LOG_ETW_PDH.md) [W08] [W09]

### NACHT-R-003

**Идентичность процесса для TCP/UDP** · P0 · Сеть · PROPOSED

- **Состояние и ограничение.** network.endpoints знает owner PID, возможен reuse.
- **Изменение.** Единый снимок и связь по времени создания, boot и PID; неразрешимые привязки явны.
- **Источники и права.** PV08 PV20 · process query ограничен ACL.
- **Интеграция.** `internal/app/network_windows.go, internal/processes, internal/scan`. **Зависимости.** NACHT-R-001.
- **Польза и стоимость.** Устранение ложных связок, один bounded pass.
- **Безопасность и ложные срабатывания.** PPL/чужой процесс, короткая жизнь, route churn.
- **Тест и критерий приёмки.** PID reuse и разные эпохи никогда не сливаются, partial family и UDP semantics сохранены.
- **Основания.** [Системная архитектура](windows/WINDOWS_ARCHITECTURE.md) [W22] [W23] [W27]

### NACHT-R-004

**Ограничение native/provider ожидания** · P0 · Windows · PROPOSED

- **Состояние и ограничение.** core.Registry и scan уже задают бюджеты, часть WMI вызовов не принимает Go context.
- **Изменение.** Измерить actual cancellation и ограничить параллелизм на native boundary; явный timeout и сохранение частей.
- **Источники и права.** PV04 PV05 · текущий токен.
- **Интеграция.** `internal/core, internal/app, internal/scan`. **Зависимости.** NACHT-R-001.
- **Польза и стоимость.** Нет дочернего накопления при timeout, overhead измерить.
- **Безопасность и ложные срабатывания.** Не завершать системный процесс; не повторять denied.
- **Тест и критерий приёмки.** Burst of timeouts: bounded workers, не ту же blocked цепочку по кругу, справедливое выполнение остальных checks.
- **Основания.** [WMI](windows/SCM_TASKS_WMI.md) [W07]

### NACHT-R-005

**Общая идентичность файла и offline trust** · P0 · Безопасность · PROPOSED

- **Состояние и ограничение.** Windows trust/hash уже реализованы, scope и моменты чтения расходятся.
- **Изменение.** Ввести per-scan file identity snapshot и замыкание trust/cache context.
- **Источники и права.** PV22 · ACL файла/каталога.
- **Интеграция.** `internal/security, internal/app/security_windows.go, internal/report`. **Зависимости.** NACHT-R-001.
- **Польза и стоимость.** Меньше повторных хэшей, ограниченная проверка changed file.
- **Безопасность и ложные срабатывания.** TOCTOU/reparse, unknown revocation, защита от egress.
- **Тест и критерий приёмки.** File swap отказ корректный, valid/cat/unsigned/tampered/unknown верны, исходное scan поведение и redaction сохранены.
- **Основания.** [Authenticode](software/AUTHENTICODE_PE.md) [S04] [S12] [S14]

### NACHT-R-006

**Гейты контрактов и baseline профилей** · P0 · Совместимость · PROPOSED

- **Состояние и ограничение.** 23 checks, семь профилей и прежние CLI/JSON, history и TUI.
- **Изменение.** Зафиксировать goldens, latency и budgets; затем прогонять сопоставимую матрицу на каждом этапе.
- **Источники и права.** Текущая 0.2.0 · обычный токен и elevation только в VM.
- **Интеграция.** `internal/cli, internal/tui, internal/scan, internal/config, internal/report`. **Зависимости.** Нет позиции-предшественника.
- **Польза и стоимость.** Видимые сравнения p95 и real coverage, только test cost.
- **Безопасность и ложные срабатывания.** Санитизировать fixtures, команды управления остаются blocked.
- **Тест и критерий приёмки.** Схемы и exit codes соответствуют baseline, migration/backup and profile limits проходят, Linux 0.1.1 проверен отдельно.
- **Основания.** [Валидация](testing/VALIDATION.md)

### NACHT-R-007

**Конфигурация SCM в fallback** · P1 · Windows · PROPOSED

- **Состояние и ограничение.** Службы: WMI config и SCM status.
- **Изменение.** Нативно читать configuration per target в SCM, видимости и подтипы start раздельны.
- **Источники и права.** PV02 · enumerate и QUERY_CONFIG/STATUS.
- **Интеграция.** `internal/app/security_windows.go, internal/control`. **Зависимости.** NACHT-R-001, NACHT-R-004.
- **Польза и стоимость.** Сохранение config при недоступном WMI; O(visible services).
- **Безопасность и ложные срабатывания.** Trigger/manual и host binary vs ServiceDll.
- **Тест и критерий приёмки.** WMI failure fixture: доступный SCM даёт config, denied service scope сохраняется.
- **Основания.** [SCM/WMI](windows/SCM_TASKS_WMI.md) [W04] [W05] [W32]

### NACHT-R-008

**Покрытие задач и истории** · P1 · Windows · PROPOSED

- **Состояние и ограничение.** Task Scheduler COM и XML действия уже есть.
- **Изменение.** Показать completeness folder/action, использовать уже доступные и релевантные historical records.
- **Источники и права.** PV03 PV05 · ACL Task и Event Log.
- **Интеграция.** `internal/app/tasks_windows.go, internal/scan`. **Зависимости.** NACHT-R-001, NACHT-R-002.
- **Польза и стоимость.** Структурированные partial results; ограничить depth/count.
- **Безопасность и ложные срабатывания.** Не интерпретировать task XML или COM action как команду к запуску.
- **Тест и критерий приёмки.** Hidden/disabled/denied tests и известное событие регистрации не помечаются как состоявшееся выполнение.
- **Основания.** [SCM/задачи](windows/SCM_TASKS_WMI.md) [W06] [D30]

### NACHT-R-009

**Топология CPU, commit и DIMM** · P1 · Оборудование · PROPOSED

- **Состояние и ограничение.** CPU/RAM частично доступны, отдельный pagefile.
- **Изменение.** Добавить CPU group/cache, GetPerformanceInfo и доступный SMBIOS/CIM инвентарь.
- **Источники и права.** PV09 PV12 PV13 · текущий токен и namespace.
- **Интеграция.** `internal/telemetry, internal/app/providers.go`. **Зависимости.** NACHT-R-001, NACHT-R-004.
- **Польза и стоимость.** Расширить диагностику memory pressure, низкая стоимость статических queries.
- **Безопасность и ложные срабатывания.** Не хранить serial, не перепутать commit с usage.
- **Тест и критерий приёмки.** 64+ LP, VM, no pagefile, commit headroom и неизвестные DIMM fields.
- **Основания.** [Оборудование](hardware/HARDWARE_RESEARCH.md) [H01] [H05] [W30]

### NACHT-R-010

**DXGI идентичность и WDDM counters** · P1 · Оборудование · PROPOSED

- **Состояние и ограничение.** Display inventory и NVIDIA CSV.
- **Изменение.** DXGI/LUID + per-engine PDH scoped, dedicated/shared разделить.
- **Источники и права.** PV07 PV14 · counter ACL, поддерживаемая WDDM сессия.
- **Интеграция.** `internal/telemetry, internal/app/providers.go`. **Зависимости.** NACHT-R-001, NACHT-R-004.
- **Польза и стоимость.** Кросс-вендорные counters; дополнительные выборки.
- **Безопасность и ложные срабатывания.** Нельзя подменять VRAM budget процесса глобальной метрикой.
- **Тест и критерий приёмки.** Hybrid fixture без затирания адаптера; warm-up/unsupported и scope корректны.
- **Основания.** [CPU/GPU](hardware/CPU_GPU_SENSORS.md) [H08] [H09] [H28]

### NACHT-R-011

**PnP граф устройств и драйверов** · P1 · Оборудование · PROPOSED

- **Состояние и ограничение.** CIM классы и publisher/version пакетов.
- **Изменение.** SetupAPI/CM первичная identity, связки present devnode → service → package.
- **Источники и права.** PV10 · чтение Interface/property.
- **Интеграция.** `internal/app/inventory_windows.go, internal/telemetry`. **Зависимости.** NACHT-R-001, NACHT-R-004.
- **Польза и стоимость.** Точная диагностика периферии, ограниченные property batches.
- **Безопасность и ложные срабатывания.** Не путать installed с loaded; исключить serial по умолчанию.
- **Тест и критерий приёмки.** Hot unplug, signed catalog and stale devnode остаются разными.
- **Основания.** [Аппаратная диагностика](hardware/HARDWARE_RESEARCH.md) [W15] [S08]

### NACHT-R-012

**Идентичность томов, extents и индивидуальные health fields** · P1 · Storage · PROPOSED

- **Состояние и ограничение.** Mounted/usage и частичные extents, WMI counters.
- **Изменение.** Связать носители и volumes, добавить safe NVMe descriptor/health и Storage reliability по полям.
- **Источники и права.** PV17 · чтение handle, bus/driver ACL.
- **Интеграция.** `internal/telemetry, internal/app/scans_windows.go`. **Зависимости.** NACHT-R-001, NACHT-R-004, NACHT-R-011.
- **Польза и стоимость.** Реальные дополнительные health readings, лимит запросов на диск.
- **Безопасность и ложные срабатывания.** RAID/USB скрывают физический диск; no false SMART healthy.
- **Тест и критерий приёмки.** SATA/USB/NVMe/RAID fixtures, 128-bit parsing, correct multi-extents и partial per device.
- **Основания.** [Storage](hardware/STORAGE_NVME.md) [H16] [H17] [H22] [H25]

### NACHT-R-013

**Состояние ФС и Storage Spaces** · P1 · Storage · PROPOSED

- **Состояние и ограничение.** Filesystem type и WMI dirty indicator.
- **Изменение.** Читать подходящий dirty bit по volume GUID и уточнить топологию Spaces.
- **Источники и права.** PV17 PV25 · ACL ФС/read access.
- **Интеграция.** `internal/app/inventory_windows.go, internal/telemetry`. **Зависимости.** NACHT-R-001, NACHT-R-012.
- **Польза и стоимость.** Mount-only и реальный volume scope; средний setup.
- **Безопасность и ложные срабатывания.** Dirty не доказательство corruption, ReFS unsupported разделять.
- **Тест и критерий приёмки.** NTFS clean/dirty, ReFS, Spaces/shared pool, locked/denied и disjoint extents.
- **Основания.** [Windows](windows/WINDOWS_ARCHITECTURE.md) [W18] [W19] [W20] [G17]

### NACHT-R-014

**Windows Update history и servicing signals** · P1 · Health · PROPOSED

- **Состояние и ограничение.** Opt-in DISM/SFC, без WUA history.
- **Изменение.** Добавить local history по UpdateID/revision и bounded WU/servicing events.
- **Источники и права.** PV05 PV11 PV25 · история и ACL канала, servicing отдельно.
- **Интеграция.** `internal/app/inventory_windows.go, internal/scan, internal/report`. **Зависимости.** NACHT-R-001, NACHT-R-002, NACHT-R-004.
- **Польза и стоимость.** Дополнительные повторные сбои WU; bounded metadata.
- **Безопасность и ложные срабатывания.** Никаких запросов update network, CBS старого запуска не используем как текущий итог.
- **Тест и критерий приёмки.** Failure→retry→success отображаются хронологически и с reasoning; no network expected.
- **Основания.** [Системное здоровье](diagnostics/SYSTEM_HEALTH.md) [G01] [G06] [G18]

### NACHT-R-015

**Проверки повторных WER/WHEA/TDR** · P1 · Health · PROPOSED

- **Состояние и ограничение.** System/Application limited errors.
- **Изменение.** Кластеры по provider/schema/entity/window, результат с confidence.
- **Источники и права.** PV05 PV10 · channel ACL.
- **Интеграция.** `internal/app, internal/scan, internal/report`. **Зависимости.** NACHT-R-001, NACHT-R-002, NACHT-R-011.
- **Польза и стоимость.** Более понятные симптомы, O(n log n) bounded events.
- **Безопасность и ложные срабатывания.** Event 41 и WHEA другого устройства не причина.
- **Тест и критерий приёмки.** Benign maintenance, duplicate/rollover/reset и exact device join tests.
- **Основания.** [Системное здоровье](diagnostics/SYSTEM_HEALTH.md) [G04] [G05] [G07] [G14]

### NACHT-R-016

**MSIX/MSI inventory и context** · P1 · Software · PROPOSED

- **Состояние и ограничение.** Uninstall keys для доступных scope.
- **Изменение.** Подключить documented enumeration для selected scope, conservative dedup.
- **Источники и права.** PV01 PV21 · current-user/машинные ACL независимо.
- **Интеграция.** `internal/app/inventory_windows.go, internal/scan`. **Зависимости.** NACHT-R-001, NACHT-R-004.
- **Польза и стоимость.** Покрытие apps без listing in uninstall keys; пропорционально size.
- **Безопасность и ложные срабатывания.** Win32_Product side effects, scope чужих users не расширять.
- **Тест и критерий приёмки.** Пересечение MSI registry и MsiEnumProducts → одна идентичность, MSIX scope explicit.
- **Основания.** [Software](software/SOFTWARE_ECOSYSTEM.md) [S06] [S07] [S09] [S19]

### NACHT-R-017

**AV/Defender и firewall posture** · P1 · Безопасность · PROPOSED

- **Состояние и ограничение.** security.policy: UAC registry context.
- **Изменение.** WSC, Defender status и активные профили firewall как отдельные факты, доступные история и product evidence отдельно.
- **Источники и права.** PV05 PV23 PV26 · current-token, per-source ACL.
- **Интеграция.** `internal/app/security_windows.go, internal/security, internal/scan`. **Зависимости.** NACHT-R-001, NACHT-R-002.
- **Польза и стоимость.** Новые posture checks без обязательных deps, bounded queries.
- **Безопасность и ложные срабатывания.** Passive mode, third-party AV и firewall profiles; no simplification to off.
- **Тест и критерий приёмки.** Active/passive/third-party/unknown, domain/VM с разным ACL; no false high finding.
- **Основания.** [Защитные проверки](security/DEFENSIVE_SECURITY.md) [W33] [W34] [D13] [D26]

### NACHT-R-018

**Secure Boot, TPM и BitLocker posture** · P1 · Безопасность · PROPOSED

- **Состояние и ограничение.** Обособленных проверок нет в Windows scan registry.
- **Изменение.** Показать scoped Secure Boot, TPM presence/state и per-volume protection с причиной недостатка.
- **Источники и права.** PV24 · TBS, FVE namespace и UEFI privilege отдельно.
- **Интеграция.** `internal/app/security_windows.go, internal/scan, internal/report`. **Зависимости.** NACHT-R-001, NACHT-R-012.
- **Польза и стоимость.** Узнаваемые пробелы и защита тома; запросы по системе и N volumes.
- **Безопасность и ложные срабатывания.** Recovery keys не нужны, legacy BIOS and vTPM различны.
- **Тест и критерий приёмки.** fixture UEFI on/off/denied, legacy BIOS, TPM absent/vTPM, encrypted/suspended/converting.
- **Основания.** [Защитные проверки](security/DEFENSIVE_SECURITY.md) [D25] [D29] [H29]

### NACHT-R-019

**Профиль батареи и семантика мощности** · P1 · Оборудование · PROPOSED

- **Состояние и ограничение.** Существующий sensor JSON/vendor ограничен доступностью.
- **Изменение.** Добавить native power state и батарейные поля, где доступны и типизированы.
- **Источники и права.** PV19 · user-mode power status; deeper read ACL.
- **Интеграция.** `internal/telemetry, internal/app/providers.go`. **Зависимости.** NACHT-R-001.
- **Польза и стоимость.** Реальная видимость на ноутбуках, дешёвая при системном API.
- **Безопасность и ложные срабатывания.** Unknown percent vs no battery, sudden resume.
- **Тест и критерий приёмки.** AC/DC transitions, percentage unknown and no battery differentiated.
- **Основания.** [CPU/GPU](hardware/CPU_GPU_SENSORS.md) [H20] [H24]

### Wave 04 delivery

R020 and R021 are IMPLEMENTED and TESTED. R022 is IMPLEMENTED and TESTED for local file history with PARTIAL package attribution. R023 is PARTIAL for native cross-device attribution and TESTED on synthetic correlation gates. R024 is IMPLEMENTED and TESTED for the service, task and startup configuration rules. See the [Wave 04 implementation](../docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_04.md).

### NACHT-R-020

**Версионированный evidence, correlation и confidence** · P2 · Алгоритмы · PROPOSED

- **Состояние и ограничение.** Checks и findings по своим collect paths.
- **Изменение.** Reusable bounded normalized evidence с source and object identity; graph, conflicts, explanation.
- **Источники и права.** PV05 PV08 PV17 PV22 PV26 · соответствующий ACL.
- **Интеграция.** `internal/app, internal/scan, internal/security, internal/report`. **Зависимости.** NACHT-R-001, NACHT-R-002, NACHT-R-003, NACHT-R-005, NACHT-R-006.
- **Польза и стоимость.** Атрибуция и дедупликация, controlled O(n log n).
- **Безопасность и ложные срабатывания.** Удержание sensitive fields и lookup limits.
- **Тест и критерий приёмки.** Anti-reuse, wrapper-dedup, denied evidence abstain, память ограничена по окну, схема совместима.
- **Основания.** [Алгоритмы](algorithms/ALGORITHM_RESEARCH.md) [D14] [W22]

### NACHT-R-021

**Базовые линии и стабильные отклонения ресурсов** · P2 · Алгоритмы · PROPOSED

- **Состояние и ограничение.** Короткие resource checks по точкам.
- **Изменение.** Версионировать baseline локально, детектировать устойчивые CPU/memory/IO/handle trends по профилю.
- **Источники и права.** PV07 PV08 PV09 · current-token, counters query.
- **Интеграция.** `internal/app/scans_windows.go, internal/scan, internal/report, internal/config`. **Зависимости.** NACHT-R-001, NACHT-R-006, NACHT-R-009, NACHT-R-020.
- **Польза и стоимость.** Дополнительные trends при контролируемой history, capped memory/disk.
- **Безопасность и ложные срабатывания.** Warm-up, maintenance, drift и режимы питания.
- **Тест и критерий приёмки.** Deterministic gap/history tests, benign holdout precision, лимиты retention и записей проверены.
- **Основания.** [Алгоритмы](algorithms/TEMPORAL_ANOMALY.md) [G11] [G12]

### NACHT-R-022

**Локальная репутация приложений** · P2 · Алгоритмы · PROPOSED

- **Состояние и ограничение.** Windows signatures и bounded hashes в отдельных checks.
- **Изменение.** Локальный проверяемый catalog exact matches с version/provenance, состояние unknown сохранять.
- **Источники и права.** PV22 PV21 · file & package ACL.
- **Интеграция.** `internal/security, internal/scan, internal/report`. **Зависимости.** NACHT-R-005, NACHT-R-016, NACHT-R-020.
- **Польза и стоимость.** Объяснимая file identity, budget CPU/disk по хэшу.
- **Безопасность и ложные срабатывания.** Unsigned и новый SHA-256 не finding сами по себе, no automatic uploads.
- **Тест и критерий приёмки.** Unsigned benign и replaced file fixtures, digest exact reproducibility, offline verified.
- **Основания.** [Репутация](algorithms/SOFTWARE_REPUTATION.md) [S04] [S11]

### NACHT-R-023

**Root-cause candidates по компонентам** · P2 · Алгоритмы · PROPOSED

- **Состояние и ограничение.** Многие симптомы выдаются отдельными результатами.
- **Изменение.** Проверять время и identity, ранжировать причины с контрсвидетельствами, выводить неопределённость.
- **Источники и права.** PV05 PV09 PV10 PV17 · существующие privileges источников.
- **Интеграция.** `internal/app, internal/scan, internal/report`. **Зависимости.** NACHT-R-012, NACHT-R-015, NACHT-R-020.
- **Польза и стоимость.** Связанные diagnostics без expensive global search.
- **Безопасность и ложные срабатывания.** Корреляции и единичный reboot сами по себе не причинность.
- **Тест и критерий приёмки.** Близкое событие другого устройства не атрибутируется; поддержка 2+ alternative hypotheses.
- **Основания.** [Причинная корреляция](algorithms/ROOT_CAUSE_CORRELATION.md) [G05] [D14]

### NACHT-R-024

**Версионированные защитные проверки поведения** · P2 · Безопасность · PROPOSED

- **Состояние и ограничение.** Метаданные, стартап inventory и отдельные правила.
- **Изменение.** Режим observation, finding и abstain с evidence preconditions и локальными clean fixtures.
- **Источники и права.** PV03 PV05 PV08 PV20 PV23 PV26 · per-source ACL.
- **Интеграция.** `internal/security, internal/scan, internal/report`. **Зависимости.** NACHT-R-002, NACHT-R-003, NACHT-R-005, NACHT-R-017, NACHT-R-020.
- **Польза и стоимость.** Чёткое покрытие и меньше FP; добавляется bounded scan workload.
- **Безопасность и ложные срабатывания.** Детект не обещает полноту, no real samples or response actions.
- **Тест и критерий приёмки.** No findings solely on weak signals, rule validation, bounded synthetic replay + benign holdout.
- **Основания.** [Защитные правила](algorithms/DEFENSIVE_DETECTION.md) [D01] [D12] [D13]

### NACHT-R-025

**Опциональная vendor GPU telemetry** · P1 (Wave 05) · Оборудование · PARTIAL

- **Состояние Wave 05.** NVML работает через System32, CUDA UUID/LUID подтверждён на RTX 5050. NVIDIA CSV остаётся дополнительным источником. AMD и Intel используют доступные поля WDDM. Прямые ADLX/IGCL и проверка на гибридной системе открыты. [Спецификация](../docs/architecture/nacht-0.3.0/implementation/GPU_TELEMETRY_SPECIFICATION.md)
- **Изменение.** Исследовать ADLX/IGCL/NVML через read-only capability probe per device/field.
- **Источники и права.** PV15 · уже доступный SDK/driver, read rights.
- **Интеграция.** `internal/telemetry, internal/app/providers.go`. **Зависимости.** NACHT-R-010.
- **Польза и стоимость.** Сенсоры/clock/power по поддержке, отдельные timeout budgets.
- **Безопасность и ложные срабатывания.** Точное соответствие LUID/vendor UUID, no vendor installs/dependencies.
- **Тест и критерий приёмки.** Per-vendor matrix, injected loader failure, wrong adapter never gets samples.
- **Основания.** [CPU/GPU](hardware/CPU_GPU_SENSORS.md) [H10] [H11] [H12]

### NACHT-R-026

**Разбор выбранного EVTX/ETL/USN и неполного журнала** · P3 · Форензика · PROPOSED

- **Состояние и ограничение.** Ограниченный системный event query; no general import.
- **Изменение.** Сделать прототип bounded offline metadata/timeline с явно заданным scope.
- **Источники и права.** PV05 PV06 PV27 · файл/volume ACL.
- **Интеграция.** `internal/app, internal/scan, internal/report`. **Зависимости.** NACHT-R-002, NACHT-R-020.
- **Польза и стоимость.** Дополнительная история при её наличии; CPU/disk для bounded parsing.
- **Безопасность и ложные срабатывания.** Без raw unknown content, цепочка provenance, минимум данных.
- **Тест и критерий приёмки.** Запись trace loss/USN reset, repeated import dedup, malformed offsets/quota и отсутствие доступа.
- **Основания.** [Форензика](forensics/DIGITAL_FORENSICS.md) [W10] [D14] [D22] [D23]

### NACHT-R-027

**Лабораторные CPU/OEM, SATA bridge и ARM64** · P3 · Платформа · PROPOSED

- **Состояние и ограничение.** Частичный sensor/volume coverage; без утверждённого ARM64 target.
- **Изменение.** Проверить provider support, семантику поля, ограничения SDK/драйвера и поставку.
- **Источники и права.** PV16 PV18 · лабораторный ACL, поставщик.
- **Интеграция.** `internal/telemetry, platform build boundaries`. **Зависимости.** NACHT-R-009, NACHT-R-012.
- **Польза и стоимость.** Установить применимость; время стендов и валидации.
- **Безопасность и ложные срабатывания.** Нет неподдерживаемой подстановки, оценить EULA/driver changes.
- **Тест и критерий приёмки.** Опубликована измеренная матрица per-device/architecture и список API, которые не проходят gate.
- **Основания.** [Hardware](hardware/HARDWARE_RESEARCH.md) [H13] [H14] [H15] [H19] [H30]

### NACHT-R-028

**Оценка YARA и Sigma import** · P3 · Правила · PROPOSED

- **Состояние и ограничение.** Внешние обязательные runtime отсутствуют.
- **Изменение.** Сравнить узкий статический rule import с native typed checks, лицензии и ограничения parser.
- **Источники и права.** Локальные synthetic bytes/EVTX fixtures · read only.
- **Интеграция.** `internal/security, отдельный слой schema only after design`. **Зависимости.** NACHT-R-020, NACHT-R-024.
- **Польза и стоимость.** Возможность повторного использования проверенных rules; benchmark latency/memory.
- **Безопасность и ложные срабатывания.** Проверить license rule versus engine, explicit limits на правила и payload.
- **Тест и критерий приёмки.** Schema tests, unsupported dialect explicit, licence recorded, измерить FP/cost, независимость базовой функциональности.
- **Основания.** [Технологии обнаружения](security/DETECTION_TECHNOLOGIES.md) [D17] [D18] [D19] [D20] [D21]

## Связанные документы

[Дорожная карта](architecture/ROADMAP_030.md) · [Карта покрытия](04_COVERAGE_MATRIX.md) · [Handoff](01_AGENT_HANDOFF.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D14] · NIST SP 800-86 digital forensics guide
- [D17] · YARA writing rules
- [D18] · YARA source and BSD-3-Clause license
- [D19] · Sigma rule specification
- [D20] · Sigma correlation specification
- [D21] · SigmaHQ rules collection and license
- [D22] · Change journals
- [D23] · EvtExportLog
- [D25] · Secure Boot and Trusted Boot
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D29] · Win32_EncryptableVolume
- [D30] · Security audit event 4698
- [G01] · DISM Repair a Windows Image
- [G04] · Windows Hardware Error Architecture
- [G05] · Advanced troubleshooting for Event ID 41
- [G06] · WUA IUpdateSearcher QueryHistory
- [G07] · Windows Error Reporting
- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [G14] · WDDM Timeout Detection and Recovery
- [G17] · FSCTL_IS_VOLUME_DIRTY driver contract
- [G18] · Windows Update log files
- [H01] · GetLogicalProcessorInformationEx
- [H05] · GetSystemFirmwareTable
- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [H09] · DXGI_ADAPTER_DESC3
- [H10] · NVML Device Queries
- [H11] · AMD ADLX performance monitoring
- [H12] · Intel Graphics Control Library
- [H13] · AMD uProf
- [H14] · Intel Performance Counter Monitor
- [H15] · Arm WindowsPerf documentation
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H19] · IOCTL_ATA_PASS_THROUGH
- [H20] · Battery information
- [H22] · Disk extents IOCTL
- [H24] · System power status
- [H25] · NVMe specifications
- [H28] · GPUs in Task Manager
- [H29] · Tbsi_GetDeviceInfo
- [H30] · Develop for Windows on Arm
- [S04] · WinVerifyTrust
- [S06] · Windows Installer uninstall registry key
- [S07] · PackageManager FindPackagesForUser
- [S08] · Components of a driver package
- [S09] · Win32_Product side effects
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [S19] · MsiEnumProductsExW
- [W04] · Service security and access rights
- [W05] · EnumServicesStatusExW
- [W06] · Task Scheduler 2.0 interfaces
- [W07] · Access to WMI namespaces
- [W08] · EvtQuery
- [W09] · EvtRender
- [W10] · About Event Tracing
- [W15] · Device interface enumeration
- [W18] · File system functionality comparison
- [W19] · ReFS overview
- [W20] · Storage Spaces overview
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W23] · GetExtendedTcpTable
- [W27] · GetExtendedUdpTable
- [W30] · PERFORMANCE_INFORMATION
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D01]: https://attack.mitre.org/detectionstrategies/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D17]: https://yara.readthedocs.io/en/stable/writingrules.html
[D18]: https://github.com/VirusTotal/yara
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[D20]: https://sigmahq.io/sigma-specification/specification/sigma-correlation-rules-specification.html
[D21]: https://github.com/SigmaHQ/sigma
[D22]: https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals
[D23]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtexportlog
[D25]: https://learn.microsoft.com/en-us/windows/security/operating-system-security/system-security/secure-the-windows-10-boot-process
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D29]: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[G01]: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/repair-a-windows-image?view=windows-11
[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[G07]: https://learn.microsoft.com/en-us/windows/win32/wer/windows-error-reporting
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[G14]: https://learn.microsoft.com/en-us/windows-hardware/drivers/display/timeout-detection-and-recovery
[G17]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ifs/fsctl-is-volume-dirty
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[H01]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
[H05]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemfirmwaretable
[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[H09]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_6/ns-dxgi1_6-dxgi_adapter_desc3
[H10]: https://docs.nvidia.com/deploy/nvml-api/latest/api/group__nvmlDeviceQueries.html
[H11]: https://gpuopen.com/manuals/adlx/adlx-sdk-references/adlx-interfaces/performance-monitoring/iadlxperformancemonitoringservices/
[H12]: https://github.com/intel/drivers.gpu.control-library
[H13]: https://www.amd.com/en/developer/uprof.html
[H14]: https://github.com/intel/pcm
[H15]: https://learn.arm.com/install-guides/wperf/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H19]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddscsi/ni-ntddscsi-ioctl_ata_pass_through
[H20]: https://learn.microsoft.com/en-us/windows/win32/power/battery-information
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H24]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getsystempowerstatus
[H25]: https://nvmexpress.org/specifications/
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[H29]: https://learn.microsoft.com/en-us/windows/win32/api/tbs/nf-tbs-tbsi_getdeviceinfo
[H30]: https://learn.microsoft.com/en-us/windows/arm/overview
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S06]: https://learn.microsoft.com/en-us/windows/win32/msi/uninstall-registry-key
[S07]: https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[S09]: https://learn.microsoft.com/en-us/troubleshoot/windows-server/admin-development/windows-installer-reconfigured-all-applications
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[S19]: https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msienumproductsexw
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W05]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-enumservicesstatusexw
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W07]: https://learn.microsoft.com/en-us/windows/win32/wmisdk/access-to-wmi-namespaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W10]: https://learn.microsoft.com/en-us/windows/win32/etw/about-event-tracing
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W18]: https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison
[W19]: https://learn.microsoft.com/en-us/windows-server/storage/refs/refs-overview
[W20]: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W23]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable
[W27]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedudptable
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2
