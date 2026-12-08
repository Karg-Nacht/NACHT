# Идентичность накопителя и NVMe Health

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-STORAGE-NVME | hardware | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Идентичность накопителя и NVMe Health |

## Overview

Устройство, диск/LUN, виртуальный диск, раздел, volume GUID и mount path — разные сущности. Storage Spaces и virtual disks требуют отдельной топологии. [W20] [H22] [H25]

## Technical Details

1. Перечислить disk interfaces и видимые volumes. Связать volume-диск через extents, сохранить связи многие-ко-многим. [W15] [H22]
2. Прочитать bounded descriptor и bus/driver scope. При изменении размера повторить запрос один раз в пределах бюджета. [H16] [H18]
3. Для поддерживаемого Windows NVMe transport прочитать только documented SMART/Health log. Проверить тип протокола, version/length и служебные offsets до декодирования. Хранить температуру в исходном формате и нормализованную, 128-bit значения без silent overflow, critical flags и значение percentage used. [H16] [H25]
4. При недоступности сравнить Storage reliability по идентичному объекту. Для SATA отдельно учесть vendor semantics и доступность, ATA pass-through остаётся исследовательским вариантом с минимальным scope. [H17] [H19]

## Data Sources

SetupAPI, disk extents, Storage properties, NVMe SMART/Health, Storage provider и события. [W15] [H16] [H17] [H18] [H22]

## APIs

`IOCTL_VOLUME_GET_VOLUME_DISK_EXTENTS`, `IOCTL_STORAGE_QUERY_PROPERTY` с protocol-specific property, NVMe SMART/Health по спецификации, `Get-StorageReliabilityCounter` для сравнения. Политики и права device handle подтверждать отдельно. [H16] [H17] [H18] [H22] [H25]

## Permissions

Device ACL и требования конкретного IOCTL зависят от stack. Для ATA контракт драйвера проверяет права handle. Не открывать каналы записи для расширения coverage базового скана. [H18] [H19] [W21]

## Alternative Methods

Storage CIM, vendor export с тем же hardware identity или исторические WHEA/storage events с разными semantics. Поддержку health pass-through через USB подтвердить на конкретном bridge. [H17] [H19] [G04]

## Limitations

Мосты USB, RAID, Spaces и VM могут закрывать метрики носителя. Unsupported attribute и zero counter различаются. Сопоставимость температур требует совпадения sensor scope. [W20] [H16] [H17] [H25]

## Reliability

Подтверждать critical status и временной тренд установленных счётчиков. Переподключение, replacement или reset отменяют сравнение предыдущего эпизода.

## False Positives

Заполненный диск, краткий температурный пик, новый контроллер, небольшой Media Errors lifetime total без контекста и ошибка bridge. Отдельно media counter и события I/O.

## NACHT Integration

Сначала общая device/volume identity и per-device coverage, затем health collectors. Привязать к существующей storage telemetry и scan checks.

## Testing Strategy

Fixtures NVMe valid/truncated/overflow, duplicate disks, multi-extent, mount-only, hot unplug, access denied, VM, Storage Spaces и USB/SATA. На стандартных токенах сравнить реальные поля native/CIM.

## Предлагаемые проверки

I/O topology, media errors deltas, thermal flags, storage sensor scope и доступность с полем причины.

## Предлагаемые алгоритмы

Тренд счётчиков только для той же пары device identity/boot-or-counter epoch.

## Связанные документы

[Аппаратная диагностика](HARDWARE_RESEARCH.md) · [Диагностика здоровья](../diagnostics/SYSTEM_HEALTH.md)

## References

- [G04] · Windows Hardware Error Architecture
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H18] · IOCTL_STORAGE_QUERY_PROPERTY
- [H19] · IOCTL_ATA_PASS_THROUGH
- [H22] · Disk extents IOCTL
- [H25] · NVMe specifications
- [W15] · Device interface enumeration
- [W20] · Storage Spaces overview
- [W21] · Access control model

[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H18]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_storage_query_property
[H19]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddscsi/ni-ntddscsi-ioctl_ata_pass_through
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H25]: https://nvmexpress.org/specifications/
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W20]: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
