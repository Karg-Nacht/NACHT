# 14 · Архитектурные решения

Решения относятся к проекту Windows 0.3.0. **PROPOSED** обозначает будущую реализацию. **DOCUMENTED** относится к указанному исходному коду или контракту API. **UNVERIFIED** требует отдельного опыта.

## Принятые решения

| ADR | Решение | Рассмотренная альтернатива и цена |
|---|---|---|
| ADR-01 · Orchestration | Один Autonomous Core для всех зарегистрированных источников, один Scan Engine для проверок. Добавить scoped field selection на существующих registrations. | Новый executor как владелец discovery и policy создал бы второй источник truth. Bounded native workers остаются под Core admission, до scoped adapter. |
| ADR-02 · Wire contract | Нативные модели остаются внутри Win wiring, семантика `scan.Record` совместима. Evidence-v1 используется TUI и явно запрошенными CLI вызовами. | Добавить properties в default JSON легче, но это ломает строгих потребителей и nullability expectations. Две проекции требуют отдельной acceptance matrix. |
| ADR-03 · Storage | Новый payload — optional sidecar того же Store c digest исходного record, общей блокировкой и atomic write на файл. | Переписать все записи в envelope или заменить Store базой было бы рискованно для rollback. Два файла требуют явного partial-storage результата, cleanup orphaned v1 и согласованной ротации. |
| ADR-04 · Provenance | Field/epoch/scope и documented source family определяют сравнимость. Результат с конфликтом сохраняет обе линии свидетельств. | Приоритет целого provider payload теряет доступные поля второго GPU. Голосование wrappers даёт ложное corroboration. |
| ADR-05 · Entity identity | Exact identity обязательна для утверждения ownership/lifetime. Incomplete identity даёт contextual/candidate link. | PID, display name или path проще, но дают ложные связи при reuse, смене диска и reparse. Bracketing требует большего числа чтений и даёт меньше exact matches при PPL. |
| ADR-06 · Coverage | Каталог ожидаемых фактов до опроса, freeze динамических boundaries и явный open scope. | Деноминатор только attempted/visible упрощает score, но повышает его при отказе наиболее сложных источников. |
| ADR-07 · Native lifetime | Таймаут ожидания и фактический lifetime worker учитываются отдельно. | Повторный запуск blocked COM call и принудительный teardown другого thread создают утечки и UB. Self-hosted subprocess может дать жёсткое завершение изоляции после доказательства необходимости. |
| ADR-08 · Security | Typed predicates и offline trust с явной policy, выводы требуют наблюдаемых предпосылок. | Скрытая cloud lookup и общий «malice score» добавили бы egress и необъяснимость. Статус revocation остаётся unknown в текущем offline режиме. |
| ADR-09 · Platform | Windows 11 x64 target, Linux 0.1.1 freeze. | Cross-platform rewrite и Windows Server/ARM64 первой волны расширяют scope до непроверяемых матриц. Чистые модели допускаются в shared packages при позеленевших Linux regression gates. |
| ADR-10 · TUI | Сохранить flat primary navigation, вложить evidence/coverage в существующие экраны и details. | Отдельная вкладка на каждый алгоритм усложнит маршруты и клавиши. Состояние back, scroll и resize требует тестирования через текущий Bubble Tea model. |
| ADR-11 · Release scope | R006 → R001/R004 → R002/R003/R005, шесть ограниченных P1 и R020 в релизе. | В раннем Phase 0 roadmap экспериментальные GPU/storage маршруты предлагались для 0.3.0. До driver/transport/identity gate их включение не подтверждено. Прототипы остаются доступны через research. |
| ADR-12 · Runtime | Существующие Go deps и системные API. Опциональные источники требуют версию, bounded execution и подходящий scope. | Дополнительный драйвер/долгоживущий агент может дать больше telemetry, но расширяет runtime requirements и проверку безопасности. |

## Расхождения, разрешённые по коду и первоисточникам

| Формулировки в материалах | Уточнение для реализации |
|---|---|
| Исследование называет registry центральным для providers. Phase 0 показывает прямые вызовы WMI, COM и utilities из checks. | Оба описывают разные маршруты 0.2.0. Core уже управляет telemetry, а onboarding существующих scan-first adapters делается по одному с переиспользованием их функций. `Check.Capabilities` в Engine только metadata. [Registry](../../../internal/core/registry.go) · [Scope](../../../internal/scan/scan.go) · [Inventory](../../../internal/app/inventory_windows.go) |
| R002 описывает native route, нынешний результат называется «Windows event errors». | Источник 0.2.0 — `wevtutil qe` System/Application, levels 1/2, семь дней, до 30/newest. Native API DOCUMENTED, а его эквивалентность и доступность для текущего набора каналов UNVERIFIED. Query handle сохраняет thread ownership. [Коллектор](../../../internal/app/inventory_windows.go) · [EvtQuery](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery) · [EvtNext](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtnext) |
| R003 вводит новые стабильные process refs, Security Inspector уже сравнивает timestamps. | Существующая проверка относится к process detail/path. Endpoint rows кэшируются по снимку с PID, и существующее сравнение не связывает lifetime с моментом capture IP Helper. Сохранить повторную проверку detail и добавить bracketed join для endpoints. [Processes](../../../internal/app/security_windows.go) · [Endpoints](../../../internal/app/network_windows.go) |
| R005 описывает «offline trust», baseline уже имеет WinTrust для embedded и catalog signatures. | Доработка identity/cache и policy disclosure поверх `InspectFile`. `CACHE_ONLY_URL_RETRIEVAL` вместе с `REVOCATION_CHECK_NONE` поддерживает scoped offline verdict. Ответ о состоянии отзыва этим режимом не устанавливается. [InspectFile](../../../internal/security/file_windows.go) · [WINTRUST_DATA](https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data) · [FILE_ID_INFO](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info) |
| SCM fallback в Phase 0 и R007 выглядит как уже имеющийся config route. | Текущий код при пустом WMI service list использует SCM display name/state/PID. Новый native config — поля по `SERVICE_QUERY_CONFIG`, с ACL на конкретную службу. [Services](../../../internal/app/security_windows.go) · [QueryServiceConfigW](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw) |
| GPU budget упоминается рядом с VRAM health и usage. | DXGI budget/current usage имеют process scope. Разделить process memory, adapter memory, GPU engine utilization и vendor telemetry. [DXGI](https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo) |
| Быстрый MSI inventory из Win32_Product и WUA «история и доступные обновления» попадают в смежные исследовательские строки. | Win32_Product может запускать consistency check MSI. WUA history берётся через локальный synchronous QueryHistory, без request на поиск или установку обновлений. [MSI side effects](https://learn.microsoft.com/en-us/troubleshoot/windows-server/admin-development/windows-installer-reconfigured-all-applications) · [WUA QueryHistory](https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory) |
| Phase 0 — статический аудит, research validation report содержит VERIFIED observations. | Первое относится к исходникам, второе к ограниченным пробам одного standard-token build 26200. После сверки метки сохраняются в собственных scope. [Phase 0](../../DEEP_COVERAGE_AUDIT.md) · [Полевые пробы](../../../research/testing/VALIDATION.md) |

## Решения Wave 03

- Расширенные источники Windows регистрируются в Autonomous Core при запуске `evidence-v1`. Формат sidecar v1 получил необязательный массив `windows_intelligence.diagnostics` с отдельными scope, source, timestamp и статусами пропусков. Стандартные планы и JSON сохранили прежний контракт.
- PnP, Storage Spaces и Task Scheduler связывают снимки внутри процесса по псевдонимам с локальным случайным ключом. Общий ключ процесса даёт точное сопоставление во время сбора. При следующем запуске создаётся новый ключ.
- Идентичность WDDM связывается с DXGI по полному LUID. Storage раздельно представляет GUID тома, extents и номер диска. Доступность NTFS dirty flag учитывается независимо от SMART и контроллера.

## Незакрытые решения и опыты

| UNVERIFIED | Эксперимент и результат для решения |
|---|---|
| Native stall, COM threading, cooperative cancel | Инъекция WMI/COM/WinTrust stuck work, 100 повторов bounded requests, handles/threads after drain. При плохой доступности предложить isolated same-binary worker с prototype benchmark. R004. |
| Event Log retention, ACL и wrapper parity | Два Win11 x64 builds, два токена, clear/rotation/disabled VM fixtures, comparison same query cutoff и code mapping. R002. |
| File TOCTOU и offline trust | Race fixtures с junction/file replacement, hardlink и file-ID access на реальных FS. Подтвердить strategy component no-follow и отсутствие network activity. R005. |
| Hardware identity | Hybrid GPU, USB bridge, Spaces/RAID/NVMe + unplug/driver reset. Подтвердить LUID и storage extent mapping, проверить 128-bit counters. R010–R013/R025. |
| Scope AV/Boot | WSC/Defender passive, стороннее AV, managed firewall и vTPM/locked volumes в VM, standard/elevated. Scope boot/FVE покрывает следующий release. R017/R018. |
| Отчёт и retention | Mixed v0/v1, fail halfway to dual write, corrupted sidecar, rollback после pruning, сравнить max I/O. Утвердить 2/32 MiB после measurement. R020. |
| Нагрузка, coverage gain и пороги FP | Снять paired p95/CPU/peak working set и сравнить O/A/U/N на freeze manifest. До review не обещать latency и precision. Для anomaly/security cycles train→holdout, отдельно release thresholds. R006/R021/R024. |
| Лицензии optional hardware SDK и rule catalogs | Проверить конкретные версии, redistribution, vendor support и bounded parser costs. Retain numeric IDs и provenance, пока лицензия и формат не утверждены. R025/R027/R028. |

[Research Gaps](../../../research/architecture/RESEARCH_GAPS.md) · [Validation](11_TESTING_AND_VALIDATION.md)
