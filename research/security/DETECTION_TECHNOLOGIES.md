# Технологии обнаружения и правила

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-DETECTION-TECHNOLOGIES | security | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Технологии обнаружения и правила |

## Overview

Разделены точное совпадение, признаки в файле, события и агрегаты во времени. Решения по набору источников принимаются для каждой проверки. [D01] [D17] [D19] [D20]

## Technical Details

| Подход | Вход и выход | Применение в NACHT |
|---|---|---|
| YARA | Ограниченный массив байтов и правило с условием. Совпадение диагностирует только условие правила. [D17] [D18] | P3 оценка диапазона форматов и платформ. Manual scope и версия правил. Отдельно оценить runtime, memory и licence. |
| Sigma | Обобщённое event rule с logsource/fields, отдельно спецификация correlation. [D19] [D20] [D21] | P3 испытать узкий типизированный import с documented field mapping и конформностью. |
| Sysmon | Журнал с process creation, network при включении, способами корреляции по ProcessGuid и конфигурацией. [D12] | Read-only reader уже существующего источника. Event IDs версионировать. |
| Defender | Состояние, детекции и события действий/настроек при наличии. [D13] [D26] | Показать AV coverage и observation с правильной attribution. |
| Authenticode | Действительность издателя, chain и trust policy. [S04] [S05] [S10] [S14] | Уточнить факт целостности и идентификации. |
| Hash/reputation | Точный локальный digest, сопоставленный с локальным версионированным набором. [S11] | Support unknown. Сетевой trigger изолирован от локальной диагностики. |
| Behavioral/temporal | Версионированное правило либо отклонение от baseline с достаточной историей. [D01] [G11] [G12] | Ограниченные окна и независимые evidence. |
| Artifact correlation | История событий, snapshot и artifacts с provenance и clock metadata. [D14] [D22] [D27] | Повышает объяснимость и может показать пробелы. |

## Data Sources

Файлы из явно выбранного scope, event records в существующих журналах, локальные trust/catalog stores, process/network snapshots и ограниченный baseline. [S04] [S05] [D12] [D14] [D19]

## APIs

WinVerifyTrust и Windows Event Log. YARA API и Sigma engines требуют отдельной оценки интерфейса и поддержки. Машиночитаемая схема правил NACHT самостоятельна. [S04] [W08] [D18] [D19]

## Permissions

Права чтения файла или канала. Не менять конфигурацию аудита или Sysmon из местного сканера. Правила из внешних источников импортируются только после review и проверки лицензии. [W21] [D12] [D18] [D21]

## Alternative Methods

Хэш exact match и структурированные правила на уже доступных полях работают без стороннего движка. Офлайн разбор ранее предоставленного EVTX сохраняет происхождение. [S11] [W08] [D14]

## Limitations

Поле может отсутствовать или быть редактировано. Sigma переносим только после проверки semantics logsource и backend. Сигнатуры деградируют для новых версий или вариантов. YARA scope, лимиты и тип результата должны быть явными. [D17] [D19] [D20]

## Reliability

Вывод. Правило привязывается к конкретной версии и проверяемым evidence predicates. Время недели, версия ОС, контекст обновления и покрытие хранятся отдельно от match.

## False Positives

Отрицательные тесты на общие строки в benign бинарях, легитимный планировщик, общие CDN и пустые/неизвестные поля Sigma.

## NACHT Integration

Для Windows 0.3.0 достаточно типизированных detector checks поверх Scan Engine и evidence. Если появятся внешние правила, допускать их через отдельно валидируемую версионированную схему, лимиты, локальный review и tests.

## Testing Strategy

Golden fixtures для exact match, sparse data, duplicate event, out-of-order windows, expired allow rule и несовпадающей версии schema. Проверять fail-closed для неподдерживаемых операторов.

## Предлагаемые проверки

Проверки Defender/AV и корреляции реализуемы на доступной системной телеметрии. Sysmon используется только при наблюдаемом доступе. [D12] [D13] [D26]

## Предлагаемые алгоритмы

Хранить `matched`, `evaluated_no_match`, `absent_input` и `unsupported_schema` как разные исходы.

## Связанные документы

[Защитная телеметрия](DEFENSIVE_SECURITY.md) · [Authenticode](../software/AUTHENTICODE_PE.md) · [Спецификация correlation](../algorithms/EVIDENCE_CORRELATION.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D14] · NIST SP 800-86 digital forensics guide
- [D17] · YARA writing rules
- [D18] · YARA source and BSD-3-Clause license
- [D19] · Sigma rule specification
- [D20] · Sigma correlation specification
- [D21] · SigmaHQ rules collection and license
- [D22] · Change journals
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D27] · NIST SP 800-92 log management
- [G11] · NIST Engineering Statistics Handbook EWMA
- [G12] · NIST Engineering Statistics Handbook measures of scale
- [S04] · WinVerifyTrust
- [S05] · CryptCATAdminCalcHashFromFileHandle2
- [S10] · CertGetCertificateChain
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [W08] · EvtQuery
- [W21] · Access control model

[D01]: https://attack.mitre.org/detectionstrategies/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D17]: https://yara.readthedocs.io/en/stable/writingrules.html
[D18]: https://github.com/VirusTotal/yara
[D19]: https://sigmahq.io/sigma-specification/specification/sigma-rules-specification.html
[D20]: https://sigmahq.io/sigma-specification/specification/sigma-correlation-rules-specification.html
[D21]: https://github.com/SigmaHQ/sigma
[D22]: https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[G11]: https://www.itl.nist.gov/div898/handbook/pmc/section3/pmc324.htm
[G12]: https://www.itl.nist.gov/div898/handbook/eda/section3/eda356.htm
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S05]: https://learn.microsoft.com/en-us/windows/win32/api/mscat/nf-mscat-cryptcatadmincalchashfromfilehandle2
[S10]: https://learn.microsoft.com/en-us/windows/win32/api/wincrypt/nf-wincrypt-certgetcertificatechain
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
