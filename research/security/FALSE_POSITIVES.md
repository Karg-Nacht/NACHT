# Ошибки интерпретации и ложные срабатывания

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-FALSE-POSITIVES | security | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Ошибки интерпретации и ложные срабатывания |

## Overview

Документирует отрицательный корпус для диагностики и защитных проверок. Высокая специфичность зависит от точной идентичности, согласованного времени и понимания scope. [D01] [D14]

## Technical Details

| Слабый сигнал | Штатное объяснение | Когда рассматривать finding |
|---|---|---|
| Unsigned или новый SHA-256 | Локальная сборка, релиз, portable tool | Нарушился доверенный baseline либо есть независимое подтверждение. [S04] [S11] |
| Неожиданная задача или служба | Плановый update, управляемый агент, manual trigger | Изменение подтверждено и связано с конкретным объектом и временем. [D03] [D04] [W06] |
| Сетевое отклонение | VPN, CDN churn, браузер, dual-stack | Стабильная идентичность процесса плюс устойчивое отклонение или независимое событие. [W22] [W23] [D12] |
| Рост частоты ошибок | Изменение retention, более подробный provider, единичный reboot | Сопоставимые окна и независимое совпадение с симптомом. [G05] [D27] |
| Security/Defender недоступен | У пользователя нет прав, сторонний AV, канал не виден | Доказано изменение политики или наблюдаемого состояния. [W31] [W33] [D13] |
| Высокая VRAM и медленный CPU | Budget процесса, DVFS, сон, shared memory | Подтверждена семантика метрики и длительность при сопоставимой нагрузке. [H04] [H08] [H28] |

## Data Sources

Контекст смены версии/окружения, разрешённые инвентари, application events, status checks и контролируемые benign fixtures. [D14] [D27] [S19]

## APIs

Применимы те же системные API и версии event schema, которые выбраны правилами. Сравнение должно читать нормализованные snapshots с provenance. [W08] [W09]

## Permissions

Access denied отдельный от false positive. Разметку корпуса выполнять без извлечения закрытых полей.

## Alternative Methods

Вместо definitive finding показывать наблюдение или объяснение недостаточного покрытия. Локальные исключения версионировать, с точным scope и сроком действия.

## Limitations

Один стенд и добровольный корпус дают смещённый результат. Не выводить false-positive rate по неподтверждённым меткам и incomplete окнам.

## Reliability

Считать precision = TP/(TP+FP) по размеченной выборке с интервалом, FP на host-day и recall на контролируемых сценариях. Маркировать пустой denominator. [G13]

## False Positives

Обязательный regressions corpus включает clean Windows, обновление, Dev tools, unsigned/internal, VPN, Defender passive, sleep/resume, USB bridge и unavailable sensors.

## NACHT Integration

Хранить версию rule, evidence IDs, coverage, reason и test case, воспроизводящий срабатывание. Отдельно показывать rejected hypotheses.

## Testing Strategy

Синтетический набор + независимый benign период. Разметка со случаями unknown. Гейт нарушения privacy, ноль атрибуций при PID reuse и full pass при критически отсутствующих входах.

## Предлагаемые проверки

Отслеживать повторяющиеся ложные срабатывания по rule и scope, случаи abstain и незавершённые проверки.

## Предлагаемые алгоритмы

Использовать quality metrics с доверительным интервалом и проверкой выборки. [G13]

## Связанные документы

[Спецификация Confidence](../algorithms/CONFIDENCE_ASSESSMENT.md) · [Защитные проверки](DEFENSIVE_SECURITY.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D03] · Scheduled Task
- [D04] · Windows Service
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D14] · NIST SP 800-86 digital forensics guide
- [D27] · NIST SP 800-92 log management
- [G05] · Advanced troubleshooting for Event ID 41
- [G13] · NIST Engineering Statistics Handbook proportions
- [H04] · PROCESSOR_POWER_INFORMATION
- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [H28] · GPUs in Task Manager
- [S04] · WinVerifyTrust
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S19] · MsiEnumProductsExW
- [W06] · Task Scheduler 2.0 interfaces
- [W08] · EvtQuery
- [W09] · EvtRender
- [W22] · GetProcessTimes
- [W23] · GetExtendedTcpTable
- [W31] · Event logging channel access
- [W33] · Security Center provider health

[D01]: https://attack.mitre.org/detectionstrategies/
[D03]: https://attack.mitre.org/techniques/T1053/005/
[D04]: https://attack.mitre.org/techniques/T1543/003/
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[D27]: https://csrc.nist.gov/pubs/sp/800/92/final
[G05]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
[G13]: https://www.itl.nist.gov/div898/handbook/prc/section2/prc241.htm
[H04]: https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str
[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S19]: https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msienumproductsexw
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W23]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
