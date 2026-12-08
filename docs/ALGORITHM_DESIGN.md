# Algorithm Design · NACHT 0.3.0

Проект для Windows. Алгоритмы ниже ещё не реализованы. Текущие точки опоры — [scan.Result/Record](../internal/scan/scan.go#L89), [core.Assessment/Sample/Health](../internal/core/registry.go#L18), [deterministic security rules](../internal/security/rules.go), [сохранённые отчёты](../internal/report/history.go) и [resource rules](../internal/app/resource_rules.go). Задача — расширить имеющиеся входы и различить качество наблюдений, итог диагностики и причины пропусков. Подробности API/прав по доменам в [F01–F30](PROVIDER_FALLBACK_MATRIX.md).

## Модель причин недоступности и JSON

### Совместимость

- Сохранить имена, типы и смысл `checks[].check_id/status/error/summary/data/evidence/finding_ids`, `record.status/canceled`, текущие exit codes, формат существующего `data` и IDs проверок. Причины вычисляются дополнительно, включая INFO/WARNING при неполном покрытии. `status` остаётся результатом проверки в текущей семантике.
- В контракте расширенного отчёта предложены необязательные `checks[].coverage`, `checks[].availability_issues` и `record.coverage`. Отсутствие расширения означает legacy/неизвестную полноту. Отличать его от пустого списка проблем при подтверждённом полном охвате. Не пытаться задним числом определять код из текста `error`.
- Для внешних клиентов со strict schema сохранить стандартный JSON без новых полей при переходе и дать явную форму расширенного JSON с opt-in на уровне отчёта/экспорта. В новом формате `availability_version: 1` обозначает версию только расширения; `version` остаётся версией NACHT. Внутренний store может сохранять новое расширение под той же схемой legacy-полей. Старый [report.Decode](../internal/report/report.go#L141) использует decoder без `DisallowUnknownFields`, поэтому чтение аддитивных полей возможно, а старый process, прочитавший и записавший отчёт, их потеряет. Для неизвестных будущих кодов сохранить сырой code и показывать общую причину.
- Хранить причины на уровне capability/объекта/поля/scope и отдельного provider attempt. Ошибки независимых ветвей получают отдельные записи. Существующий `core.Status` оценивает provider/sample и не подменяет `scan.Status`. Поле `impact` различает потерю наблюдения, снижение надёжности и ограничение охвата даже при наличии данных.

### Словарь версии 1

| Code | Доказуемое условие / источник | Отображение при существующей логике и действие |
|---|---|---|
| `not_applicable` | Нет требуемого объекта/контекста по положительному тесту. Например, firmware API сообщил legacy BIOS для UEFI-переменной. | Legacy status зависит от check. Исключить подтверждённый N/A из соответствующего знаменателя. |
| `unsupported_platform` | Подтверждённое ограничение Windows build/SKU/архитектуры/API, missing export с известной границей. | UNAVAILABLE когда capability обязательна и нет эквивалента; искать системный эквивалент. |
| `unsupported_device` | Драйвер или провайдер явно не поддерживает конкретную операцию у определённого устройства. | Metric остаётся nil. Возможен alternate; пустой результат и отсутствие права недостаточны, чтобы назначить этот код. |
| `disabled_by_config` | Настройка отключила collector, fallback либо строго optional scope. | Зафиксировать какой именно этап пропущен. Для существующих проверок сохранить текущую проекцию, включая legacy ERROR для disabled storage. |
| `provider_not_configured` | Нет пути sensor JSON, а capability требует его. | Не повторять чтение до изменения настроек; альтернативный scope — отдельный attempt. |
| `provider_missing` | Известный установленный интерфейс/модуль/сервис/бинарник не найден при допустимом способе discovery. | Искать следующую разрешённую ступень. Дифференцировать missing file и unreadable path. |
| `provider_unreachable` | Provider существует, но метод/служба/transport недоступны; например, подтверждённая ошибка RPC или остановленная служба. | Retry ограничен оставшимся бюджетом и backoff, использовать доступное независимое наблюдение. |
| `access_denied` | Access denied по ACL/namespace/object. Win32 5, HRESULT 0x80070005/0x80041003 при корректном происхождении кода. | Частичный итог или UNAVAILABLE в текущей ветви; альтернативу проверять с тем же токеном. |
| `privilege_required` | Win32 1314, известный elevation gate, документированная privilege недоступна текущему токену. | Указать правовой контекст и возможность источника с меньшими правами. Exit 5/740 учитывать с source/operation, без обобщения на все утилиты. |
| `identity_unverified` | Нет creation time/handle ID, объект исчез либо источники не смогли доказать, что говорят об одном объекте. | Не использовать неподтверждённое сопоставление для finding. Пропущенный объект не эквивалент failed verification. |
| `missing_value` | Объект видим, provider вернул null/N/A для данного поля без доказанного unsupported. | Оставить наблюдение поля неизвестным. Проверить другой источник с той же семантикой. |
| `warmup_required` | Для counter delta не хватает двух пригодных наблюдений в монотонном времени. | Подождать ровно один разрешённый интервал либо вернуть причину с областью. |
| `stale_data` | Возраст/clock drift вышел за допустимое окно. | Можно показать explicitly stale значение из последнего успеха, исключить из текущих правил. |
| `invalid_response` | Декодер зафиксировал неверный формат/encoding/диапазон или неизвестный результат DISM. | Не подставлять 0 или pass; опробовать другой путь, сохранить структурный raw code и безопасную причину. |
| `provider_error` | Произошла ошибка без надёжной классификации. | Задокументировать домен Win32/HRESULT/exit/transport, отсутствие распознанной причины не становится unsupported. |
| `timeout` / `canceled` | Истёк дедлайн или получена отмена. Указать stage profile, check, provider либо queue. | Текущие TIMEOUT/SKIPPED, возможные частичные batches. После cancel новых attempts нет. |
| `collector_busy` | Такой сборщик ещё занимает slot или выполняется в registry. | Legacy UNAVAILABLE для той же проверки, рекомендуемое действие wait/backoff, без дублирования. |
| `collection_limit` / `output_limit` | Достигнут cap enumeration/количества, или не помещается result report. | Многомасштабное усечение, counts с exact/lower-bound. Предел не классифицировать как unsupported. |
| `serialization_failed` | Проверенный marshal/encoding error. | Сохранить счёт и безопасные метаданные. Отличать от размера. |
| `conflicting_sources` | Два пригодных сравнимых наблюдения вне допуска. | Показать противоречие и оба evidence refs, не повышать confidence до выяснения. |
| `not_evaluated` | Нужный scope не выбран или worker не дошёл до него. | Отличать planned/selected; для невыбранных checks описывается только агрегированным манифестом, без новых legacy results. |

Пустая успешно прочитанная таблица/канал с известным охватом — валидное наблюдение с нулём элементов. Для `EnumDeviceDrivers` с нулевыми адресами при известной Windows 11 24H2/правах результат обрабатывается как ограничение доступа, хотя вызов мог формально завершиться успешно. [Поведение EnumDeviceDrivers](https://learn.microsoft.com/en-us/windows/desktop/api/psapi/nf-psapi-enumdevicedrivers).

Пример фрагмента предлагаемого расширенного отчёта. В примере `samples_expected` отражает известный scope, `legacy data` имеет прежнюю структуру.

```json
{
  "availability_version": 1,
  "checks": [
    {
      "check_id": "hardware.telemetry",
      "status": "UNAVAILABLE",
      "summary": "CPU and memory sampled, GPU temperature unavailable",
      "coverage": {
        "state": "partial",
        "scope": "gpu.temperature",
        "samples_collected": 1,
        "samples_expected": 2,
        "denominator": "exact"
      },
      "availability_issues": [
        {
          "code": "missing_value",
          "impact": "missing",
          "capability": "gpu.temperature",
          "entity_ref": "gpu-2",
          "provider": "nvidia-smi",
          "stage": "parse",
          "attempt": 1,
          "observed_at": "2026-12-05T12:00:00Z",
          "retryable": false
        }
      ]
    }
  ]
}
```

В схеме `state` принимает `complete/partial/unobserved/unknown/not_applicable`, `impact` — `missing/degraded/truncated/conflict`. Для access и native errors предусмотреть необязательные `native_error: {domain, code}`, для window и attempted sources — `window_start/end` и item-level references. `retryable` относится к тому же scope/провайдеру/токену. Канонический entity ref должен быть ограничен локальным отчётом/историей по выбранной retention policy. Редактировать причины и provenance до записи на диск; не сохранять ключи восстановления, raw security payload, дополнительную командную строку, полные SID/path сверх действующих правил безопасности отчёта. Для расширений ввести бюджеты per-check до общего 16 MiB. При несогласованности `data` и coverage legacy-выход сохраняет нынешнюю проекцию, расширение помечает потерю исходных строк.

**Оценка.** Средняя сложность, высокая польза. Использовать текущие errors/Win32/HRESULT, `report.Clean/Decode` и Windows adapters. Права остаются у исходной операции. Основной риск — разлом строгих JSON клиентов и неверная интерпретация legacy отсутствующих полей. Тесты golden v0.2/v0.3 в обе стороны, строгая схема default JSON, исторический decode/diff/export, unknown reason, redaction и record budget, joined error и empty scope.

## Multi-Source Verification

**Вход** — capability/поле, тип и объём ОС/данных, entity key, scope, timestamp/window, source family, provider status, допустимый возраст и tolerance. Registry уже выбирает провайдер на capability и может выбрать available вместо partial, но не гарантирует выбор отдельно для каждого устройства. [Current arbitration](../internal/core/registry.go#L426).

1. Выполнить probe support с текущим токеном и bounded timeout; образцы маркировать source family. Первичный native source используется первым, если права и версия подтверждены.
2. Сравнить объект и физический смысл величины, привести единицы/scale. Если семантика отличается (GPU process budget vs adapter memory, FVE encryption vs active protection), создать независимые поля.
3. Для отсутствующих/устаревших полей выбрать доступный fallback из той же semantic class, сохранив исходную причину. Позволить пополнять данные по объектам (например, GPU0 и GPU1), выставлять `conflicting_sources` при измеримом противоречии. Для F04 двухполосный допуск по времени/значению задаётся документацией counters и калибровочными тестами, глобального допуска нет.
4. Ограничить число попыток и concurrency оставшимся дедлайном. Закончить после достаточного quality либо исчерпания бюджета. `fallback_enabled=false` сохраняет configured preference и причину отказа, остальные источники не улучшают результат скрыто. EvtQuery и wevtutil либо CIM и cmdlet на одном backend не получают два голоса.

**Выход** — выбранный sample, comparable corroboration, rejected attempts/причины и эффективное покрытие. **Оценка** — высокая сложность и польза. APIs DXGI/PDH/SetupAPI, IP Helper, `Evt*` и WMI текущих источников; доступ по per-provider ACL. Риски — смешение counter semantics и лишняя задержка. Тесты partially overlapping GPUs/volumes, mismatch entity, fallback disabled, primary stale/denied/partial, независимые и зависимые источники, timeout на каждом этапе. [F04, F07, F09, F14](PROVIDER_FALLBACK_MATRIX.md).

## Evidence Correlation

Создавать факты и типизированные рёбра в пределах scan, затем логически известного окна. `ProcessKey=(boot session, PID, creation time)`, `FileKey=(volume/file ID, version metadata, trust policy)`, `EventKey=(channel, log instance/bookmark, record ID)`, `VolumeKey=GUID`, `AdapterKey=LUID` с текущим boot scope. Device instance IDs и service names зависят от scope. Формировать связь `observed_owner` только если идентичность процесса проходит проверку вокруг момента endpoint snapshot; otherwise связь `candidate_owner` с reason. Отсутствие creation time запрещает использование этой связи для правила с высокой confidence. File trust относится к handle, package signing — к catalog/INF, отдельное ребро при доказанном соответствии.

Набор требований правила хранит IDs всех подтверждающих фактов, наблюдённое время каждого, source family и gaps. Дедупликация общих фактов не удаляет разные по смыслу findings; текущие finding IDs/fingerprints сохраняются для legacy. Корреляции добавляется отдельный stable key, где изменение процесса или evidence window действительно меняет сущность. Слабые свидетельства не повышаются простым подсчётом.

**Оценка** — высокая сложность и польза. APIs process times, FileIdInfo, IP Helper, EvtRender, SetupAPI/CfgMgr32 и SCM. Требуется доступ к конкретным объектам/каналам, обычно частично без повышения. Риски PID reuse, reparse/rename и неверный склейщик по имени. Тесты pid-reuse в пределах 2 с, два одноимённых устройства, file replace, alias/hardlink, Evt record reuse после очистки и совпадающий time с другим entity. [F12–F17, F19, F25](PROVIDER_FALLBACK_MATRIX.md).

## Temporal Anomaly Detection

Штатный start/end perf sample и общие правила threshold/hysteresis расширить bounded рядом достоверных, уникальных по collected timestamp наблюдений. Завести sequence по capability/entity/provider generation, использовать monotonic elapsed при расчёте дельт. Warm-up, переход источника, sleep, reset и неполное окно разрывают сегмент; повторно использованный Registry cache не увеличивает число точек. Для rate хранить counter base/interval, агрегации выбирать согласно физическому смыслу. Поддержать фиксированные пороги с гистерезисом на первом этапе. Например, допуск sustained только после трёх новых точек, суммарной минимальной длительности и без gap больше двух ожидаемых интервалов. Калибровать на fixtures, а общий `sustained_seconds` сохранять как настройку.

После накопления достаточного объёма сопоставимых локальных окон использовать медиану/MAD или quantiles для отклонений. При нулевой MAD применять абсолютный нижний порог погрешности; сравнивать сходные provider/boot/workload contexts и отмечать недостаток baseline. Для perf сохранять покрытие интервала, статистику и ограниченный ряд в расширении, исходный формат `data` — прежний.

**Оценка** — высокая сложность, высокая польза. Источники PDH/`GetProcessTimes/GetPerformanceInfo`, GPU/storage providers и текущие timestamps; права на counters и процессы. Риски — cold start, cached points, false spike на wrap и переобучение baseline. Тест time series replay с synthetic monotonic time, bursts vs sustained, missing intervals, reboot, supply reset, duplicate ticks и несовместимой сменой provider. [F02–F08, F15](PROVIDER_FALLBACK_MATRIX.md).

## Root Cause Correlation

Применять явные Windows-гипотезы к проверенным рёбрам, а не ранжировать любые события по близости времени. Пример storage hypothesis: устойчивое ухудшение latency физического диска, запросы/очередь на том же device/volume path, структурированный disk/Storport/NTFS event вокруг начала. Хранить минимально нужное окно времени, expected order, join conditions, supporting/contradicting evidence и visibility. Если видны high latency и commit pressure одновременно, сохранить обе гипотезы и запросить подтверждение per-process I/O или paging в следующих разрешённых данных. Если event channel закрыт, уточнить evidence gap. Без причинного различения вывод — связанные наблюдения или вероятная гипотеза. Причинность не следует из совпадения timestamps.

**Оценка** — высокая сложность, средняя/высокая польза. APIs Evt* для журналов, PDH/Storage для topology и intervals, `GetProcessIoCounters`/SCM для атрибуции; ACL каналов, устройств и процесса. Риски — общий симптом, ложное совпадение, скачок времени. Тест replay подтверждённого и искусственного отрицательного примера, одинаковое время на другом диске, конкурирующая гипотеза, clock skew, false roots на отсутствующем WMI и частично видимом log. [F07–F08, F14–F15, F19](PROVIDER_FALLBACK_MATRIX.md).

## Coverage Intelligence

Ввести Windows manifest `check → fields → scopes` с required/optional и статусом применимости. Scope может быть таблицей protocol/family, known folder, namespace, volume, adapter или channel. До сбора фиксировать selected/optional/out-of-profile. На выходе фиксировать planned, attempted, readable scopes, expected entities (где известно), collected, valid, complete empty, stale, truncated и unattempted с причиной. Для известного знаменателя публиковать отношение валидных ожидаемых наблюдений. Для неизвестного — числа и `unknown`/`lower_bound`. Disabled optional scope отображать отдельно, подтверждённый N/A исключать из denominators. Сохранять coverage по сущности, по профилю и по семейству capability. Не выводить машинный процент из смеси сети, дисков и защиты с разными единицами.

Quick требует только обязательства собственного манифеста. Если `startup.wmi` не выбран, это scope `out_of_profile`. Если selected WMI дал пустую доступную выборку и scope подтверждён, coverage complete для этой выборки. Если та же проверка получила access denied, видна attempted/unknown coverage. История сравнима только по версии манифеста, scope/tokens и semantic class. Формировать suggestions по причинам, например `collect_with_access`, `wait_for_budget`, `configure_existing_sensor_source`, без автоматического повышения.

**Оценка** — средняя сложность, высокая польза. APIs существующего Registry/App/Report и счетчики источников. Права применяются к каждому collection, оценки новых разрешений сама модель не требует. Риски завышения coverage по прерванным или скрытым таблицам. Тесты всех профилей/настроек, empty vs denied, partial families, caps, cancel до/после запуска и сопоставление с legacy reports. [F09](PROVIDER_FALLBACK_MATRIX.md) · [План](IMPLEMENTATION_ROADMAP_030.md).
