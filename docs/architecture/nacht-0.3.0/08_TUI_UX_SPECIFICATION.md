# 08 · TUI и пользовательские сценарии

Сохраняются Bubble Tea, `moduleOrder`, стили Lip Gloss и квадратный график Dashboard. Текущие зелёные акценты обозначают фокус/выбранное, amber — требующее внимания, red — ошибку или серьёзный вывод. Состояние также имеет текстовый label. В проекте добавляются уровни раскрытия на существующих рабочих экранах, с теми же клавишами. [Model](../../../internal/tui/model.go) · [Intelligence](../../../internal/tui/intelligence.go) · [Layout](../../../internal/tui/layout.go) · [Theme](../../../internal/tui/theme.go) · [Graph](../../../internal/tui/graph.go)

| Текущий экран | Содержание 0.3.0 |
|---|---|
| System | Live summary, квадратный CPU/RAM graph, последнее завершённое наблюдение по профилю, время и видимый scope. По действующим F5/F6 старт Quick/Full. |
| Diagnostics | Список семи профилей → scan progress → summary/check list. Coverage и findings через Enter по строке, причины и попытки по раскрытию. Legacy checks/capability переключатели сохраняются. |
| Security | Обзор posture, findings с фильтрами, scoped data gaps, technical evidence. Review отмечает изучение в локальном срезе. |
| Processes / Storage / Network | Существующие таблицы, при Enter details с identity, timestamp, stability, поля/провайдеры. UDP показывает local bind и владельца, если разрешён join. |
| Startup / Services | Существующие представления объектов и конфигурации, связи с задачами и coverage folder через detail. |
| Hardware | Дерево сущностей через выбранную строку, значения по полям и объяснение missing. Температура, использование и budget имеют собственные единицы. |
| Providers | `Capabilities/Providers` и contextual coverage по фазе и области. Выбранный route, fallback reason, last success, attempt age и native code. |
| Reports | Список Scan History, сравнение, export. Evidence доступен из check/finding в открытом отчёте. Legacy history сообщает, что типизированные сведения недоступны. |
| Settings | Текущие preferences и display configuration, видимость optional providers и семантики policy. Существующий flow записи сохраняется. |

## План, выполнение и отмена

- General navigation — ←/→, Tab/Shift+Tab, ↑/↓, PgUp/PgDn, Home/End. Enter открывает детали или действие по текущему контексту, Esc возвращает предыдущий экран/фокус. «?» показывает активные shortcuts. Существующие F5…F8, Diagnostics c/d/r и duration +/−, Security filters s/c/g и поиск /, Reports compare/export сохраняются согласно `intelligenceKey`. Перенос фокуса не запускает scan.
- Custom: сегодня Enter отмечает ID, r открывает scope, Enter подтверждает запуск. В проекте scope preview включает coverage estimate only from plan (перечень обязательных checks, без faux percentages). Другие профили запускаются по текущим shortcuts и Enter.
- Фазы QUEUED → INITIALIZING → RUNNING → AGGREGATING → REPORTING → summary. Progress со счётчиками completed/total и активными checks использует coalesced updates. Отдельная terminal event доходит один раз, buffered scan progress не задерживает renderer. В сборе во время смены вкладки статус остаётся доступен, second scan возвращает in-progress.
- Действующие Ctrl+C/q в контексте открытого scan инициируют отмену. В состоянии Cancelling показать уже принятый прогресс и затем Partial. На незавершённых строках виден reason, завершившиеся checks остаются доступны. Ctrl+C desktop lifecycle после окончания сохраняет существующее поведение.
- Details сохраняют scan ID, selected check/finding ID и scroll anchor. Переход к evidence — Enter на ref. Esc возвращает на строку. Async messages несут generation и target ID, смена selection/resize не подставляет чужой результат. Ошибка history/export видна в status, повтор следует текущему r.

## Терминальные раскладки

Широкий workspace использует существующие thresholds `layout.go`. При ≥104 columns и достаточной высоте — результат и краткая панель. При ≥160 — можно вывести expanded detail рядом. При малой высоте/ширине — один viewport с одной активной областью, скрытые столбцы доступны по Enter. Это схема размещения, палитра и CLI locale берутся из проекта.

```text
NACHT     System  Diagnostics  Security  …    Full  18/18  PARTIAL
Diagnostics / Full System Audit                 14:32 · current token
CHECK                            OUTCOME      SUMMARY
> Windows event errors            PARTIAL      2 channels observed
  Services and drivers            AVAILABLE    134 visible services
  Local security policy           LIMITED      Defender state restricted
  Component store                 —            Outside profile

Security channel                               SELECTED
  Access restricted for this token.             Event source: Windows Event Log
  System/Application: 7 days, latest 30 each.  Observed at: 14:32:18
Enter details   ↑↓ select   r repeat   Esc profiles   ? help
```

```text
NACHT · Security / Finding
Firewall active profile
Medium impact · Supported
Observed: public profile disabled
Source: Windows Firewall policy
Scope: public profile · 14:32
Evidence [2]    Limits [1]
> Observe selected profiles
  Check profile state manually
Enter open   Esc back   ? help
```

```text
NACHT · Diagnostics
Security Review    5/8
[#####---]  Cancelling
Last: Checking scheduled tasks
Completed results will be saved
Esc back after completion
```

## Текстовая и техническая детализация

В finding detail порядок фиксирован: что наблюдалось → значение → сущности/время → confidence и scope → поддержка и противоречия → неизвестное → следующий read-only шаг. Evidence detail отображает provider/version/family, свежесть, окно и data-quality/native code. Покрытие показывает опрошенные и ожидаемые facts, причины и open scope. Для empty results показать, было ли завершено чтение. В истории сравнение недоступного и доступного scope получает «изменилось покрытие» рядом с legacy comparison.

Использовать display-cells `ansi.StringWidth`, grapheme-aware truncate и escaped control characters, без ANSI injection. Базовые статусы текстом при ANSI16/no color. Рендер square graph использует существующий `unicodeGraphs`/ASCII fallback. Gap виден как пропуск, шкала и единица рядом. Long paths имеют suffix-safe elision и полный очищенный текст в details с переносами. На 40×12 нужен navigation/cancel и scroll, на 80×24 таблица и детали, 104×34 split, 160×44 expanded. Проверить resize, emoji/CJK/surrogates в пути, mono palette, Windows Terminal/ConPTY, portable non-TTY и существующий alternate screen. [Валидация](11_TESTING_AND_VALIDATION.md)
