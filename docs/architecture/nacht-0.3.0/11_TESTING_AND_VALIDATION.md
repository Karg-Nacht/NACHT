# 11 · Валидация и приёмка реализации

**Текущий статус.** Исследование проверяло ограниченные чтения на Windows 11 build 26200 под стандартным токеном. Это не утверждение о новых native providers, elevated/cross-SKU и baseline latency. Ниже proposed программа следующего этапа. [Research Validation](../../../research/testing/VALIDATION.md)

## R006 · Базовый контракт

1. Сохранить хэши прочитанного source snapshot и имеющихся portable Windows 0.2.0/Linux 0.1.1 файлов, проверить SHA256SUMS. Если доступен оригинальный Git, записать commit и working tree. Тестовые config/state размещать в отдельном профиле. Сравнить Win11 x64 artifact с source version, если provenance неполный, держать две baseline линии с явной отметкой.
2. Зафиксировать v0 goldens со структурным сравниванием JSON после нормализации времени/run IDs/version. CLI args/help/plan, 7 профилей и 23 checks, scope order, unsupported/permission, status→exit mapping, cancellation note, stdout/stderr и legacy html/json/markdown/txt. Проверить upgrade v1/no version → Windows schema v2, concurrent bootstrap/save, invalid/future config, restore backup, сохранение key preferences и optional providers.
3. Проверить legacy Store round-trip. Cases previous file rotations/corruption, review mapping, compare lifecycle, filesystem errors, redaction of Data, code/path substrings, missing/corrupt v1 sidecar, cold downgrade/upgrade with existing history.
4. Linux отдельная матрица: native 0.1.1 binary smoke, `go list`, отсутствие Windows commands, config v1, terminal launch и CLI JSON, build/vet/test/race на Ubuntu, исходные artifact/package checksums. Windows-only tests не требуют изменения Linux defaults.
5. Windows packaging gate на этапе выпуска: portable/ConPTY, WiX upgrade и installed entrypoint в чистой VM, install/rollback/uninstall под подходящим токеном. [CI](../../../.github/workflows/ci.yml) · [Packaging](../../../scripts/package-windows.ps1)

## Основные fixture gates

| Gate | Fixtures, операция и критерий |
|---|---|
| R001 · typed missing/coverage | Eligible denied, field absent, stale, not applicable, empty valid, open enum, wrong scope. 100% missing с reason и frozen slots, `O≤A`. Drop/retry не увеличивают O. Структурный v0 golden обязателен. |
| R004 · bounded work | Stuck native stub, panic, cancellation during queue/IO, all slow slots held, unrelated fast provider, rapid repaint. Ограничены handlers/live workers, второй dispatch stalled source не возникает. Complete/published partial остаются в record, no race/no late mutation. |
| R002 · journals | Replay empty/rotated/cleared, malformed/truncated UTF16/XML, denied Security, unavailable optional channel, metadata only, duplicate record ID across channels, clock jump. Pair native/wrapper against fixed cutoffs: совпадение исходной выборки System/Application (7 d, ≤30) на закрытом наборе, zero false clean на denied/partial. |
| R003 · process ownership | TCPv4/v6, UDPv4/v6 (нет peer), invalid counts/ABI, PID reused before/during/after endpoint window, protected and exited processes, ambiguous IPv6 scope/cache age. 0 exact bad joins, per-family gaps читаемы, display numeric fields и limit preserved. |
| R005 · trust | Embedded signed, catalog signature, fully confirmed unsigned, tampered, CAB/unrecognized format, revocation unknown, multi-hardlink, reparse, metadata mutation и path replacement. Один underlying read identity на scan. Raced result не кешируется и не повышает confidence. Проверить отсутствие egress и state/handle leaks. |
| R007 · SCM | WMI fail/partial + SCM config, denied service ACL, driver/ordinary/shared-process, manual/trigger and service without direct path. Точный scope и независимость state/config. Identity по internal name. |
| R008 · Tasks | Hidden/disabled, denied child folder, partial traversal, scheduled trigger, action type other than Exec, matching local task history. Visible siblings retained. Event registration отделяется от execution. |
| R009 · CPU/commit | >64 LP processor groups, virtual CPUs, RAM vs commit, no page file and zero commit limit, large PageSize products. Корректные bytes и available semantics. Telemetry values/graph в v0. |
| R014 · Updates | Fixed QueryHistory replay, failure→retry→success, mismatch revision/operation, empty view, malformed COM, ACL, incomplete cap/window. Правильный order/recovery classification и no scan-driven update search. |
| R015 · Health metadata | WER/WHEA/TDR replay, exact metadata patterns, benign maintenance, dedup/rollover/reset, concurrent unrelated hardware records. 0 device blame/cause claims без identity. Полный reusable R002 path. |
| R017 · Posture | Defender mode active/passive/disabled/unknown, WSC third party, local/domain policy и current profiles, network isolation. Missing source остаётся typed reason. 0 high findings из одного ambiguous state. |
| R020 · Explainability | Compatible independent sources, wrapper duplicates, conflicting range, incomplete scope/lifetime, stale, partial save and replay, deterministic output. All refs valid, scope/coherence and confidence checked, count limits и abstention. |
| TUI | Четыре размера из [08](08_TUI_UX_SPECIFICATION.md), ANSI16/Unicode/ASCII, profile toggle, keyboard scope, cancel, progress then stored partial, loaded legacy report, scroll restore и ConPTY. Проверить отсутствие overflow и лишних network/source calls при resize. |

## Среды и измерения

- На Windows 11 x64 — Home/Pro/Enterprise как лабораторные цели, минимум текущий build 26200 standard+elevated и ещё один поддерживаемый Win11 x64 build перед выпуском. Фиксировать host/VM, token, edition/build, CPU topology, PPL и locale. Реальные tests не меняют audit policy, Defender, firewall и boot state. Denied/off/changed сценарии используют подготовленные VM snapshots и fixtures.
- Сценарии: cold start в clean profile, warm startup, quick/full/security, performance с равной duration, high-cardinality processes/endpoints и events, cancellation и concurrent provider failures. Задать seed, fixture cardinalities 128/4096 processes и 30/512 events, options и threshold до candidate measurement. На реальных машинах capture workload, model, event counts/retention, power mode и interference. UI измерять через ConPTY и plain non-TTY отдельно.
- Paired experiment baseline/candidate на одинаковом snapshot с чередующимся порядком, не меньше 30 валидных повторений каждого профиля для стартовой оценки, p50/p95 и разброс. Cold runs используют согласованное определение reset, без очистки пользовательской системы. Отчёт включает event count, peak working set, CPU, throughput, handles/goroutines, размер Store и долю timed out.
- Gate: quick p95 candidate ≤1.2× baseline в сопоставимом режиме после калибровки, v1 измерять отдельной серией с выключенными/включёнными enrichment. Oversize/cancel proofs: нерастущие queue/active budgets. После закончившихся native work счётчики возвращаются к baseline. Быстрое завершение UI при native stall измерять отдельно от drain. Отложить источник, если он не проходит ресурсную, permission или semantics границу.
- Coverage: parity extraction v0/v1 на одинаковом intersection manifest и проверяемые положительные факты. Записать изменения O/A/U/N, denied/open и provider attempts. Улучшение «доступности» не засчитывается при искусственном сужении profile, полей или окна.
- FP metrics: clean holdout отдельно от tuning, precision и Wilson interval, false positives/host-day, abstention rate, covered recall. Пока baseline/target thresholds не измерены, unresolved rules выводят observations, а расширенное поведение остаётся за P2 gate.

## Сверка архитектурных границ

| Проверка | Результат сверки проекта |
|---|---|
| Интеграция и обязанности | Все 13 задач релиза связаны с рабочими путями или объявленными новыми структурами. Registry отвечает за providers, Scan Engine за checks, report.Store за историю. |
| Зависимости и границы релиза | Полные карточки у 13 задач, прослеживаются все 28 research IDs. Утверждённые в проекте задачи образуют ациклический граф. Полная аппаратная атрибуция R015 зависит от отложенного R011/R012 и исключена из среза релиза. |
| Read-only и Linux | Проверены действующая Windows policy, раздельные версии и Linux stubs. Проект сохраняет эти границы. |
| CLI, JSON и история | Состав исходников подтверждает 7 профилей и 23 check IDs. Проект выводит дополнительные поля через evidence-v1 и сохраняет критерии для текущих команд, exit codes, конфигурации и истории. |
| Evidence и identity | Expected scope фиксируется до collection, use of present/complete/fresh проверяется по полям. Exact correlation требует стабильного идентификатора и подходящего времени. |
| Fallback и ресурсные бюджеты | Эквивалентность требует field/entity/scope/window, обёртки одной семьи не дают независимого подтверждения. Новые caps описаны, стендовые значения UNVERIFIED. |
| P0/P1 приёмка и handoff | У каждой задачи релиза есть текущий вход, prerequisites, failure и partial behavior, тесты и критерии приёмки. Handoff начинается с R006. |

## Проверка файлов

Все 16 документов на месте. Проверены 167 локальных ссылок и anchors, парность Markdown fences и наличие трёх Mermaid-блоков. Совпадает manifest SHA-256 195 ранее существовавших файлов, включённых в контрольный обход рабочей копии. Для семи имеющихся артефактов из `dist/0.1.1` и `dist/0.2.0` хэши совпали с локальными `SHA256SUMS.txt`. Это проверка текущей документации и локальных файлов. Исполнение реализации 0.3.0, latency, coverage gain и Windows availability остаются UNVERIFIED.
