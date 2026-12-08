# Evidence Correlation

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-EVIDENCE-CORRELATION | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Evidence Correlation |

## Overview

Связь событий, snapshots и артефактов в прозрачные эпизоды.

## Technical Details

Hash indexes для точных сущностей; temporal join двух отсортированных потоков допускается, если интервалы времени пересекаются после расширения на заявленную погрешность. Связь exact, possible или ambiguous. [W22] [D12] [D14]

**Выход.** Граф эпизодов с provenance, типом ребра и потерями покрытия. Повтор исполнения при том же PID образует новую сущность.

**Псевдокод.**

```text
dedup = index_by_origin_and_record_id(records)
for obs in bounded_event_order(dedup):
    expire_outside_rule_window(obs.time)
    attach_same_entity_or_report_ambiguity(obs)
```

**Сложность и память.** O(n log n + e) для сортировки и e сохранённых рёбер при keyed joins. Память O(B + e_window); лимиты на hot key и fan-out.

## Data Sources

Observation ID, entity key, source family, event/observation time, uncertainty and provenance. История ограничена B-событиями и горизонтом W правила.

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Два события в том же окне могут иметь общую причину или совпасть. Не делать joins только по имени файла/процесса и PID. [W22] [D14]

**Пропуски и противоречия.** При PID без creation time/ProcessGuid точную атрибуцию воздержать, при конфликте источников хранить оба candidate edges. Out-of-order буфер ограничен, более поздняя запись помечается.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Два события в том же окне могут иметь общую причину или совпасть. Не делать joins только по имени файла/процесса и PID. [W22] [D14]

## NACHT Integration

`internal/app/network_windows.go`, `internal/app/scans_windows.go`; данные к `scan.Result`, очистка перед `report.Store`. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** PID 300 в 11:00 и PID 300 в 11:05 с разными creation time не сливаются. При дублировании EVTX дважды один эпизод. Clock skew за W не связывает записи.

**Метрики и приёмка.** 0 ошибочных связываний при reuse, precision ребра на размеченных fixtures, bounded memory при превышении B.

## Предлагаемые проверки

Связь событий, snapshots и артефактов в прозрачные эпизоды.

## Предлагаемые алгоритмы

Hash indexes для точных сущностей; temporal join двух отсортированных потоков допускается, если интервалы времени пересекаются после расширения на заявленную погрешность. Связь exact, possible или ambiguous. [W22] [D12] [D14]

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [D12] · Sysinternals Sysmon
- [D14] · NIST SP 800-86 digital forensics guide
- [W22] · GetProcessTimes

[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D14]: https://csrc.nist.gov/pubs/sp/800/86/final
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
