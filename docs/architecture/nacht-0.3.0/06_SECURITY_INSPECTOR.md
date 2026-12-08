# 06 · Security Inspector

Цель — объяснимая локальная оценка защитной конфигурации и наблюдаемых объектов. Существующие `scanSecurityProcesses`, `securityInventory`, `scanSecurityPolicy`, `scanStartupEntries`, `scanServices`, `scanTasks` и `security.Evaluate` остаются входами. Проекция `scan.Finding` сохраняет legacy IDs, fingerprints и review. Windows control policy сохраняет блокировку управляющих операций. [Текущие rules](../../../internal/security/rules.go) · [Security sources](../../../research/security/DEFENSIVE_SECURITY.md)

## Уровни оценки

| Уровень | Вход, выход и границы |
|---|---|
| Posture | Текущий токен читает WSC, Defender state, firewall profiles, а в R018 firmware, TPM и BitLocker. Выход — configuration status и отдельные признаки: installed, available, registered, currently active, enabled in policy, management mode. Registry не свидетельствует о runtime status. |
| File trust | Handle-bound observations: embedded/catalog, signature verification policy, native verdict, publisher, timestamp и revocation availability. Подпись характеризует цепочку и подлинность в данной политике. Unsigned, unknown, digest mismatch, denied и file changed различаются. |
| Software identity | Локальный file reference, package context и digest. Привязка package/installer отдельно от vendor name. В R022 local catalog пригоден лишь при известном provenance и exact digest match. |
| Behaviour observation | Временные эпизоды на фактически собранных startup/task/service/process/network/event scopes. Сопоставление требует case-specific identity и явной границы окна. |
| Rules | В 0.3.0 встроенные типизированные predicates. У правила есть ID, версия, allowed scope, prerequisites, required/supporting/contradicting evidence, severity, confidence gate и внутреннее действие «объяснить или воздержаться». |
| Correlated findings | R020 поднимает уже подтверждённые facts и даёт объяснение. R024 — следующий этап с ограниченными защитными эпизодами, synthetic fixtures и false-positive gate. MITRE ATT&CK применяется как optional annotation техники наблюдения. |

## Правила вывода

- Показать отдельное observation по unsigned executable, нетипичному service name или расположению. Для серьёзного finding требуется заданный набор свежих условий и ясное объяснение последствий. Отсутствующий mandatory Security event даёт `abstain`, отображается в coverage.
- Firewall profiles относятся к представленному active profile set, отдельная policy сообщает setting per profile. Невозможность доступа к Defender query даёт restricted/unknown. Passive Defender при работающем другом AV — отдельный контекст.
- Secure Boot state различает unsupported legacy firmware, UEFI off, UEFI on, denied. TPM presence, version и readiness независимы. BitLocker encryption state, protection и conversion процентов связываются с VolumeRef. Не запрашивать recovery material.
- SC Manager config и task action дают объект конфигурации. Факт запуска требует корректного event family и temporal scope. DNS, socket endpoint и TCP ownership берутся только локально. Не разрешать адреса, не опрашивать удалённый сервис.
- Хранить reason IDs и evidence references в scope. Противоречащие чёткие источники переводят вывод в конфликт или воздержание. Представлять confidence отдельно от severity. Недостаточное покрытие оставляет возможность показать валидный scoped факт.
- Рекомендация содержит безопасный read-only следующий шаг, например открыть диагностические свойства активного firewall profile. Capability для изменения ОС не регистрируется.

## Offline trust

`InspectFile` уже использует `WTD_CACHE_ONLY_URL_RETRIEVAL` и режим без проверки отзыва. В v1 обозначить эту политику как `offline-no-revocation/v1`. Revocation freshness остаётся unknown. Проверять embedded/cat ветки и освобождение state через `WTD_STATEACTION_CLOSE` на всех terminal paths. Если продукт позже принимает иной offline mode, потребуется отдельный policy ID, no-egress trace и matrix. Digest несовместимого или заменённого файла не участвует в атрибуции. [Microsoft WINTRUST_DATA](https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data)

## Контроль точности

Сохранить fixtures существующих правил. Отдельный benign корпус содержит unsigned internal tools, OEM services, задачи обновлений, signed catalog drivers, Defender passive, неполный ACL, длинные пользовательские пути, PPL и замены файла. В labeled synthetic positives покрывать presence, conflict, loss и temporal ambiguity. Оценивать per rule/version precision, false positives на host-day, долю `abstain`, recall только на adequately covered сценариях. Приёмочный confidence interval Wilson, size и пороги согласовать до holdout. Для R020 жёсткие инварианты: 0 upgrades из одного слабого признака, 0 exact joins при identity mismatch, 0 clean claims при недоступном required fact. Правила с недостаточным holdout остаются наблюдениями. `review` сохраняет локальную отметку на прежний finding ID. Сами интервалы и FP сейчас UNVERIFIED. [Анализ FP](../../../research/security/FALSE_POSITIVES.md) · [Алгоритмы](07_INTELLIGENCE_ALGORITHMS.md) · [Валидация](11_TESTING_AND_VALIDATION.md)
