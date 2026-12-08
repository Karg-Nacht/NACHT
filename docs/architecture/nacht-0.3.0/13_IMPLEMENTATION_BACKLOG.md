# 13 · Реестр реализации

Записи R006, R001 и R004 обновлены после Wave 01. Остальные задачи имеют статус **PROPOSED**. Полный формат применяется к утверждённому проектному объёму 0.3.0. Файлы ниже указывают места реализации или предстоящих изменений. Числа и эксперименты берутся из [бюджетов](09_PERFORMANCE_AND_RELIABILITY.md) и [гейтов](11_TESTING_AND_VALIDATION.md). Порядок реализации и зависимости описаны в [дорожной карте](12_RELEASE_ROADMAP.md). Остальные ID имеют условия пересмотра в конце реестра.

## NACHT-R-006

**ID:** NACHT-R-006  
**Status:** IMPLEMENTED · TESTED · VERIFIED на Windows 11 build 26200 с обычным токеном. Расширенная матрица стендов остаётся UNVERIFIED. [Baseline](implementation/BASELINE_REPORT.md) · [Test matrix](implementation/TEST_MATRIX.md)

**Title:** Зафиксировать контракты и измеряемый baseline  
**Priority:** P0 · 0.3.0  
**Subsystem:** QA, CLI, Linux, release  
**Research references:** [Validation](../../../research/testing/VALIDATION.md) · [Compatibility](10_DATA_AND_COMPATIBILITY.md)  
**Existing implementation:** Cobra CLI, 7 профилей, 23 checks. Windows config v2, Linux v1. Portable/CI/MSI.  
**Current limitation:** Git metadata отсутствуют. Исходный Windows binary воспроизведён по SHA-256. Парные замеры и ограничения зафиксированы в baseline, Linux runtime BLOCKED.  
**Architectural decision:** Хэши, v0 shape goldens, command transcripts, лабораторный protocol перед изменениями.  
**Affected files:** `internal/cli/*test.go`, `internal/scan/scan_test.go`, `internal/config/*test.go`, `internal/report/report_test.go`, `cmd/nacht/conpty_windows_test.go`. При необходимости отдельные test-only fixtures.  
**Existing interfaces:** `cli.Run`, `Engine.Scope`, `Bootstrap`, `Store.Load` и Linux platform wiring.  
**New interfaces or structures:** Тестовый manifest с version, snapshot hash, OS/token/hardware/profile/config/time window. Production API без изменений.  
**Dependencies:** Нет.  
**Prerequisites:** Читаемые артефакты и исходники, отдельные test state и lab VM.  
**Data flow:** Baseline portable/source → paired profile/protocol → goldens и измерения.  
**Provider requirements:** Записать установленные optional providers и закрепить их для парных опытов.  
**Permission requirements:** Standard как нормальный запуск. Elevated в отдельной лабораторной серии.  
**Performance budget:** ≥30 сопоставимых запусков для стартовой p95 оценки. Quick threshold 1.2× после измерения.  
**Privacy requirements:** Goldens из synthetic/test profile, scrub process/user IDs и timestamps.  
**Security considerations:** Никаких remediation paths, clean test configuration и изоляция MSI опытов.  
**Failure behaviour:** Фиксировать неуспех, command code и окружение. Недоступные пробы — UNVERIFIED.  
**Fallback behaviour:** При неизвестном происхождении portable baseline сохранить отдельный source snapshot и artifact линия.  
**Partial-result behaviour:** Зафиксировать completed checks при cancel, replay corrupt/incomplete history.  
**Testing strategy:** Матрица source/artifact, standard/elevated, Windows/Linux, fresh/migrated state.  
**Regression tests:** CLI/test/vet/race, профили, TOML migration/backup, default JSON, TUI/portable entrypoint.  
**Acceptance criteria:** Baseline inventory и test corpus воспроизводятся, counts и форму сверяют автоматически.  
**Definition of Done:** Хэши, команды и schema goldens сохранены. Незакрытые матрицы имеют владельца и конкретный опыт.

## NACHT-R-001

**ID:** NACHT-R-001  
**Status:** IMPLEMENTED · TESTED · PARTIAL по полному архитектурному объёму. Реализованы фиксированный manifest, типизированные причины, раздельные показатели охвата и evidence-v1 на Windows. [Wave 01](implementation/IMPLEMENTATION_WAVE_01.md) · [Limitations](implementation/KNOWN_LIMITATIONS.md)

**Title:** Типизированные наблюдения и полнота  
**Priority:** P0 · 0.3.0  
**Subsystem:** Core, scan, evidence  
**Research references:** [Coverage](../../../research/algorithms/COVERAGE_INTELLIGENCE.md) · [Model](03_EVIDENCE_AND_IDENTITY.md)  
**Existing implementation:** `core.Sample/Assessment` и `scan.Result/Evidence` имеют статусы и строковые причины.  
**Current limitation:** У старых записей нет типизированных исходов. Wave 01 покрывает execution, поля Registry, доступность пути текущего процесса и четыре семейства endpoints. Идентификаторы объектов, полные интервалы и native attempt links остаются в последующих работах.  
**Architectural decision:** Freeze expected manifest, typed observation/attempt, separate v0 projection.  
**Affected files:** `internal/core/registry.go`, `internal/app/providers.go`, `internal/app/scans_windows.go`, `internal/scan/scan.go`, `internal/report/report.go`. Windows-only registry manifest.  
**Existing interfaces:** `Registry.Poll/Capabilities`, `Check.Run`, `Engine.Scope`, `report.Clean`.  
**New interfaces or structures:** `Field, Attempt, Observation, MissingReason, ExpectedSlot, Coverage`. Internal scan context.  
**Dependencies:** R006.  
**Prerequisites:** Registered IDs, field descriptors и профили из 05.  
**Data flow:** Plan manifest → adapters → normalize → field outcomes → coverage and legacy view.  
**Provider requirements:** Source family, scope/window, finite/valid typed values.  
**Permission requirements:** Измеренный current token и operation-specific result.  
**Performance budget:** O(F+R), allocations capped per run. Аналитика quick ≤50 ms initial ceiling.  
**Privacy requirements:** Allowlist и sensitivity tag registry, null for missing, privacy before outputs.  
**Security considerations:** Reason codes валидируются, неизвестная применимость сохранена.  
**Failure behaviour:** Фиксировать typed reason, не превращать пропуски в ноль.  
**Fallback behaviour:** Только field-compatible path через registry. Attempts attached.  
**Partial-result behaviour:** Сохранять observed slots и completeness enumeration отдельно.  
**Testing strategy:** Eligible/denied/absent/stale/open/partial fixtures, coverage invariants.  
**Regression tests:** Legacy scope, order и JSON shape. Linux platform test.  
**Acceptance criteria:** 100% missing имеет reason. O≤A. Удаление попытки не улучшает coverage. V0 shape frozen.  
**Definition of Done:** Согласованный field manifest и projection готовы для R002–R005.

## NACHT-R-004

**ID:** NACHT-R-004  
**Status:** IMPLEMENTED · TESTED · PARTIAL. Ограничены активные и ожидающие вызовы, проверены отмена и storm fixtures. Инструментальный race test BLOCKED. [Test matrix](implementation/TEST_MATRIX.md) · [Limitations](implementation/KNOWN_LIMITATIONS.md)

**Title:** Ограничить нативное ожидание и заморозить partial  
**Priority:** P0 · 0.3.0  
**Subsystem:** Core, scan, Win32/COM  
**Research references:** [Windows adapters](../../../research/windows/SCM_TASKS_WMI.md) · [Budgets](09_PERFORMANCE_AND_RELIABILITY.md)  
**Existing implementation:** Registry удерживает worker при timeout. Engine имеет slots/check guard. WMI calls синхронные.  
**Current limitation:** Неотменяемый вызов удерживает слот до выхода. Engine сохраняет принятые результаты и опубликованные checkpoints. Парные измерения выявили увеличение времени Security при последовательной обработке file/trust.  
**Architectural decision:** Общий Core admission с lane caps, native ownership, append-only batches и cutoff.  
**Affected files:** `internal/core/registry.go`, `internal/scan/scan.go`, `internal/app/providers.go`, `internal/app/tasks_windows.go`, `internal/app/scans_windows.go`, `internal/localexec/output.go`.  
**Existing interfaces:** `Provider.Probe/Collect`, `Registry.Poll`, `Engine.Run` и progress.  
**New interfaces or structures:** Scoped sink, lane admission, attempt generation и immutable published snapshot.  
**Dependencies:** R001.  
**Prerequisites:** Снять baseline latency и documented thread semantics для каждого adapter.  
**Data flow:** Queue → call on owner → accepted batches → deadline/cutoff → partial report.  
**Provider requirements:** Mixed cancellation styles. Explicit capabilities для client cancellation.  
**Permission requirements:** Текущий токен, IO cleanup собственных процессов/handles.  
**Performance budget:** COM slow lanes ≤2, per-family orphan ≤1, bounded queue. Final drain separate.  
**Privacy requirements:** Обрезанные errors и safe codes, no raw command output retention.  
**Security considerations:** Не выгружать native handles из owner. Backoff after stall, никаких retries того же in-flight.  
**Failure behaviour:** Timeout/queue overflow помечаются, завершённые проверки доступны.  
**Fallback behaviour:** Учитывать только семантически совместимый свободный route.  
**Partial-result behaviour:** Данные, принятые до cutoff, замораживаются. Поздние результаты не редактируют record.  
**Testing strategy:** Fake stuck provider, panic, concurrent waiters, cancellation and closed communication.  
**Regression tests:** Existing Registry timeout/isolation, scan bounded slots, race/determinism и ConPTY cancel.  
**Acceptance criteria:** Configured concurrency ceilings доказаны, fast providers продолжают работу, final partial persist.  
**Definition of Done:** Матрица профиля и native ownership записана, нет регрессий baseline.

## NACHT-R-002

**Status.** IMPLEMENTED · TESTED · VERIFIED on Windows 11 build 26200 with a standard token. Elevated and alternate-build validation is UNVERIFIED. [Event Log validation](implementation/EVENT_LOG_VALIDATION.md)

**ID:** NACHT-R-002

**Title:** Собирать события через native Event Log  
**Priority:** P0 · 0.3.0  
**Subsystem:** Windows diagnostics  
**Research references:** [Event Log](../../../research/windows/EVENT_LOG_ETW_PDH.md) · [Providers](04_PROVIDER_ARCHITECTURE.md)  
**Existing implementation:** `scanEvents` использует `wevtutil qe` System/Application с XML.  
**Current limitation:** Грубый итог маскирует ACL, log gaps, cutoff и per-channel completeness.  
**Architectural decision:** В том же check зарегистрировать локальный EvtQuery adapter, per-channel projections и анализ окна.  
**Affected files:** `internal/app/inventory_windows.go`, `internal/app/scans_windows.go`, `internal/app/providers.go`, новый Windows adapter в app.  
**Existing interfaces:** `scanEvents`, `systemUtility`, `eventHeader`, `inventory`.  
**New interfaces or structures:** `ChannelOutcome, EventEnvelope, QueryWindow`.  
**Dependencies:** R001, R004.  
**Prerequisites:** Owner-thread experiment и native/wrapper closed fixture.  
**Data flow:** Check query → Core → channel query → normalized event refs и attempts.  
**Provider requirements:** EvtQuery/Next/Render/Close, fallback v0 XML по той же семантике.  
**Permission requirements:** Фактический channel ACL и видимое retention окно.  
**Performance budget:** 2 s/channel, legacy 7 d и 30 newest errors/channel. R015 enrichment caps из 09.  
**Privacy requirements:** Event metadata allowlist, без messages, full XML и event-payload PII.  
**Security considerations:** Только локальные журналы. Запрет изменения каналов и audit policy.  
**Failure behaviour:** Denied/disabled/missing/stale/malformed различаются по каналу.  
**Fallback behaviour:** Системный wrapper only same filter/scope, одна source family.  
**Partial-result behaviour:** Оставить успешные каналы и принятые batches при отказе других.  
**Testing strategy:** Fixtures empty, denied, overflow, clear/rollover, clock changes, wrapper equivalence.  
**Regression tests:** Default JSON eventHeader, existing event order и partial behaviour.  
**Acceptance criteria:** Совпадающий исходный фильтр, no false clean, handles закрываются на owner.  
**Definition of Done:** Опубликованы fixtures, window semantics и канал/token matrix.

## NACHT-R-003

**Status.** IMPLEMENTED · TESTED · VERIFIED on Windows 11 build 26200 with a standard token. Elevated and alternate-build validation is UNVERIFIED. [Process identity validation](implementation/PROCESS_IDENTITY_VALIDATION.md)

**ID:** NACHT-R-003

**Title:** Привязать TCP/UDP к устойчивому ProcessRef  
**Priority:** P0 · 0.3.0  
**Subsystem:** Network, processes  
**Research references:** [Windows architecture](../../../research/windows/WINDOWS_ARCHITECTURE.md) · [Identity](03_EVIDENCE_AND_IDENTITY.md)  
**Existing implementation:** Native endpoint tables и PID enrichment, shared Process list.  
**Current limitation:** PID reuse и разный age snapshots могут дать неверного владельца.  
**Architectural decision:** Время создания и boot/snapshot epoch, bracket owner lifetime каждого семейства.  
**Affected files:** `internal/app/network_windows.go`, `internal/processes/platform_windows.go`, `internal/app/scans_windows.go`, `internal/scan/scan.go`.  
**Existing interfaces:** `App.endpoints`, `endpointTable/decodeEndpoints`, `App.scanEndpoints`.  
**New interfaces or structures:** `ProcessRef, EndpointFamilyOutcome, CaptureWindow`.  
**Dependencies:** R001, R004.  
**Prerequisites:** Test fixtures reused PID, exited/PPL, ephemeral boot fallback.  
**Data flow:** Process before → native AF table → process after → exact or unbound owner.  
**Provider requirements:** Windows IP Helper x64 and GetProcessTimes, stable bounded cache.  
**Permission requirements:** PROCESS_QUERY_LIMITED_INFORMATION per handle, без повышения.  
**Performance budget:** 2 s/family ceiling, max 4096 process identities и v0 endpoint cap.  
**Privacy requirements:** Scoped allowlist endpoint/context, без remote resolution или raw command line.  
**Security considerations:** Validate sizes/ABI, reuse/clock/namespace safeguards.  
**Failure behaviour:** Валидные endpoint rows остаются. Owner field = unknown/restricted.  
**Fallback behaviour:** Без exact time tuple — только v0 PID presentation и explicit v1 unbound.  
**Partial-result behaviour:** Семейства независимы, UDP local bind без synthetic remote.  
**Testing strategy:** Reused PID before/during/after, IPv6 scope, TCP/UDP, malformed buffers.  
**Regression tests:** Legacy field names/ports/result count, Network/Security scopes.  
**Acceptance criteria:** 0 incorrect exact joins. 4 family outcomes. Stale cache has actual observation age.  
**Definition of Done:** IPv4/IPv6 fixtures и controlled Windows repro зафиксированы.

## NACHT-R-005

**ID:** NACHT-R-005

**Title:** Объединить snapshot файла и offline trust  
**Priority:** P0 · 0.3.0  
**Subsystem:** Security and file identity  
**Research references:** [Authenticode](../../../research/software/AUTHENTICODE_PE.md) · [Security](06_SECURITY_INSPECTOR.md)  
**Existing implementation:** `InspectFile` делает PE/hash, WinVerifyTrust embedded/catalog и stat check.  
**Current limitation:** Path/link race, повторная inspection из нескольких checks, неполное описание trust policy.  
**Architectural decision:** Per-run cache по проверенной identity и metadata с no-follow и final-path validation.  
**Affected files:** `internal/security/file_windows.go`, `internal/app/security_windows.go`, `internal/report/report.go`.  
**Existing interfaces:** `InspectFile`, `security.File`, `securityInventory`.  
**New interfaces or structures:** `FileRef, FileSnapshot, OfflineTrustPolicy, InspectionCache`.  
**Dependencies:** R001, R004.  
**Prerequisites:** Read-only raw file fixtures и доказанный Windows no-follow path strategy.  
**Data flow:** Target → bounded handle inspection → stat/ID repeat → normalized trust/hash evidence.  
**Provider requirements:** Embedded и catalog verify/close. Sha256 streaming, code domain retained.  
**Permission requirements:** Minimum read access к local fixed file. Skip protected/remote/reparse.  
**Performance budget:** Per-file cfg cap, 2 s candidate work, ≤256 distinct objects, aggregate limits из 09.  
**Privacy requirements:** Пути/пользователи в legacy redaction и v1 pseudonymization, без egress.  
**Security considerations:** Offline cache only, no revocation verification explicit, raced result invalidated.  
**Failure behaviour:** Unknown/denied/unsupported/race раздельно, no fallback on incompatible target.  
**Fallback behaviour:** Catalogue only under policy when applicable. Digest only как identity, trust unknown.  
**Partial-result behaviour:** Поддерживать отдельный результат для stat, hash и signature, кроме invalidated path attribution.  
**Testing strategy:** Embedded/catalog/unsigned/tamper/race/hardlink/reparse/egress fixtures.  
**Regression tests:** Existing rule IDs/fingerprints, reports.Redact, Security scope.  
**Acceptance criteria:** Replacement/race не поддерживает finding. Same file same policy dedup. No leaked handles.  
**Definition of Done:** Проверен offline/no egress и все test branches release native trust state.

## NACHT-R-007

**Wave 03:** IMPLEMENTED · PARTIAL. Нативная конфигурация SCM доступна под обычным токеном. Сценарий отказа WMI с успешным ответом SCM требует контролируемого стенда. [Проверка](implementation/SYSTEM_INVENTORY_VALIDATION.md)

**ID:** NACHT-R-007

**Title:** Дополнить ограниченный native SCM fallback конфигурацией  
**Priority:** P1 · 0.3.0  
**Subsystem:** Startup services  
**Research references:** [SCM](../../../research/windows/SCM_TASKS_WMI.md) · [Provider architecture](04_PROVIDER_ARCHITECTURE.md)  
**Existing implementation:** `scanServices` использует WMI и SCM state/PID fallback.  
**Current limitation:** При доступном SCM с отказом WMI теряются configuration fields.  
**Architectural decision:** В существующем source path добавить QueryServiceConfigW per service и shared identity.  
**Affected files:** `internal/app/security_windows.go`, `internal/control/platform_windows.go`, `internal/app/providers.go`.  
**Existing interfaces:** `App.Services`, `scanServices`, `security.Object`.  
**New interfaces or structures:** ServiceConfig field descriptors, typed access by service key.  
**Dependencies:** R001, R004.  
**Prerequisites:** Cross-check WMI start/type/path on same SCM object build/token.  
**Data flow:** Services check → WMI/SCM selection → service fields and typed limitations.  
**Provider requirements:** Query config and state separately. Query buffers bounded.  
**Permission requirements:** Enumerate SCM and SERVICE_QUERY_CONFIG minimal per object.  
**Performance budget:** 2 s batch and existing check timeout. Cap by current inventory plus gaps.  
**Privacy requirements:** Raw path and run-as scope cleaned, no arguments persisted v1.  
**Security considerations:** Read-only access masks. Manual or trigger-start not classified as defective.  
**Failure behaviour:** Map denied/busy service with actual code.  
**Fallback behaviour:** Only overlapping start type/type/path from permitted path.  
**Partial-result behaviour:** Successful services available despite per-item failures.  
**Testing strategy:** Mock WMI fail/partial, SCM denied/current op, shared-process service.  
**Regression tests:** Startup/Security legacy Check IDs and security privacy.  
**Acceptance criteria:** SCM usable config survives WMI loss. Denied attrs remain gaps.  
**Definition of Done:** Windows permissions, matrix and config-fallback projection verified.

## NACHT-R-008

**Wave 03:** IMPLEMENTED · PARTIAL. Наблюдения задач и неполного обхода получены. Исполнение по отключённому Operational-журналу остаётся UNVERIFIED. [Проверка](implementation/SYSTEM_INVENTORY_VALIDATION.md)

**ID:** NACHT-R-008

**Title:** Объяснить охват задач и добавить bounded task history  
**Priority:** P1 · 0.3.0, видимые папки и окна  
**Subsystem:** Task Scheduler  
**Research references:** [Task Scheduler](../../../research/windows/SCM_TASKS_WMI.md) · [Diagnostics](05_DIAGNOSTIC_ENGINE.md)  
**Existing implementation:** COM traversal with hidden tasks plus schtasks fallback.  
**Current limitation:** Доступные папки и неполнота не имеют отдельного результата. Events не коррелируются.  
**Architectural decision:** Покрытие per folder/action, R002 operational channel для ограниченной истории по task path.  
**Affected files:** `internal/app/tasks_windows.go`, `internal/app/providers.go`, R002 Windows adapter.  
**Existing interfaces:** `scanTasks`, `collectTaskScheduler`, `visitTaskFolder`.  
**New interfaces or structures:** FolderOutcome, TaskRef и TaskEventContext.  
**Dependencies:** R001, R002, R004.  
**Prerequisites:** Карта Task Scheduler event versions и owner-thread behavior.  
**Data flow:** Task inventory → exact task path → bounded optional event slice with scope.  
**Provider requirements:** COM native, validated schtasks wrapper for available equivalent fields.  
**Permission requirements:** Folder/task access и Event Log channel independent.  
**Performance budget:** ≤4 s task COM attempt. Caps traversal и R002 events.  
**Privacy requirements:** Allowlist action type and context, full arguments/principal removed by v1 policy.  
**Security considerations:** Preserve disabled/hidden states and avoid attributing job runs from registration.  
**Failure behaviour:** Denied child/folder separately, invalid XML not complete.  
**Fallback behaviour:** Wrapper can supply known visible fields only.  
**Partial-result behaviour:** Return siblings before stop and unknown subtree extent.  
**Testing strategy:** Hidden/disabled/denied, retry and actual execution vs registration fixtures.  
**Regression tests:** Custom/Startup scope, parser output, cancellation and v0 format.  
**Acceptance criteria:** Valid visible tasks stay, exact history attached, no false coverage on denied folder.  
**Definition of Done:** Folder outcomes and task-event schema fixture reviewed with standard token.

## NACHT-R-009

**Wave 03:** IMPLEMENTED · VERIFIED на текущем хосте. Топология с двумя группами и некорректные данные прошивки проверены на фикстурах. [Проверка](implementation/HARDWARE_DIAGNOSTICS_VALIDATION.md)

**ID:** NACHT-R-009

**Title:** Показать CPU topology и Windows commit  
**Priority:** P1 · 0.3.0, CPU/commit  
**Subsystem:** Hardware telemetry  
**Research references:** [Hardware](../../../research/hardware/HARDWARE_RESEARCH.md) · [Providers](04_PROVIDER_ARCHITECTURE.md)  
**Existing implementation:** CPU/memory telemetry from existing native/gopsutil source.  
**Current limitation:** Commit headroom и processor groups недостаточно явны для диагностики.  
**Architectural decision:** Добавить group/core and commit total/limit fields в существующий registry path.  
**Affected files:** `internal/telemetry/native_windows.go`, `internal/telemetry/model.go`, `internal/app/providers.go`.  
**Existing interfaces:** Native CPU/Memory collector, `scanHardware`, `scanPerformance`.  
**New interfaces or structures:** Versioned topology/commit fields and model metadata.  
**Dependencies:** R001, R004.  
**Prerequisites:** Confirm GetPerformanceInfo units/overflow and >64 logical cpu fixture.  
**Data flow:** Native topology and page counters → normalized bytes/topology → hardware view.  
**Provider requirements:** Documented Windows CPU relationships and GetPerformanceInfo.  
**Permission requirements:** Current token/user-mode API.  
**Performance budget:** ≤1 s attempt. Reuse topology across consent-free live reads, invalidate on epoch.  
**Privacy requirements:** No hardware serials or machine IDs in v1.  
**Security considerations:** Validate arithmetic, VM topology as observed, no false healthy for zero limit.  
**Failure behaviour:** Unsupported topology/zero denominator remain unknown.  
**Fallback behaviour:** Legacy native/gopsutil utilization and memory remain separately usable.  
**Partial-result behaviour:** Topology may be complete while limits unavailable or incomplete.  
**Testing strategy:** >64 LP, VM, large page values, no page file and no DIMM data.  
**Regression tests:** CPU/memory v0 values and square graph entries preserved.  
**Acceptance criteria:** Correct commit bytes/headroom. Memory total never substitutes commit. Scoped benchmark passes.  
**Definition of Done:** Native API and profiler fixtures accepted, DIMM follow-up scoped in roadmap.

## NACHT-R-014

**Wave 03:** IMPLEMENTED. Успешное чтение истории WUA BLOCKED на текущем хосте отключённой службой. Контекст servicing доступен через Event Log. [Проверка](implementation/SYSTEM_HEALTH_VALIDATION.md)

**ID:** NACHT-R-014

**Title:** Читать локальную историю Windows Update  
**Priority:** P1 · 0.3.0  
**Subsystem:** System health  
**Research references:** [System Health](../../../research/diagnostics/SYSTEM_HEALTH.md) · [Diagnostics](05_DIAGNOSTIC_ENGINE.md)  
**Existing implementation:** Event errors provide historical context. No WUA history in existing checks.  
**Current limitation:** Нет reliable update identity, attempt chronology и recovery.  
**Architectural decision:** Bounded IUpdateSearcher QueryHistory, group by update identity/revision/operation.  
**Affected files:** `internal/app/inventory_windows.go`, `internal/app/providers.go`, `internal/app/scans_windows.go`, `internal/report/report.go`.  
**Existing interfaces:** `scanEvents`, `Observation`, Store projection.  
**New interfaces or structures:** `UpdateHistoryEntry, UpdateEpisode, RecoveryState`.  
**Dependencies:** R001, R002, R004.  
**Prerequisites:** COM thread ownership, QueryHistory pagination and network isolation fixture.  
**Data flow:** R014 field request → read-only WUA history → chronological observed episodes.  
**Provider requirements:** Local WUA retry window, event metadata only contextual support.  
**Permission requirements:** Current user/service permissions under the process token.  
**Performance budget:** ≤4 s, ≤128 records and 30 d requested window. 32-record pages.  
**Privacy requirements:** Retain ID/revision/result/time, metadata allowlist, no host updates payload.  
**Security considerations:** Use QueryHistory only. Scan must not search, download or install updates.  
**Failure behaviour:** Return COM status and incomplete paging when denied/stalled/invalid.  
**Fallback behaviour:** WindowsUpdateClient events remain a distinct field/context.  
**Partial-result behaviour:** Preserve usable retry/failure records, abstain on recovery if incomplete.  
**Testing strategy:** Failure→retry→success, mismatch revision, returned order and truncation.  
**Regression tests:** Legacy system.events JSON and no explicit integrity check triggered.  
**Acceptance criteria:** Correct chronological outcomes, no unobserved recovery or app network activity.  
**Definition of Done:** Windows replay and local scope availability documented, profiler gate passes.

## NACHT-R-015

**Wave 03:** IMPLEMENTED · PARTIAL. Запрос истории и группировка наблюдений проверены. Сопоставление WHEA с PnP и стендовые сценарии rollover остаются UNVERIFIED. [Проверка](implementation/SYSTEM_HEALTH_VALIDATION.md)

**ID:** NACHT-R-015

**Title:** Выделить reliability episodes из наблюдаемых событий  
**Priority:** P1 · 0.3.0, metadata only  
**Subsystem:** Health analysis  
**Research references:** [System Health](../../../research/algorithms/SYSTEM_HEALTH_ANALYSIS.md) · [Algorithm H](07_INTELLIGENCE_ALGORITHMS.md)  
**Existing implementation:** Legacy system.events emits simple filtered list and warning.  
**Current limitation:** Дубликаты и restart symptoms не дают отдельной интерпретации.  
**Architectural decision:** Group allowlisted WER/WHEA/TDR event envelopes, retain episodes and unknown scope.  
**Affected files:** `internal/app/inventory_windows.go`, `internal/app/scans_windows.go`, `internal/scan/scan.go`, `internal/report/report.go`.  
**Existing interfaces:** R002 event view, check aggregation and evidence projection.  
**New interfaces or structures:** `Symptom` and `EventEpisodeKey`.  
**Dependencies:** R001, R002. Full device analysis additionally R011/R012 and R020/R023.  
**Prerequisites:** Known event schema tuple, window/rollover fixture and context definitions.  
**Data flow:** R002 channel data → dedup → count/time symptom with confidence.  
**Provider requirements:** R002 reused, no secondary event collector.  
**Permission requirements:** Current token and channel coverage.  
**Performance budget:** ≤128 events/channel, ≤512/run plus shared analysis budget.  
**Privacy requirements:** No raw message or WER dump. Only metadata.  
**Security considerations:** Unknown target from WHEA context does not claim device responsibility.  
**Failure behaviour:** Log loss/rotation affects confidence and epoch.  
**Fallback behaviour:** Use direct metadata only, lack of WER record unknown.  
**Partial-result behaviour:** Retain verified episodes and distinguish missing window support.  
**Testing strategy:** Duplicate/restart/maintenance/clock changes and unrelated device.  
**Regression tests:** System.events projection and legacy warning.  
**Acceptance criteria:** 0 causation or hardware attribution without relevant evidence. Deterministic counting.  
**Definition of Done:** Event set policy and symptom thresholds tested. Device attribution deferred.

## NACHT-R-017

**Wave 03:** IMPLEMENTED · PARTIAL. На текущем хосте подтверждены три профиля firewall, статус Security Center и отсутствие класса Defender. [Проверка](implementation/SECURITY_POSTURE_VALIDATION.md)

**ID:** NACHT-R-017

**Title:** Оценить доступную конфигурацию AV и firewall  
**Priority:** P1 · 0.3.0  
**Subsystem:** Security posture  
**Research references:** [Defensive Security](../../../research/security/DEFENSIVE_SECURITY.md) · [Inspector](06_SECURITY_INSPECTOR.md)  
**Existing implementation:** `scanSecurityPolicy` inventory registry settings.  
**Current limitation:** Registry snapshot alone misses active AV mode и effective firewall profile.  
**Architectural decision:** Показать WSC/Defender mode, Firewall effective profiles отдельными scoped fields.  
**Affected files:** `internal/app/security_windows.go`, `internal/app/providers.go`, `internal/security/rules.go`.  
**Existing interfaces:** `scanSecurityPolicy` and existing security rule output.  
**New interfaces or structures:** `ProtectionState, FirewallProfile, PostureObservation`.  
**Dependencies:** R001, R002, R004.  
**Prerequisites:** Read-only provider/API scope and locale/token matrix.  
**Data flow:** Config check → scoped AV/Firewall source selection → posture facts and optional explanation.  
**Provider requirements:** WSC, bounded Defender status, INetFwPolicy2, registry as config.  
**Permission requirements:** Current token, actual object/profile ACL, no new privileges.  
**Performance budget:** ≤4 s shared COM deadline, immutable accepted fields.  
**Privacy requirements:** No URLs, raw firewall rules, user identities, tokens or dimensions beyond scope.  
**Security considerations:** Posture and compromise remain distinct. No profile changes or scans invoked.  
**Failure behaviour:** Unavailable source gets typed outcome.  
**Fallback behaviour:** Registry setting is contextual, not active-state fallback.  
**Partial-result behaviour:** AV valid result remains if firewall/profile states failed.  
**Testing strategy:** Passive/third-party/unknown, domain/VM, denied existing rule fixture.  
**Regression tests:** Security CLI outputs and report defaults. Windows control disabled.  
**Acceptance criteria:** 0 false high from one ambiguous posture. Correct scope and provider provenance.  
**Definition of Done:** Fixtures and matched operations verified, optional route absence does not break profile.

## Wave 04 delivery status

| Item | Implementation | Verification |
|---|---|---|
| R020 | IMPLEMENTED | TESTED and VERIFIED on the preview evidence path |
| R021 | IMPLEMENTED | TESTED with synthetic longitudinal data and Windows collection |
| R022 | IMPLEMENTED, PARTIAL package-to-executable attribution | TESTED with exact-digest and local signature fixtures |
| R023 | PARTIAL live device and boot attribution | TESTED with synthetic verified links and abstention cases |
| R024 | IMPLEMENTED for three enabled-target integrity rules | TESTED with positive, benign, conflict and missing-evidence cases |

See [Wave 04 implementation](implementation/IMPLEMENTATION_WAVE_04.md).

## NACHT-R-020

**ID:** NACHT-R-020

**Title:** Выводить v1 evidence с ограниченной корреляцией  
**Priority:** P2 · 0.3.0  
**Subsystem:** Intelligence, Report, CLI/TUI  
**Research references:** [Algorithms](07_INTELLIGENCE_ALGORITHMS.md) · [Data](10_DATA_AND_COMPATIBILITY.md)  
**Existing implementation:** Evidence v0 is text, findings and histories use simple status/fingerprint.  
**Current limitation:** Доказательства, scope и confidence нельзя воспроизвести на детальном уровне.  
**Architectural decision:** Pure snapshot analysis A/B/C, versioned schema and payload, TUI detail integration.  
**Affected files:** `internal/app/scans_windows.go`, `internal/scan/scan.go`, `internal/security/rules.go`, `internal/report/{report,history}.go`, `internal/cli/intelligence_windows.go`, `internal/tui/{intelligence,intelligence_view}.go`.  
**Existing interfaces:** `RunScan/ScanAndStore`, `Record/Finding`, Store/Clean/Decode, `intelligenceKey`.  
**New interfaces or structures:** `Verification, Edge, Confidence, Explanation`, `nacht.evidence.v1`, optional sidecar.  
**Dependencies:** R006, R001, R002, R003, R005.  
**Prerequisites:** Prerequisites verified. Snapshot IDs, schema and redaction allowlists stable.  
**Data flow:** Frozen normalized facts → bounded joins/confidence → redaction → v0 record/optional v1 sidecar → detail.  
**Provider requirements:** No new collection in algorithms. Providers produce provenance and source family.  
**Permission requirements:** Inherit rights and scope of original collection only.  
**Performance budget:** Quick analysis ≤50 ms, other profiles ≤200 ms preliminary. 2 MiB sidecar cap.  
**Privacy requirements:** Scrub v1 allowlisted fields before persistence/UI/export, regression with v0.  
**Security considerations:** Deterministic abstention, validate evidence references, no causal or hostile verdict from weak inputs.  
**Failure behaviour:** Serialization/sidecar retry failure leaves base report readable and typed v1 limitation.  
**Fallback behaviour:** Single source scoped fact supported, incompatible scope/context separate.  
**Partial-result behaviour:** Conflicting/partial states kept. Required gaps → abstain.  
**Testing strategy:** PID reuse, duplicate wrappers, conflicting evidence, serialized replay and failpoints on save.  
**Regression tests:** Default outputs, previous history, stable IDs, CLI exit, Linux startup and TUI keys.  
**Acceptance criteria:** 0 wrong joins, wrapper-only confirmation or dangling refs. Valid downgrade and replay.  
**Definition of Done:** Schema fixture, in-app evidence traversal, performance and migration gates passed.

## Состояние Wave 03

R007–R019 включены по профилям в `evidence-v1`. Для каждой позиции отдельно указаны реализованная область, проверка и оставшиеся лабораторные случаи. [Отчёт Wave 03](implementation/IMPLEMENTATION_WAVE_03.md#research-task-status)

## Условия включения и лабораторные гейты

| Research ID | Priority | Dependencies | Acceptance gate before approval |
|---|---|---|---|
| [NACHT-R-010](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-010) | P1 | R001, R004 | DXGI LUID и WDDM counters. Hybrid/warm-up/scope benchmark. |
| [NACHT-R-011](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-011) | P1 | R001, R004 | PnP and driver graph. Hotplug/instance lifecycle and catalog fixtures. |
| [NACHT-R-012](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-012) | P1 | R001, R004, R011 | Physical storage and extents. SATA/NVMe/USB/RAID ACL, 128-bit and sharing. |
| [NACHT-R-013](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-013) | P1 | R001, R012 | Filesystem and Spaces. NTFS vs ReFS, virtual pool/locked volume. |
| [NACHT-R-016](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-016) | P1 | R001, R004 | MSI/MSIX inventory. Product/context dedup and current-user visibility. |
| [NACHT-R-018](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-018) | P1 | R001, R012 | Boot/TPM/FVE. UEFI/legacy, vTPM standard/elevated, encryption/protection fields. |
| [NACHT-R-019](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-019) | P1 | R001, R004 | Power profile. Battery absence vs unknown, AC/DC and Watts semantics. |
| [NACHT-R-021](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-021) | P2 | R001, R006, R009, R020 | Baseline and temporal detection. Opt-in aggregates, min history and holdout. |
| [NACHT-R-022](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-022) | P2 | R005, R016, R020 | Local reputation. Stable digest catalogue and offline evidence. |
| [NACHT-R-023](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-023) | P2 | R012, full R015, R020 | Competing cause candidates and hardware health. Identity and chronology matrix. |
| [NACHT-R-024](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-024) | P2 | R002, R003, R005, R017, R020 | Defensive rules. Allowlisted signals, false positives and valid correlation. |
| [NACHT-R-025](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-025) | P2 | R010 | Vendor GPU. Matched adapter/version/license and absent-tool smoke. |
| [NACHT-R-026](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-026) | P3 | R002, R020 | Optional forensics. Explicit import, malformed/loss/repeat witnesses and limit. |
| [NACHT-R-027](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-027) | P3 | R009, R012 | OEM/bridge/ARM64 laboratory. Per-device availability, costs and licenses. |
| [NACHT-R-028](../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-028) | P3 | R020, R024 | Rule import study. Dialect/license validation and bounded semantics. |

R009 DIMM и R015 device-level follow-ups сохраняют исходные IDs с уточнённым scope. При пересмотре задача получает полный инженерный формат и отдельный release gate.
