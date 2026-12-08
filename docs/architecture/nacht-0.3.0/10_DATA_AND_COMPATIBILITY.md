# 10 · Данные, CLI и миграция

## Контракты 0.2.0

| Surface | Поведение, сохраняемое в 0.3.0 |
|---|---|
| Cobra | Существующие root commands, telemetry, capabilities/providers, discover, control, Windows `scan/security/reports`. `scan [profile]`, `checks`, `--plan, --json, --details, --progress, --checks, --include, --duration`. `security status/findings/inspect/review/rules`, `reports list/show/export/compare`, report formats html/json/markdown/txt. |
| Stdout/stderr | JSON остаётся единственным структурированным документом stdout, progress и ошибки — stderr. Text и JSON plan не выполняют collection. Custom validation сохраняется. |
| Exit | Успех 0, общая ошибка 1, confirmation 2, permission 3, unsupported 4, отказ Windows control в read-only режиме 5, scan partial/overall deadline 6, FAILED 7, отмена 130 при возвращении `context.Canceled`. Зафиксировать приоритет совместно возвращённых ошибок, включая ошибки записи. |
| Legacy wire | `scan.Record.Version` — версия приложения. `Checks`/`Findings`, field names, types, null/omit rules, shape `Data`, `Check.Status`, record status, ordering, fingerprints и lifecycle сохраняют контракт. Native provider может вернуть новое значение того же поля. |
| Windows TOML | Schema 2, `config.Bootstrap` mig/backup, preferences и fallback state, user/system-fallback paths и validation. `Security.Enabled`, hash, temporary paths, network context, report format/redact и deadlines действуют как в 0.2.0. |
| Linux | `schema_linux.go` = 1, `version_linux.go` = 0.1.1 и Linux stubs/behaviors. Windows bindings либо `_windows.go`, либо вызов чистых типов только из Windows entrypoint. Git отсутствует, поэтому baseline files и artifacts зафиксировать по хэшам в R006. |
| Тесты | `internal/cli/intelligence_windows_test.go`, `root_test.go`/`autonomous_test.go`, `internal/report/report_test.go`, `internal/config/schema_windows_test.go` и ConPTY — стартовые regression gates. |

[CLI](../../../internal/cli/intelligence_windows.go) · [Exit mapping](../../../internal/cli/root.go) · [Config](../../../internal/config/bootstrap.go)

## Явный контракт evidence-v1

- Предлагаемый флаг `scan PROFILE --json --schema evidence-v1` включает enrichment и писатель v1. `reports show SCAN_ID --json --schema evidence-v1` читает хранимую форму. Только эти два entry points и Windows TUI включают расширенный путь. Опущенная `--schema` использует существующие режимы. Evidence-v1 в CLI требует `--json` и фактического запуска (без `--plan`). Запрещены неизвестные schema values и использование флага с `scan checks` или другими подкомандами. Отклонить опции до запуска checks или записи. R006 сравнивает help и dispatch.
- Формат `{schema:"nacht.evidence.v1", scan_id, record, evidence_state, manifest, entities, attempts, observations, coverage, explanations}`. `record` — прежняя wire projection, из Store. Envelope scan/attempt/ref IDs валидируются. Массивы присутствуют как `[]`, отсутствующее expected value `null`. Enum и semantics стабильны в пределах version. Совместимое добавление optional fields требует decoder fixture. Новая несовместимость создаёт новый именованный schema ID. Sort keys фиксированы, время UTC, native code «domain+code» без необработанного текста. Типы и правила в [03](03_EVIDENCE_AND_IDENTITY.md).
- `evidence_state`: `complete` для сохранённого доступного envelope (coverage может быть partial). `partial` при усечении cap с реальными reasons. `unavailable` при отсутствии/повреждении/неизвестной версии sidecar или legacy scan. Последний случай отдаёт существующий record, null manifest/coverage и пустые массивы с typed issue. Порядок lifecycle/exit legacy при чтении остаётся прежним. Ошибка целостности record сохраняет текущую ошибку `Store.Load`.
- Windows TUI получает тот же in-memory projection после redaction и отдаёт данные существующим detail views. Legacy CLI продолжает существующий сбор с P0 коррекциями и семантически эквивалентными P1 fallbacks. P1 дополнительные источники и R020 выводы доступны в evidence surface. Набор checks и statuses v0 не растёт из-за v1-only enrichment.

Сокращённый пример v1-наблюдения при подтверждённом отказе чтения канала. Строки `ent-2` и `try-3` разрешаются в том же envelope. `observed_at` фиксирует момент отказа, `window` остаётся запрошенным интервалом. `value` показывает, что число событий неизвестно.

```json
{
  "id": "obs-8",
  "check_id": "system.events",
  "field_id": "eventlog.window.records",
  "entity_id": "ent-2",
  "attempt_id": "try-3",
  "scope": {"kind": "channel", "key": "ent-2", "selector": "critical-error-v1"},
  "observed_at": "2026-12-05T11:32:18Z",
  "window": {"start_at": "2026-11-28T11:32:00Z", "end_at": "2026-12-05T11:32:00Z"},
  "state": "missing",
  "reason": "permission_restricted",
  "value": null
}
```

## Атомарность и retention

`report.Store` сохраняет существующий `scans/<32-hex>.json` с текущим lock scheme. Предлагаемое расширение `scans/<id>.evidence-v1.json` игнорируется legacy `records()`. v1 sidecar содержит canonical payload без копии record, digest которого записан как ссылка на committed v0 bytes. Envelope формируется на чтении. Граница записи — один lock, сначала `Clean(v0)` и redact v1 allowlist, затем v0 commit с lifecycle и sidecar commit через `localfile.Write`. Readers открывают v0, затем compatible v1 и проверяют scan ID/version/digest в том же consistent snapshot или повторяют чтение один раз на race. При сбое v1 base record остаётся доступен, TUI и v1 CLI получают typed storage limitation. Повторный save того же ID идемпотентен для sidecar, при несовпадении digest старый sidecar не используется.

Count limit берётся из настроек (100 default, 1..250). Legacy v0 сохраняет 16 MiB/record и 128 MiB per valid v0 retention. Sidecar cap 2 MiB/item и 32 MiB sum, newest-first относительно сохранившихся v0. Prune касается файлов с валидным локальным ID, проверенным типом и внутри разрешённого Store root. Под lock сначала пишем свежий record, затем удаляем только eligible older sidecars и orphaned sidecars. Неизвестные/повреждённые payloads не загружать. При rollback 0.2.0 не видит extras, follow-up 0.3.0 игнорирует несовпадающий digest и подбирает orphan sidecars. Config migration в 0.3.0 не нужна. Schema version остаётся 2. Эксперимент удаления/пересохранения между версиями — R006.

## Редактирование и сравнение

- Текущее `report.Clean` сохраняется как legacy contract. v1 применяет field allowlisting при collection и перед output/store: исключить raw command line/args/env values, credentials, raw XML/messages, usernames/SIDs, unneeded exact paths, IP/ports только по явно разрешённому network scope с redaction policy. Runtime-only raw object discarded после projection, включая debug/progress. Canonical error codes, labels и relative contextual refs допустимы.
- v1 entity IDs случайные/локальные для scan. Устойчивое сравнение использует only allowlisted pseudonyms при валидном локальном key в user state, иначе scope comparison без entity pairing. Сырые stable IDs mapped до сериализации. Ключ ОС/истории не экспортируется. Не использовать public hash коротких токенов для pseudonymization. User setting `reports.redact_sensitive_data` сохраняет смысл v0, а minimum data minimization v1 обязательна для любого режима.
- `reports compare` сохраняет legacy change list. Evidence detail/comparison вычисляет only overlapping domain: тот же semantic field, profile manifest, scope, token class, epoch where needed, evidence state. «Отсутствует после» считается resolved только после подтверждения полного applicable scan того же required scope и наблюдаемого отрицательного факта. В иных случаях `unknown`, `scope_changed` или `not_comparable`. Historical v0 не переоценивается, разница в покрытиях поясняется.
- R021 будущего этапа хранит агрегаты отдельно по versioned strata в том же per-user state, ≤1 MiB, ≤30 d, opt-in. Обучение использует измерения, разрешённые privacy policy v1, и отдельный срок. Долгосрочный raw timeline и online reputation не добавляются.
