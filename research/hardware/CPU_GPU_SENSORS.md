# Семантика CPU, GPU и сенсоров

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-CPU-GPU-SENSORS | hardware | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Семантика CPU, GPU и сенсоров |

## Overview

Показатели группируются по графу аппаратных объектов. Топология, utilisation, policy clock, measured clock и термическая зона обозначают разные сущности. [H01] [H03] [H04] [H21] [H26]

## Technical Details

Для `GetSystemTimes` CPU busy = 1 − Δidle/(Δkernel + Δuser), так как idle включён в kernel. При denominator <= 0, reset или неизвестном scope вернуть отсутствие sample. Для многогрупповой системы использовать group-aware источник либо пометить scope. [H03]

WDDM Task Manager объясняет занятость движков и dedicated/shared memory. В проекте NACHT представлять per-engine utilization и окно. Если нужен summary, документировать правило агрегации и сохранение identity. DXGI budget относится к caller. [H08] [H09] [H28]

Vendor сенсоры сохраняют domain. NVIDIA NVML даёт отдельные read queries для температуры, clocks и других величин при поддержке. ADLX и IGCL требуют preflight на конкретной версии, устройстве и адаптере. AMD uProf, Intel PCM и Arm WindowsPerf изучаются в отдельном эксперименте на драйвере/PMU. [H10] [H11] [H12] [H13] [H14] [H15] [H30]

## Data Sources

Win32 CPU topology/PowerInfo, DXGI, PDH, vendor API, ACPI zones, firmware inventory для reference. Battery lifetime/capacity state фиксируется отдельно. [H01] [H04] [H05] [H08] [H21] [H24] [W11]

## APIs

`GetLogicalProcessorInformationEx`, `GetSystemTimes`, `CallNtPowerInformation`, DXGI factory/adapter interfaces, Windows PDH. Для CPU policy frequency и неопределённости — отдельные labels. [H01] [H03] [H04] [H08] [H09] [W11]

## Permissions

Начинать с доступного Windows user-mode. Vendor runtime видимость и необходимые права измерять по поставщику и категории API. Отрицательный probe не означает отсутствие устройства. [H10] [H11] [H12] [H13] [H14] [H15]

## Alternative Methods

Inventory через SetupAPI/Win32_Processor, прежний NVIDIA CSV как vendor alternative, optional explicit sensor export для уже установленных источников. [W15] [H02] [H10]

## Limitations

DVFS, hybrid cores, WDDM version, virtualization и remote session меняют применимость. ACPI zone не является универсальной CPU package temperature. [H03] [H08] [H21] [H26] [H28]

## Reliability

Температура обязательно содержит место измерения, мощность — домен, RPM и проценты разделены. Если утилита сообщила N/A, сохранить поле как unknown с причиной.

## False Positives

iGPU shared memory, boost clock выше номинальной, zero fan idle, сенсор с задержкой и transient busy. Проверить режим питания и полноту телеметрии.

## NACHT Integration

CPU/RAM topology и DXGI identity использовать в P1. Стабильное сопоставление LUID/vendor UUID проверить на гибридных конфигурациях перед привязкой sensor metrics.

## Testing Strategy

Пассивные измерения idle и контролируемая нагрузка на стендах AMD/Intel/NVIDIA и ARM64 в отдельной ветке тестирования; проверить duration, 64+ logical CPUs, remove/resume и unsupported API.

## Предлагаемые проверки

Различать core/cache topology, clock scope, per-engine GPU utilization и battery state.

## Предлагаемые алгоритмы

Хранить метрики на той сущности, которую возвращает первичный источник.

## Связанные документы

[Аппаратная диагностика](HARDWARE_RESEARCH.md) · [Анализ оборудования](../algorithms/HARDWARE_HEALTH.md)

## References

- [H01] · GetLogicalProcessorInformationEx
- [H02] · Win32_Processor
- [H03] · GetSystemTimes
- [H04] · PROCESSOR_POWER_INFORMATION
- [H05] · GetSystemFirmwareTable
- [H08] · IDXGIAdapter3 QueryVideoMemoryInfo
- [H09] · DXGI_ADAPTER_DESC3
- [H10] · NVML Device Queries
- [H11] · AMD ADLX performance monitoring
- [H12] · Intel Graphics Control Library
- [H13] · AMD uProf
- [H14] · Intel Performance Counter Monitor
- [H15] · Arm WindowsPerf documentation
- [H21] · ACPI specification
- [H24] · System power status
- [H26] · Thermal Management Implementation
- [H28] · GPUs in Task Manager
- [H30] · Develop for Windows on Arm
- [W11] · PdhAddEnglishCounterW
- [W15] · Device interface enumeration

[H01]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
[H02]: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-processor
[H03]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getsystemtimes
[H04]: https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str
[H05]: https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemfirmwaretable
[H08]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_4/nf-dxgi1_4-idxgiadapter3-queryvideomemoryinfo
[H09]: https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_6/ns-dxgi1_6-dxgi_adapter_desc3
[H10]: https://docs.nvidia.com/deploy/nvml-api/latest/api/group__nvmlDeviceQueries.html
[H11]: https://gpuopen.com/manuals/adlx/adlx-sdk-references/adlx-interfaces/performance-monitoring/iadlxperformancemonitoringservices/
[H12]: https://github.com/intel/drivers.gpu.control-library
[H13]: https://www.amd.com/en/developer/uprof.html
[H14]: https://github.com/intel/pcm
[H15]: https://learn.arm.com/install-guides/wperf/
[H21]: https://uefi.org/specifications
[H24]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getsystempowerstatus
[H26]: https://learn.microsoft.com/en-us/windows-hardware/drivers/kernel/thermal-management-implementation
[H28]: https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/
[H30]: https://learn.microsoft.com/en-us/windows/arm/overview
[W11]: https://learn.microsoft.com/en-us/windows/win32/api/pdh/nf-pdh-pdhaddenglishcounterw
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
