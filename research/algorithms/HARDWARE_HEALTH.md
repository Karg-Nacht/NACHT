# Hardware Health Analysis

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-HARDWARE-HEALTH | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Hardware Health Analysis |

## Overview

Состояние измеримых компонентов и деградация по стабильному identity.

## Technical Details

Для monotone счётчиков Δ=latest−previous после проверки epoch. При согласованных time/device сопоставить флаги, устойчивый рост и независимое событие. P1 использовать documented flag раздельно, P2 тренды после калибровки.

**Выход.** Сырые readings, health symptoms, per-field coverage, trend и сбросы. Внешний прогноз срока службы отсутствует.

**Псевдокод.**

```text
for device in observed_devices:
    flags = decode_known_flags(valid_health_record(device))
    delta = compare_same_device_epoch(device.history)
    emit_symptoms_with_independent_events(flags, delta)
```

**Сложность и память.** O(n log n) при сортировке n событий, O(n + d) в памяти при bounded windows на d devices.

## Data Sources

NVMe flags, media errors, temperature, read counters, storage/WHEA events, topology; две сопоставимые точки для delta, одно валидное measurement для явного critical flag. [H16] [H25] [G04]

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

SMART lifetime cumulative значения, vendor percentages и burst temperatures требуют context. Данные storage alert относятся к объекту, который их отдал. [H16] [H17] [H25]

**Пропуски и противоречия.** При замене диска, thin pool или unsupported bridge классифицировать coverage. Противоречие между raw log и CIM хранить как scope/identity conflict до сверки.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

SMART lifetime cumulative значения, vendor percentages и burst temperatures требуют context. Данные storage alert относятся к объекту, который их отдал. [H16] [H17] [H25]

## NACHT Integration

`internal/telemetry`, `internal/app/scans_windows.go`, PnP и storage provider discovery. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Media errors 3→5 на том же device дают Δ2. Замена диска с 5→0 даёт reset/unknown. USB bridge не раскрывает SMART и остаётся unknown.

**Метрики и приёмка.** 0 неправильных device joins, проверка 128-bit parsing, false alerts на unplug/reset, coverage gain per field.

## Предлагаемые проверки

Состояние измеримых компонентов и деградация по стабильному identity.

## Предлагаемые алгоритмы

Для monotone счётчиков Δ=latest−previous после проверки epoch. При согласованных time/device сопоставить флаги, устойчивый рост и независимое событие. P1 использовать documented flag раздельно, P2 тренды после калибровки.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [G04] · Windows Hardware Error Architecture
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H25] · NVMe specifications

[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H25]: https://nvmexpress.org/specifications/
