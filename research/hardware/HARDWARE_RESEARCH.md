# Аппаратная диагностика

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-HARDWARE-RESEARCH | hardware | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Аппаратная диагностика |

## Overview

Факт. Windows предоставляет инвентарь CPU, устройств, прошивки, памяти и накопителей. Измерения зависят от того, какие значения аппаратная платформа, драйвер и провайдер раскрывают. Базовые проверки используют системные источники. [H01] [H05] [H16] [H23] [W15]

## Technical Details

| Слой | Измерения и семантика | Первичный контракт |
|---|---|---|
| CPU AMD, Intel, Arm | Сокеты, ядра, логические CPU, группы, кэш. Семантика topology разделена от WMI Model/Manufacturer. На гибридных CPU хранить классы эффективности и coverage affinity. Windows Arm64 — отдельная исследовательская цель. | `GetLogicalProcessorInformationEx`, `Win32_Processor`. [H01] [H02] |
| CPU нагрузка и частота | CPU busy из двух агрегатных выборок. Current/Max MHz и лимит из PowerInfo — доступные значения API. Effective clock и падение частоты под нагрузкой требуют отдельного подтверждения. | `GetSystemTimes`, PDH, `CallNtPowerInformation` с `ProcessorInformation`. [H03] [H04] [W11] [W26] |
| CPU температура, power, throttling | Только явно атрибутированный датчик, измеряемый домен и единицы. Время работы под лимитом интерпретировать с политикой питания и температурой. | ACPI thermal zones для зон, Intel PCM, AMD uProf, поддерживаемая PMU Arm или OEM для отдельного эксперимента. [H13] [H14] [H15] [H21] [H26] |
| GPU NVIDIA, AMD, Intel | Adapter LUID, PCI vendor/device, dedicated/shared memory. WDDM counters дают engine и memory usage там, где доступны. DXGI budget относится к процессу-вызвавшему. | DXGI и PDH; NVML, ADLX, IGCL для метрик устройства на поддерживаемом железе. [H08] [H09] [H10] [H11] [H12] [H28] |
| GPU VRAM, clock, fan и power | Различать dedicated bytes, shared memory, budget, usage устройства и процесса. Сохранять core/memory clocks, edge/hotspot при явной маркировке, board/chip watts и RPM/проценты. | Vendor read-only возможности на модель и драйвер. [H08] [H10] [H11] [H12] |
| RAM и платы | Физический агрегат и commit отдельно от сведений о DIMM, базе/версии BIOS и плате. В отчётах скрывать serial и asset tag по умолчанию. | `GetPerformanceInfo`, `GetSystemFirmwareTable(RSMB)`, SMBIOS Types 0/2/16/17, `Win32_PhysicalMemory` и `Win32_BIOS`. [W14] [H05] [H06] [H23] [H27] |
| Диск, NVMe, SATA и USB | Устройство, bus type, extents, состояние счётчиков, SMART и температура при поддержке. Мост USB, RAID и виртуальный диск могут скрывать физический носитель. | Storage properties, NVMe SMART/Health, Storage CIM, ATA read-only в отдельной лабораторной оценке. [H16] [H17] [H18] [H19] [H22] [H25] |
| PCIe, USB и драйверы | Перечисление PnP и свойства интерфейсов. Negotiated link speed и width с указанием конкретного источника и устройства, где раскрыты. | SetupAPI/CM + vendor descriptors; имя устройства подходит для отображения. [W15] [S08] [H10] |
| Сетевые адаптеры | LUID, адреса, link state, счётчики, проверка reset перед вычислением скорости. | IP Helper `GetIfTable2`, `GetAdaptersAddresses`. [W24] [W25] |
| Батарея, питание, OEM sensors | AC/battery status, remaining percentage и lifetime, если известны. Отдельно design/full-charge capacity при наличии, модель батареи и состояние зарядки. | System power API, ACPI и OEM-провайдеры. [H21] [H24] [H26] |

## Data Sources

Первичные слои — SMBIOS, Windows PnP/DXGI/Power/Storage, PDH, интерфейсы драйверов поставщиков. Метрики сенсора именовать по физическому домену. Для SMART хранить исходное значение, единицы, модель, прошивку и привязку к контроллеру. [H05] [H06] [H09] [H16] [H25]

## APIs

`RelationAll` требует переменного буфера, проверки длины каждой topology записи и повторного чтения при изменении требуемого размера. Для DXGI хранить LUID и raw flags. `IOCTL_STORAGE_QUERY_PROPERTY` требует правильного property ID и проверки offset/length результата. [H01] [H09] [H16] [H18]

## Permissions

CIM и системные API пробуются с текущим токеном. Доступ к device handle, vendor library и counters проверяется отдельно. Учет привилегий для аппаратных провайдеров включает зависимый драйвер и возможность чтения конкретного поля. [W07] [W15] [H17] [H19]

## Alternative Methods

Для inventory использовать WMI/SMBIOS как альтернативу native. Для NVMe health использовать Storage CIM, если поле и объект сопоставимы. Уже существующий NVIDIA adapter NACHT сохранить. ADLX и IGCL оценить в лаборатории как необязательные возможности. [H05] [H10] [H11] [H12] [H17]

## Limitations

Факт. `GetSystemTimes` включает idle в kernel time и на системах с более чем 64 логическими процессорами ограничивается первичной группой вызвавшего потока. Нельзя обобщать измеренную группу на весь хост. [H03]

Вывод. Документированные общесистемные интерфейсы в рамках аудита не дают единой подтверждённой семантики package temperature, package watts, режима вентиляторов и hardware throttle для всех AMD, Intel и Arm. Это отдельные пробелы измеримости.

## Reliability

Вывод. Для alarm нужны время и покрытие. Нулевой RPM может быть валиден, пустое поле — пропуск. Для GPU memory, CPU frequency и power сначала сверять домен и единицы. Кэшировать identity отдельно от быстро меняющихся показателей.

## False Positives

Fan stop в idle, DVFS, гибридные ядра, iGPU shared memory, USB bridge и синтетический SMBIOS VM входят в отрицательные fixtures. Oversubscription, idle, пауза после sleep и смешанные engine samples проверяются отдельно.

## NACHT Integration

P1 — CPU topology, commit/cache, DXGI inventory, storage identity и профиль батареи. P2 — vendor sensors и дополнительные метрики на конфигурациях с измеренным покрытием. Температуру и ваттность не синтезировать из загрузки.

## Testing Strategy

Матрица AMD/Intel Windows x64, гибридная графика, целевые NVIDIA/AMD/Intel, NVMe и SATA напрямую и через USB, Storage Spaces/RAID и VM. Для Arm64 отдельный стенд. Стандартный токен и elevated в VM, холодный старт, resume, многопроцессорные группы, unplug и нулевые значения.

## Предлагаемые проверки

Commit/headroom, topology groups/cache, GPU memory scope, storage health по владельцу, профиль батареи, ошибки WHEA в связанном окне. [W30] [H01] [H08] [H16] [H24] [G04]

## Предлагаемые алгоритмы

Использовать [анализ состояния оборудования](../algorithms/HARDWARE_HEALTH.md) с отдельными счётчиками здоровья на физический носитель.

## Связанные документы

[CPU, GPU и сенсоры](CPU_GPU_SENSORS.md) · [Storage и NVMe](STORAGE_NVME.md)

## References

- [G04] · Windows Hardware Error Architecture
- [H01] · GetLogicalProcessorInformationEx
- [H02] · Win32_Processor
- [H03] · GetSystemTimes
- [H04] · PROCESSOR_POWER_INFORMATION
- [H05] · GetSystemFirmwareTable
- [H06] · SMBIOS standards
- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [H09] · DXGI_ADAPTER_DESC3
- [H10] · NVML Device Queries
- [H11] · AMD ADLX performance monitoring
- [H12] · Intel Graphics Control Library
- [H13] · AMD uProf
- [H14] · Intel Performance Counter Monitor
- [H15] · Arm WindowsPerf documentation
- [H16] · Windows NVMe devices
- [H17] · Get-StorageReliabilityCounter
- [H18] · IOCTL_STORAGE_QUERY_PROPERTY
- [H19] · IOCTL_ATA_PASS_THROUGH
- [H21] · ACPI specification
- [H22] · Disk extents IOCTL
- [H23] · Win32_PhysicalMemory
- [H24] · System power status
- [H25] · NVMe specifications
- [H26] · Thermal Management Implementation
- [H27] · Win32_BIOS
- [H28] · GPUs in Task Manager
- [S08] · Components of a driver package
- [W07] · Access to WMI namespaces
- [W11] · PdhAddEnglishCounterW
- [W14] · GetPerformanceInfo
- [W15] · Device interface enumeration
- [W24] · GetAdaptersAddresses
- [W25] · GetIfTable2
- [W26] · Windows per-counter data collection
- [W30] · PERFORMANCE_INFORMATION

[G04]: https://learn.microsoft.com/en-us/windows-hardware/drivers/whea/
[H01]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
[H02]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-processor
[H03]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getsystemtimes
[H04]: https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str
[H05]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemfirmwaretable
[H06]: https://www.dmtf.org/standards/smbios
[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[H09]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_6/ns-dxgi1_6-dxgi_adapter_desc3
[H10]: https://docs.nvidia.com/deploy/nvml-api/latest/api/group__nvmlDeviceQueries.html
[H11]: https://gpuopen.com/manuals/adlx/adlx-sdk-references/adlx-interfaces/performance-monitoring/iadlxperformancemonitoringservices/
[H12]: https://github.com/intel/drivers.gpu.control-library
[H13]: https://www.amd.com/en/developer/uprof.html
[H14]: https://github.com/intel/pcm
[H15]: https://learn.arm.com/install-guides/wperf/
[H16]: https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices
[H17]: https://learn.microsoft.com/en-us/powershell/module/storage/get-storagereliabilitycounter
[H18]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_storage_query_property
[H19]: https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddscsi/ni-ntddscsi-ioctl_ata_pass_through
[H21]: https://uefi.org/specifications
[H22]: https://learn.microsoft.com/en-us/windows/win32/api/winioctl/ni-winioctl-ioctl_volume_get_volume_disk_extents
[H23]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
[H24]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getsystempowerstatus
[H25]: https://nvmexpress.org/specifications/
[H26]: https://learn.microsoft.com/en-us/windows-hardware/drivers/kernel/thermal-management-implementation
[H27]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-bios
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[W07]: https://learn.microsoft.com/en-us/windows/win32/wmisdk/access-to-wmi-namespaces
[W11]: https://learn.microsoft.com/en-us/windows/win32/api/pdh/nf-pdh-pdhaddenglishcounterw
[W14]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-getperformanceinfo
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
[W24]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getadaptersaddresses
[W25]: https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-getiftable2
[W26]: https://learn.microsoft.com/en-us/windows/win32/perfctrs/collecting-performance-data
[W30]: https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-performance_information
