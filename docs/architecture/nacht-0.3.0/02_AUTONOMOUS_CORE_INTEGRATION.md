# 02 · Интеграция Autonomous Core

## Текущее поведение

`core.Registry.RegisterCapability/Register` валидируют capabilities и providers. `Poll` планирует probe/collect, учитывает платформу, interval, busy/provider timeout и backoff. Вызов с `wait=false` оставляет работу асинхронной. `stateOf` проецирует ошибки в общие состояния. `assess` сортирует по preference, priority, ранее выбранному ID и стабильному ID. При заданном preference и отключённом fallback альтернативы не становятся выбором. `readings` проверяет stale и null. `Data` отдаёт payload конкретного провайдера, `Capabilities` и `Providers` обслуживают CLI и TUI. Лимит слотов сохраняется за заблокированной нативной работой. [Registry](../../../internal/core/registry.go) · [Wiring](../../../internal/app/providers.go)

Одна запись `Assessment.Selected` не описывает две разные сущности или частично перекрытые поля. `Sample.Reason` строковый, `Observation.Data` не имеет гарантий окна. `finish` заменяет текущую коллекцию даже при отказе. Таймаут может завершить видимый опрос до реального выхода адаптера. Добавить отдельный логический взгляд на существующие provider instances.

## Аддитивные контракты

Ниже — предлагаемые контракты, имена можно уточнить при реализации с сохранением семантики.

| Точка | Добавление | Потребители и обратная совместимость |
|---|---|---|
| `Metadata` | Необязательные описания поля, scope, family, version/ABI, класса ожидания. Проверяются рядом с `Register`. | Существующие регистрации допустимы. Новая семантика вне сериализуемых legacy DTO, прежние `Capability.ID` и preferences сохраняются. |
| `Observation` | Append-only immutable batches, окно и статус попытки. v1 представление преобразуется один раз из нормализованных фактов. | Старый `Collect(ctx) (Observation,error)` работает дальше. Передача request scope и emit допускается через Windows-адаптер с явно типизированным входом, без изменения обязательной сигнатуры. |
| `Registry` | Scoped collect/select на тех же registrations, scheduler и health. Запрос содержит field requirements, predicates scope, epoch, cutoff и политику optional sources. | App вызывает новый путь внутри checks. `Poll/Data/Capabilities/Providers` остаются доступны. Integration golden сравнивает v0 порядок и JSON. |
| `Health` | Немаршалируемое состояние attempt, last usable point, класс отказа и фактическое наличие running worker. | Старые `Discovery/Health/Timeouts/Selected` остаются, новые diagnostics читают view отдельно. Последний успех датирован реальным измерением, а не временем отказа. |

Windows check-first collectors переводятся по одному. Их существующий `Run` вызывает зарегистрированный source через scoped collect, плод `Data` и legacy текст формируются там же. Один provider вызван один раз для совместимого запроса. Для event window и ACL разный view допускается только при разных scope keys. Registry владеет источником, Engine владеет планом checks. `scan.Input` несёт явную ссылку на per-run context, которую Windows wiring инициализирует вне JSON. CLI plan и `Scope` обходятся без provider side effects.

## Выбор поля

1. Определить ожидаемый key `(field ID/version, entity, scope, window, semantics)`. Совпадение ID capability необходимо для legacy preference, но не гарантирует эквивалентность.
2. Отфильтровать platform, policy, допустимость scope, доступные права по фактической попытке и совместимость единиц. Разрешить только объявленные преобразования с допуском и сохранением оригинальных единиц.
3. Выбрать свежий usable результат. В пределах разрешённых candidates порядок: explicit preference, затем complete field, source priority, прежний provider для стабильности, ID. Если preferred частично заполнил поля, fallback дополняет только дырки. Если он не выбран и fallback запрещён, вернуть typed gap и альтернативы.
4. Хранить совместимые независимые результаты отдельно, вычислять conflict для frozen snapshot. Источник того же семейства может улучшить успешность чтения, но остаётся одним голосом.
5. Если поле осталось пустым, сохранить outcome всех предпринятых попыток и детерминированную основную причину. Последнее известное читается для UI как stale/context и не подменяет свежий ответ.

Реестр не должен находиться под блокировкой во время native call или публикации event progress. Поколение запроса идентифицирует попытку. При timeout/отмене данные публикуются до cutoff, а поздние batches не изменяют уже готовую историю. Для ресурсов между сканами shared cache отдаёт только immutable snapshots с проверкой возраста, epoch и scope. Worker освобождается фактическим выходом, а не завершением ожидания. Подробные очереди и порядок закрытия описаны в [09](09_PERFORMANCE_AND_RELIABILITY.md).

## Регрессионные проверки

Использовать `registry_test.go` с existing discovery, preference/fallback, partial, stale и timeout тестами. Добавить fixture смешанного набора двух GPU, две семьи на одном scope, wrapper-only, принудительный порядок предпочтений и fallback off. Отдельно проверить отмену одного наблюдателя и timeout при двух читателях, read consistency и race detector. Для Linux сравнить `go list`, набор команд, capability IDs и JSON с зафиксированной версией. [Validation](11_TESTING_AND_VALIDATION.md)
