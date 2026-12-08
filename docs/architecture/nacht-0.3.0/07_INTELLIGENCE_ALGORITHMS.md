# 07 · Диагностические алгоритмы

Все 12 алгоритмов обработаны как **PROPOSED**. В 0.3.0 реализуемая часть — A/B/C/D и ограниченный H, поверх одного immutable snapshot. Остальные алгоритмы получают тот же контракт при выполнении зависимостей. `internal/app` вызывает анализ после aggregation. `internal/scan` владеет общими понятиями и результатом, `internal/security` — rules и trust classification. Историю в алгоритмы передаёт вызывающая сторона как выборку, доступ к ОС и Store из правил отсутствует.

Общие поля `Assessment` — rule/version, disposition, scope, confidence/severity, references на observations и expected slots, reasons и trace. Дополнительные поля ниже присоединяются как типизированный payload. Любой cap выдаёт typed incomplete outcome. Проверять сериализацию ссылочной целостности и стабильный порядок `(rule_id, entity_ref, observed_at, id)`. n — число входных наблюдений в заданном интервале, e — число принятых связей, r — число правил. Лимиты и окна в [09](09_PERFORMANCE_AND_RELIABILITY.md). Полная верификация и holdout остаются [гейтами реализации](11_TESTING_AND_VALIDATION.md).

## A · Сверка нескольких источников, R020

- Вход: свежие comparable observations по field/entity/scope/window/epoch. Отсортировать по field signature и окну. В одном source family сохранить релевантную нативную проекцию и ссылки на wrappers, затем сравнить общий диапазон разных семейств с объявленным tolerance. Смешанные единицы допустимы только после зарегистрированного lossless или оговорённого преобразования.
- Выход `Verification{state, members, families, tolerance, reasons}`. Два независимых согласованных семейства дают `confirmed` в границах измерения, один — `single_source`. Несовместимые окна исключаются с причиной, значимое расхождение — `conflict`, ноль usable — `insufficient`. Случайные совпадения и общий upstream ограничивают confidence.
- O(n log n), O(n). Test 50/51 допуск 2, 50/90 conflict, native+wrapper единственный источник, разрыв sleep/epoch не объединяется. Критерий: ноль ложных `confirmed` при wrapper-only и mismatched scope. [Спецификация](../../../research/algorithms/MULTI_SOURCE_VERIFICATION.md)

## B · Корреляция evidence, R020

- Вход: EntityRef, EventKey, exact lifetime, configuration refs, временные границы. Построить индексы по ключу и времени, дедуп по log generation. Join exact требует доказанной identity и общих applicable временных границ. Contextual association хранит список candidates и причины ограничения.
- `Edge{kind, from, to, relation, confidence, observations, limits}`. Для PID без stable creation только contextual correlation. Конфликтующие связи не сливаются. При clock ambiguity порядок unknown. Не считать fan-out повторными подтверждениями.
- O(n log n+e) при bounded keyed joins, O(n+e). Test reused PID 300, rollover/duplicate EVTX, skew beyond window, different device и hot key, лимит 8 edges на entity. Критерии: 0 cross-reuse joins, bounded memory, exact precision на размеченных fixtures. [Спецификация](../../../research/algorithms/EVIDENCE_CORRELATION.md)

## C · Оценка уверенности, R020

- Вход: predicate trace и typed evaluations A/B/D. Required inputs отсутствуют → `insufficient`/`abstain`. Совпадающее валидное контрсвидетельство → `conflicting`, с перечислением обеих сторон. Свежий прямой fact с выполненными prerequisites → `supported`. Согласованное независимое подтверждение того же тезиса → `corroborated`. Косвенный материал → `limited` только для мягкого observation.
- `Confidence{level, scope, required_met, gaps, conflict_refs, independent_families}`. Уровень характеризует доказательность конкретного тезиса. Scope-conflict и дубликаты не поднимают confidence. Unrelated disabled source не понижает scoped fact. Severity выводится по пользовательскому воздействию.
- O(r+n) с индексом предикатов, O(r+n). Tests duplicate invariance, no confirmed with missing required, contradiction reproducibility, independent evidence matches scope. Критерий: все reasons объяснимы и review agreement измеряется отдельно от precision. [Спецификация](../../../research/algorithms/CONFIDENCE_ASSESSMENT.md)

## D · Интеллект покрытия, R001

- Вход: frozen manifest, applicability и attempt outcomes. `Coverage{manifest_version, O,A,U,N, interval, open_scopes, outcomes, reasons}` по [03](03_EVIDENCE_AND_IDENTITY.md). Сохранять coverage по полю, check и profile, не суммировать повторные attempts как новые измерения.
- Отказ прав и unsupported не засчитываются. Verified empty window — наблюдение только о самом окне. При конфликте измерений поле может быть наблюдаемым по coverage, но вывод о его значении не делается. Явная полнота denominator задаёт confidence результата.
- O(F+R), O(F) с числом фактов F и attempts R. Tests `O=4,A=5,U=1` ⇒ `[4/6,4/5]`, zero denominator, hidden members, retry и timeout. Критерии 100% причин, 0≤O≤A и рост coverage только от новых usable observations или доказанной смены applicability в отдельном сравнении. [Спецификация](../../../research/algorithms/COVERAGE_INTELLIGENCE.md)

## E · Обучение локального baseline, R021

- Вход: разрешённые агрегаты одинакового host/field semantics/epoch/interval/workload/power context. Первичный проект — ring B≤120 валидных окон на страту, K≤32, min 15 валидных окон и валидность ≥80% в окне. Metadata содержит build/driver/provider semantic version. Данные разных машин не объединяются.
- `Baseline{model_version, key, epoch, valid, attempted, time_range, median, mad, state}`. Missing/conflict/gap даёт счётчик и исключается из обучения. Смена единиц/источника, counters reset или sleep/clock uncertainty открывают новую epoch по правилам поля. Warm-up при малой выборке. Drift и автокорреляция требуют калибровки.
- O(1) вставка, O(B log B) пересчёт, O(K·B). Tests isolated host/build, half missing, outlier median, replay train/holdout по времени без leakage. Критерий: bounded memory и подгонка только на train, 0 сигналов до warm-up. [Спецификация](../../../research/algorithms/BASELINE_LEARNING.md)

## F · Временные отклонения, R021

- Вход: готовый E, continuous valid windows, достаточная длительность. Сначала score на history без текущего окна, затем eligible update baseline. `z = 0.67449·(x−median)/MAD`, при малом MAD физический tolerance δ на поле. Предварительный порог и минимум 3 последовательных окна утвердить по обучающему набору до holdout. EWMA `m_t=αx_t+(1−α)m_(t−1)` допустима как отдельная описательная линия, пока статистическая модель не подтверждена.
- `Deviation{criterion, state, window_count, residual, duration, ref_baseline, missing}`. Gap/смена sampling period обрывает цепочку. Conflicted sample исключается без forward fill. Необычная легитимная нагрузка или редкие power modes создают FP.
- O(1) оценка при готовых robust summary/EWMA, O(B) для истории режима. Test один скачок, три окна, missing посередине, sleep epoch и MAD=0. Критерии: 0 сигналов при нарушенной непрерывности, review FP/host-day и задержки на independent holdout. [Спецификация](../../../research/algorithms/TEMPORAL_ANOMALY.md)

## G · Диагностические гипотезы, R023

- Вход: симптом H/I, exact entity graph B, scoped event order, конкурирующие hypotheses. Для каждой хранить required predicates, независимые причины поддержки, контрсвидетельства и альтернативное объяснение. Сортировать по выполненным required predicates и corroboration, hard contradiction закрывает кандидата.
- `Hypothesis{candidate, state, order, support, contradict, missing}`. Возможен `unknown_cause`, нет уверенного утверждения причины. Сопутствующее обслуживание и неупорядоченные времена снижают confidence.
- O(h·e+h log h), O(h·e) ссылок с caps. Tests Event 41 alone, WHEA другого устройства, два совпадающих pre-crash facts, recovery. Критерии: присутствует ранжирование двух альтернатив при наличии свидетельств, 0 definitive causation, измерить top-k recall и counterevidence recall. [Спецификация](../../../research/algorithms/ROOT_CAUSE_CORRELATION.md)

## H · Здоровье Windows, R014/R015 и далее R023

- Вход: phase/operation и update identity/revision WUA, scoped System/Application WER/WHEA/TDR envelope, commit pressure и servicing result по своему интервалу. Дедуп observations по каналу/record epoch. Группировать episode по typed key в заданном окне. Для 0.3.0 учитываются WUA failure→retry→success и count/first/last надежных симптомов. Surface-level metadata без device join.
- `Symptom{component, state, first,last, count, episodes, recoveries, coverage}`. Recovered требует соответствия update key, операции и доступного окна. Commit limit ≤0, denied servicing и видимое единственное событие после rotation дают unknown для соответствующих выводов. Штатные переходы и единичный restart не поднимают severity.
- O(n log n+n·r) worst case, O(n). Tests WER duplicate, WUA retry, benign stopped service, 0/0, retention gap и clock order. Критерии: no false healthy, сохранённый WUA chronology, bounded report. [Спецификация](../../../research/algorithms/SYSTEM_HEALTH_ANALYSIS.md)

## I · Здоровье оборудования, после R011/R012 и R023

- Вход: exact device identity/transport, counters, WHEA telemetry, topology epoch и units. Разница counters только на том же device/field/epoch. Вернуть симптомы по конкретному hardware domain и coverage, без срока службы.
- `DeviceHealth{entity, fields, deltas, resets, symptoms, coverage}`. Reset, replacement, unsupported bridge или mismatch raw NVMe vs CIM дают typed unknown/conflict. False positives при unplug и thin pool.
- O(n log n), O(n+d). Tests media errors 3→5, смена диска 5→0, multi-extent и разбор u128. Критерии: 0 ошибочных joins, корректные unit comparisons, рост actual observed fields подтверждён на стенде. [Спецификация](../../../research/algorithms/HARDWARE_HEALTH.md)

## J · Локальная репутация, R022

- Вход: стабильный R005 snapshot, SHA-256, R016 package context, versioned local catalog с provenance. Lookup по exact digest, отдельно package match и offline trust verdict.
- `SoftwareAssessment{identity, trust, reputation, catalog_version, scope, reason}`. Unsigned benign или неизвестная версия остаются unknown reputation. File race или конфликт catalog/verdict остаются separate evidence. Совпадение имени/PID не повышает confidence.
- O(bytes) streaming hash уже в R005, O(1) digest lookup, O(buffer+catalog cap) памяти. Tests mismatched digest, raced file, revoked unknown, signed benign catalog match. Критерии: reproducible exact match, 0 unknown→malicious, нулевой сетевой доступ продукта. [Спецификация](../../../research/algorithms/SOFTWARE_REPUTATION.md)

## K · Поведенческий анализ, R024

- Вход: versioned predicates, ordered local events, exact entity links, registry/SCM/task observations и coverage. Перевести candidate episodes через bounded states только по directly observable transition. Неполный causal order остаётся observation.
- `Episode{rule_version, states, observations, limits, disposition}`. Missing mandatory transition прерывает match. Duplicate events и соседнее окно его не ускоряют. Комплексы штатного администрирования и обновлений составляют benign negatives.
- O(n·r+e), O(active states+window). Tests benign task update, same-window and independently verified identity, repeated event и denied audit source. Критерии: per-rule precision на holdout, cap и FP/host-day в отчёте. [Спецификация](../../../research/algorithms/BEHAVIORAL_ANALYSIS.md)

## L · Защитная детекция, R024

- Вход: deterministic posture, trust, behaviour K, rules со списком required/supporting/contradicting evidence и dependency on coverage.
- `Explanation` с optional ATT&CK label, rule version, disposition и scoped evidence trace. Denied source даёт abstain для зависимого правила, конфликт сохраняется. Known signed metadata, disabled protection и baseline deviation имеют независимые смыслы.
- O(r·p+e) после индексации для p predicates, O(n+active window). Tests unsigned internal tools, unavailable security log, positive+contradiction. Критерии: 0 high findings по одному слабому признаку, 0 unsupported treated as pass, release-gated precision/recall. [Спецификация](../../../research/algorithms/DEFENSIVE_DETECTION.md)
