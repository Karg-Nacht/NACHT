# Форензика и сохранение происхождения

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-DIGITAL-FORENSICS | forensics | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Форензика и сохранение происхождения |

## Overview

Факты. NIST описывает сбор, исследование, анализ и отчётность с сохранением целостности. Windows Events и USN описывают разные типы записи и охвата. [D14] [D15] [D22] [D27]

## Technical Details

Выбранный EVTX — отдельная сущность с SHA-256, временем, источником, границами доступного окна и временем копирования. Запись USN связывать с томом, journal epoch и file reference. Registry/SCM/task inventory — point-in-time. Boot и WER события — временные ориентиры и свидетельства. [W08] [D14] [D22] [D23] [S11] [G07]

Предложение. Для timeline сохранять event-time и observation-time, UTC и raw offset при необходимости, версию схемы, timezone confidence, coverage и ошибки. Исходные артефакты удерживать отдельно с явным согласием.

## Data Sources

Windows Event Log и выбранные EVTX, доступная USN timeline, WER, Setup/Update события, безопасные текущие снимки, подписи и хэши. [W08] [D14] [D22] [D23] [G07] [G18]

## APIs

EvtQuery, EvtNext/EvtRender, EvtExportLog только при разрешённом экспорте, documented change journal APIs после проверки модели доступа и версий записей. [W08] [W09] [D22] [D23]

## Permissions

Журналы подчиняются ACL канала, файловые артефакты — ACL и форме доступа к тому. Получение памяти, raw disks и загрузка чужих профилей за пределами данной базы. [W21] [W31] [D14] [D22]

## Alternative Methods

Ручной локальный экспорт с time range и provenance, parse-in-place по разрешению. Если истории нет, указать только время и состояние проверенного snapshot.

## Limitations

События теряются при ротации или смене конфигурации. Часы могут расходиться, USN может сбрасываться. Осмотр живого изменяющегося объекта не заменяет доказательство сохранённой копии. [D14] [D22] [D27]

## Reliability

Неизменяемые raw observations отделить от обогащения. Хэш вычисляется для конкретного экспорта, а нормализованный отчёт включает источник и параметры отбора. [D14] [S11]

## False Positives

Установка ПО и индексирование вызывают потоки файловых изменений. Путь может смениться из-за нормального rename. Разные времена системных и приложенческих записей могут быть штатны.

## NACHT Integration

В security и full scans хранить provenance и небольшие нормализованные поля. Исключить автоматический экспорт полного журнала и сохранять метаданные профиля redaction.

## Testing Strategy

Синтетические duplicate RecordID с разными каналами, reset journal, пропущенная зона времени, поврежденный экспорт, политически ограниченный scope. Сверить хэши fixture и результаты повторной нормализации.

## Предлагаемые проверки

Проверять достаточность окна retention, источник и семантику временных меток. [W31] [D14] [D27]

## Предлагаемые алгоритмы

Строить timeline с интервалами неопределённости времени и версионированным evidence provenance.

## Связанные документы

[Windows Event Log](../windows/EVENT_LOG_ETW_PDH.md) · [Корреляция](../algorithms/EVIDENCE_CORRELATION.md)

## References

- [D14] · NIST SP 800-86 digital forensics guide
- [D15] · NIST SP 800-61 Rev. 3 incident response
- [D22] · Change journals
- [D23] · EvtExportLog
- [D27] · NIST SP 800-92 log management
- [G07] · Windows Error Reporting
- [G18] · Windows Update log files
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [W08] · EvtQuery
- [W09] · EvtRender
- [W21] · Access control model
- [W31] · Event logging channel access

[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D15]: https://csrc.nist.gov/pubs/sp/800/61/r3/final
[D22]: https://learn.microsoft.com/en-us/windows/win32/fileio/change-journals
[D23]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtexportlog
[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[G07]: https://learn.microsoft.com/en-us/windows/win32/wer/windows-error-reporting
[G18]: https://learn.microsoft.com/en-us/windows/deployment/update/windows-update-logs
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
