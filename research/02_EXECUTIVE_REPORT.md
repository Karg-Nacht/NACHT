# Executive Report · NACHT 0.3.0

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-EXECUTIVE-REPORT | architecture | 2026-12-05 | DOCUMENTED · VERIFIED · PROPOSED · UNVERIFIED | Отчёт архитектору |

## 1. Executive Summary

NACHT 0.2.0 уже располагает Autonomous Core и Windows Scan Engine. Следующий релиз следует строить вокруг трёх проблем. Сканеру нужно различать отказ прав и реальное отсутствие данных, стабильно связывать наблюдения по сущностям и проверять, что fallback измеряет ту же величину. После этого нативный Event Log, SCM config, WUA, DXGI/PDH и storage properties расширяют реальное покрытие без отдельного исполнения сторонних инструментов по умолчанию. [Provider Matrix](05_PROVIDER_MATRIX.md) · [Coverage Matrix](04_COVERAGE_MATRIX.md)

Текущая проверка на Windows 11 x64 build 26200 под стандартным токеном установила доступность ограниченных проб CIM, SCM, Task Scheduler root, System/Application, IP и PhysicalDisk. Security вернул отказ в доступе, Defender и Sysmon не были видны через запрос метаданных использованного API. Будущие native collectors и их производительность остаются UNVERIFIED. [Верификация](testing/VALIDATION.md)

## 2. Existing NACHT Architecture

`internal/app` связывает `core.Registry`, telemetry и Windows checks. Registry задаёт discovery, priorities, timeouts, user preferences, fallback и provider health. Windows Scan Engine регистрирует 23 проверки, обслуживает семь профилей и передаёт результаты в CLI, TUI и историю. `ScanAndStore` применяет redaction до сохранения. Windows control policy блокирует изменения, конфигурация опирается на существующий TOML bootstrap. Linux 0.1.1 остаётся отдельной release baseline.

Уже доступны IP Helper network snapshots, Task Scheduler COM, Registry/SCM/WMI inventory, локальные подписи и хэши, ограниченный Event Log, встроенная инвентаризация графических адаптеров и опциональная NVIDIA-телеметрия, opt-in DISM/SFC. Пробелы относятся к гранулярности scope, полноте интерфейсов, обогащению и повторяемости. [Карта интеграции](01_AGENT_HANDOFF.md#d-integration-map)

## 3. Research Statistics

| Показатель | Фактическое количество в базе | Правило подсчёта |
|---|---:|---|
| Изученные внешние источники | 128 | Уникальные записи официальных страниц, спецификаций и репозиториев источников. Включены документы об условиях использования. |
| Созданные документы базы | 39 | Markdown внутри `research/`. Внешний путеводитель в `docs/knowledge/` не включён. |
| Исследованные области и технологии | 22 | Строки технологического покрытия в 04, с группировкой близких API. |
| Предложения | 28 | Стабильные позиции `NACHT-R-001`…`028`. |
| Новые и существенно расширяемые проверки | 22 | Отмеченные позиции в реестре. Одна позиция может включать связанные поля. |
| Потенциальные provider paths | 27 | Линии PV01–PV27, включая 22 новых или расширяемых provider paths. Строка может объединять совместимые методы, единый scope или набор вендоров. |
| Спроектированные алгоритмы | 12 | Индивидуальные спецификации, без учёта обзорного файла. |

[Source Registry](06_SOURCE_REGISTRY.md) · [Backlog](03_IMPLEMENTATION_BACKLOG.md) · [Алгоритмы](algorithms/ALGORITHM_RESEARCH.md)

## 4. Current Diagnostic Gaps

- **Базовые Windows.** `system.events` опирается на ограниченные System/Application запросы. Heterogeneous ACL и неполное удержание требуются как evidence properties. Служба при отказе WMI рискует потерять несколько конфигурационных полей. Boot, AV/Firewall и FVE не существуют как отдельные scan checks.
- **Идентичность.** Endpoint snapshot даёт owner PID, которому нужна временная привязка. Разные paths FileVersion, signature и hash требуют единой проверенной file identity. Без этого потенциальны ложные joins при reuse и подмена файла между чтениями.
- **Оборудование.** CPU groups/cache, commit/RAM/Sensors, DXGI/WDDM, надёжность NVMe и отличия физического носителя от тома, Storage Spaces и транспорта остаются разрозненными.
- **ПО и здоровье.** Uninstall keys имеют неполный scope. MSIX и machine/user MSI предстоит сверить отдельно. WUA history, WER/WHEA cluster и disk health позволяют перейти от списков к эпизодам и конкретным симптомам.
- **Наблюдаемость.** Текущие результаты полезны за свой заданный scope. Проблемы audit policy, retention, отсутствия источника и доступа должны находить отражение раздельно. [Карта покрытия](04_COVERAGE_MATRIX.md) · [Пробелы](architecture/RESEARCH_GAPS.md)

## 5. UNAVAILABLE Analysis

Классифицировать опрос по тому, добрался ли сборщик до устройства или объекта, нашёл ли источник, смог ли прочитать нужное поле, дожил ли до своего deadline и отдал ли валидное значение нужного scope и времени. Сравнение между версиями сохраняет один набор ожидаемых свойств, profile, h/w, token and build. `permission_restricted`, `unsupported`, `stale`, `disabled` остаются информативными исходами. Фиксировать reason и происхождение в деталях результатов.

Самые прямые выигрыши: native SCM config при WMI failure, альтернативный parser транспорта того же Event Log, NVMe native health при доступном устройстве и ограниченном CIM, системные commit counters, native CPU/DXGI topology и MSI/MSIX context. Неразрешимые на данном хосте случаи включают отсутствующее устройство или provider, ограниченный токен, закрытую RAID/USB границу, неподдерживаемый counter/FS/edition и историю, которую не записали. [Coverage Intelligence](algorithms/COVERAGE_INTELLIGENCE.md) · [Provider Matrix](05_PROVIDER_MATRIX.md)

## 6. New Diagnostic Opportunities

| Область | Проверки и связанные предложения |
|---|---|
| Windows | Канальный coverage, SCM configuration fallback, состояния task folders/actions, WUA retries и остаточные ошибки обслуживания. R002, R007, R008, R014 |
| Hardware | CPU cache/group, commit/headroom, DIMM, GPU LUID/engines, PnP graph, battery/AC, NVMe health/thermal flags, volumes/Filesystem dirty bit. R009–R013, R019 |
| Software | Отдельный MSI/MSIX inventory, факт Authenticode под явной trust policy, local hash reputation. R005, R016, R022 |
| Performance/Health | Resource trends, WHEA/WER/TDR episodes, cause candidates и WUA failure/recovery. R014, R015, R021, R023 |
| Network | Stable TCP/UDP process identity и scope/coverage snapshots. R003 |
| Security/forensics | AV/firewall posture, TPM/boot/FVE, conservative telemetry correlation, выбранные журналы/артефакты. R017, R018, R024, R026 |

[Позиции и приёмка](03_IMPLEMENTATION_BACKLOG.md)

## 7. Provider Expansion

Предпочтительны документированные native interfaces при доступе с текущим токеном. Системные wrappers и установленный tooling полезны как fallback после проверки одинакового поля. Native EvtQuery и wevtutil — потенциально эквивалентные транспорты одной записи, если scope и фильтрация сохранены. WUA history и Event Log, WSC и Defender, DXGI process budget и GPU usage предоставляют сведения другого scope.

Приоритеты PV02/PV05/PV08/PV09 для качества low-right baseline, затем PV10–PV14/PV17/PV21/PV23–PV25 для расширения. PV15/PV16/PV18/PV27 требуют явной проверки цены, semantically supported fields, безопасности интерфейса и поставки. Кэш per entity/version/quality context хранит TTL и stale отдельно. [Provider Matrix](05_PROVIDER_MATRIX.md)

## 8. Security Inspector Evolution

Сначала разделить posture, file trust, fingerprints и наблюдаемое поведение. WinVerifyTrust attribution, exact digest, аудит запуска и проверка persistence отвечают на разные вопросы. Evidence сохраняет source/channel/version, точную сущность и временное окно. При ACL или отсутствующем audit входе правило сообщает abstain и ограниченный coverage. При конфликте provenance выводится наблюдение и контрсвидетельство.

На P1 добавить состояние AV/firewall/TPM/Secure Boot/FVE и ограниченное чтение уже существующей security telemetry. На P2 добавить правила с required/supporting/contradicting inputs и test corpus. ATT&CK используют как таксономию. Претензии к подозрительной задаче, службе или файлу требуют подтверждённой идентичности и контекста. Плановые инструменты и локальное ПО проверять отрицательными fixtures. [Защитная телеметрия](security/DEFENSIVE_SECURITY.md) · [Detection Technologies](security/DETECTION_TECHNOLOGIES.md) · [False Positives](security/FALSE_POSITIVES.md)

## 9. Algorithm Research Results

| Слой | Спецификации | Основные ограничения |
|---|---|---|
| Входы и доказательства | Multi-Source Verification, Evidence Correlation, Coverage Intelligence, Confidence Assessment | Совместимые поля и windows, underlying independence, точная entity, видимые counterexamples и unknown states. |
| История и отклонения | Baseline Learning, Temporal Anomaly Detection | Достаточное число окон одного режима, epoch, warm-up, пропуски и дрейф. Median/MAD и EWMA проверяются на holdout. |
| Объяснение здоровья | Root Cause Correlation, System Health Analysis, Hardware Health Analysis | Доказанную причину нельзя вывести из порядка событий. Нужны привязки устройств, windows, controls, field-level validity и осторожный разбор счётчиков. |
| Software и defense | Software Reputation Engine, Behavioral Analysis, Defensive Security Detection | Unknown и abstain сохраняются. Метрики оценки привязаны к версии rules и покрытию источников. |

Спецификации включают входы, историю, псевдокод, сложность/память, conflicting/missing behavior, fixtures и acceptance. Метрики предлагают раздельно оценивать coverage, precision/FP over host-day, delay, abstain и неверные joins. [Algorithm Research](algorithms/ALGORITHM_RESEARCH.md)

## 10. Proposed Architecture

В текущем `core.Registry` сохранить discovery, arbitration и source fallback. Предложить typed field reason/provenance в normalization boundary Windows adapters. `internal/app.Scans` сохраняет старые profiles и регистрирует gated checks. Контекст скана разделяет work по snapshot identity и time window. `internal/security.Evaluate` получает проверенные typed observations, `internal/scan` хранит outcomes, `report.Clean` отделяет приватность до persistence. Default CLI JSON остаётся совместимым, расширенные поля согласовать через явный режим или versioned contract.

TUI читает существующий асинхронный путь progress/cancel и отображает причины в detail view. TOML не вызывает произвольные команды. Markdown используется как справочник; машинные правила возможны только после schema/limits/license decisions и corpus validation. [Интеграция](architecture/INTELLIGENCE_ARCHITECTURE.md) · [Agent Handoff](01_AGENT_HANDOFF.md)

## 11. Implementation Priorities

- **P0.** R006 baseline gates, затем R001–R005. Корректные statuses, native Event Log, identity и bounded timeouts делают последующее сравнение достоверным.
- **P1.** R007–R019. Выбирать допущенные security/health/hardware поля с доступом на типичных Win11 системах и понятным fallback. Компоненты, не прошедшие gates, оставлять opt-in/исследовательскими.
- **P2.** R020–R025. Depth после верификации источников, privacy и истории.
- **P3.** R026–R028. Отдельная оценка форензики, vendor paths, Arm64 и rule import. [Roadmap](architecture/ROADMAP_030.md)

## 12. Performance and Resource Constraints

System-wide topology cache, короткий cache timestamps и bounded batch для запросов недорогих статусов. Disk, trust verification, WMI и event queries могут блокироваться, поэтому ограничить cap по файловым байтам/строкам, per-provider threads и time. В каждом профиле фиксировать p50/p95 total time, query count, CPU, peak RSS, history growth и причины таймаутов. Shared snapshot исключает повторные чтения с разными временными точками. Плановый гейт quick p95 ≤120% измеренного baseline требует подтверждения после серии холодных и прогретых запусков. Отдельно ограничить event caps и privacy объём исторических данных. [Линии источников и бюджеты](05_PROVIDER_MATRIX.md) · [Валидация](testing/VALIDATION.md)

## 13. Testing Strategy

1. Сохранить goldens для семи CLI/JSON профилей и exit codes Windows, TUI ConPTY, cancellation с partial history, config migration и Linux parity.
2. Проверить новые источники на Windows 11 разных выбранных build/SKU, двух токенах, локалях, оборудовании и состояниях драйвера.
3. Подтвердить раздельные denied, absent, disabled, stale, unsupported, partial, timeout и no evidence. Измерять delta actual coverage при неизменном scope.
4. Синтетически воспроизвести PID reuse, file swap, log rollover, empty data, native timeouts, hardware resets, known benign и rule negatives.
5. Сверить redaction, offline checks и resource budget на известных сценариях. [Верификация](testing/VALIDATION.md)

## 14. Security and Privacy Constraints

Текущий Windows токен, минимальные query rights, existing ACL checks и local data model. Избегать сетевых lookup в базовом режиме, явно задать offline trust/revocation context. Сохранять минимально достаточную provenance после redaction, без чужих профилей, командных строк, серийных номеров, recovery data, memory dumps и полных EVTX в обычном отчёте. Недоверенные XML/EVTX/PE/rules анализируются по размерам, типам, offsets и глубине. Research fixtures синтетические и агрегированные, архив содержит Markdown. [Правила источников и ограничения](06_SOURCE_REGISTRY.md) · [Форензика](forensics/DIGITAL_FORENSICS.md)

## 15. Release Strategy

Этап baseline отделить от реализации. Возможный 0.3.0 включает прошедшие P0/P1 на Windows, сохраняя freeze Linux 0.1.1 и контрактные гейты. P2 следует вынести после измерения телеметрической устойчивости и consent boundaries. P3 выпускается отдельно при доказанной применимости, приемлемом сопровождении и лицензиях. Предложение не закрепляет сроки без измерений. [Roadmap](architecture/ROADMAP_030.md)

## 16. Unresolved Questions

Не установлены native parity с текущими wrapper paths на всех редакциях/токенах, сроки cancelled calls на COM/Win32, WDDM/USB/RAID/ARM vendor coverage, фактическое улучшение и абсолютные latency budgets, сроки удержания evidence, легальный/практический scope каждого внешнего набора правил. Отсутствие Git metadata ограничивает привязку к commit. Для архитектурного решения нужен минимальный Windows стенд, эталонная 0.2.0 и согласованный список release scopes. [Пробелы](architecture/RESEARCH_GAPS.md) · [Исследовательское состояние](RESEARCH_STATE.md)

## 17. Final Recommendations

Утвердить в первом техническом задании сохранение CLI/JSON/TUI и read-only. Выбрать формат typed missing reason и event/process/file identities. Задать P0 acceptance с идентичным scope и доказать неухудшение базовых профилей. Для P1 выбрать провайдеры с устойчивыми низкими правами и высокой диагностической ценностью. Отложить срабатывания корреляции без достаточных evidence predicates и источников. [Backlog NACHT-R-001–006](03_IMPLEMENTATION_BACKLOG.md#nacht-r-001)

## 18. References

- Архитектурная граница и реальные интерфейсы. [Agent Handoff](01_AGENT_HANDOFF.md) · [Architecture Proposal](architecture/INTELLIGENCE_ARCHITECTURE.md)
- Бэклог, Windows/API и фактические probes. [Записи NACHT-R](03_IMPLEMENTATION_BACKLOG.md) · [Provider Matrix](05_PROVIDER_MATRIX.md) · [Верификация](testing/VALIDATION.md)
- Примеры первичных контрактов. [Microsoft EvtQuery](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery) · [Microsoft NVMe](https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices) · [NIST SP 800-86](https://csrc.nist.gov/pubs/sp/800/86/final)
- Обратные ссылки на документы по каждому внешнему ID. [Полный реестр первоисточников](06_SOURCE_REGISTRY.md)
