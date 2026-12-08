# Программная экосистема и проверка издателя

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-SOFTWARE-ECOSYSTEM | software | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Программная экосистема и проверка издателя |

## Overview

Факт. Windows использует несколько моделей установки и обновления. Запись об установке, PE metadata, состав пакета и результат проверки издателя получаются разными способами. [S01] [S04] [S06] [S07] [S08] [S15] [S19]

## Technical Details

| Объект | Поля и исследовательский вывод |
|---|---|
| Win32/MSI | Uninstall key даёт publisher, версию и display name, в MSI возможна проверка install context и product code через `MsiEnumProductsExW`. Статичные метаданные не показывают portable и приложения, не зарегистрированные в читаемом контексте. [W03] [S06] [S19] |
| Store/MSIX | Package family/full name, identity publisher, версия и user scope. Имя пакета связывать отдельно с путем установки и установочным контекстом. Настройки App Installer относятся к конкретному механизму обновления. [S07] [S15] |
| PE EXE/DLL | Machine, секции, imports, version resource, manifest и signature directory. PE заголовок и имя продукта из resource — заявленные метаданные. Хранить разные архитектуры x86, amd64, arm64 и совместимость среды отдельно. [S01] [S02] [S03] [S13] |
| Driver package | INF, каталог, файлы и идентификаторы устройств. Отдельно фиксировать устройство с привязкой к драйверу, загруженный компонент при известности и пакет в inventory. [S08] [W15] |
| Хэш, сертификат и время | SHA-256 по точным байтам для match. Для Authenticode — embedded или каталог, политика доверия, chain/revocation context, timestamp, время и статус. File hash и catalog member hash хранятся отдельно. [S01] [S04] [S05] [S10] [S11] [S14] |
| Совместимость и обновления | Развести Machine field, наличие зависимостей, manifest и локальные compatibility hints. WUA history, MSIX update settings и vendor log показывают разные механизмы. Для стороннего updater изучать официальный интерфейс отдельно. [S01] [S03] [S13] [S15] [G06] |

## Data Sources

Registry views, Windows Installer APIs, локальный package manager, INF/catalog metadata, PE resources, криптографическое доверие Windows и локальные явно доверенные справочники. Собирать идентификаторы текущего scope и coverage. [W03] [S01] [S04] [S06] [S07] [S08] [S19]

## APIs

`MsiEnumProductsExW`, `PackageManager.FindPackagesForUser`, version information APIs, `WinVerifyTrust`, `CryptCATAdminCalcHashFromFileHandle2`, `CertGetCertificateChain`, `GetFileInformationByHandleEx(FileIdInfo)`. PE парсится как bounded байты. [S01] [S02] [S04] [S05] [S07] [S10] [S12] [S19]

## Permissions

Учитывать per-user/per-machine и WOW64. Доступ к другому пользователю для пакетного инвентаря требует отдельного подтверждения контрактом и стендом. Выполнять криптографические проверки в явно зафиксированном локальном режиме. [W03] [S07] [S14] [S19]

## Alternative Methods

MSI и Registry дополняют друг друга. Для прежних portable объектов доступны bounded PE/хэш и действительная подпись. Для Autoruns использовать только вручную выбранный результат анализа, если scope содержит автозагрузку. [S01] [S04] [S06] [S11] [S16] [S19]

## Limitations

Win32_Product способен запустить проверки согласованности установленных пакетов, поэтому его исключают из read-only inventory. Наличие ресурса VersionInfo, сходное имя или путь без проверенной идентичности не дают надёжной атрибуции. [S02] [S09]

## Reliability

Вывод. Связка file identity, SHA-256, валидной подписи под известной политикой и согласованной package identity повышает уверенность в идентификации. Offline trusted issuer и свежая ревокация — разные состояния. Промежуточный итог `unknown` полезен для инвентаря.

## False Positives

Нормальные неизвестные объекты — локально собранные Go/SDK binaries, unsigned internal software, portable tools и обновлённый подписанный пакет с новым хэшем. Сильные сигналы для расследования — подтверждённое нарушение целостности или локальный доверенный match при доказанной привязке к байтам.

## NACHT Integration

Расширить `software.installed` из существующего Registry inventory. Разделить display attributes, observations of identity/trust и verdict rule. Проверять file-ID и атрибуты до/после, повторные изменения помечать как гонку и не кешировать.

## Testing Strategy

Fixtures MSI per-machine/user, WinGet-only portable case, MSI с отсутствующим display name, MSIX current-user, embedded/catalog signed и benign unsigned file. Проверить malicious-looking name у тестового файла, испорченный PE, недоступные ACL и локальный режим trust без сетевых обращений.

## Предлагаемые проверки

Проверять scope установленных приложений, источник версии, наличие точного совпадения файла и явное состояние подписания. [S02] [S04] [S07] [S19]

## Предлагаемые алгоритмы

[Software Reputation](../algorithms/SOFTWARE_REPUTATION.md) разделяет инвентарь, trust и локальные совпадения.

## Связанные документы

[Authenticode и файлы](AUTHENTICODE_PE.md) · [Ложные срабатывания](../security/FALSE_POSITIVES.md)

## References

- [G06] · WUA IUpdateSearcher QueryHistory
- [S01] · PE format
- [S02] · Version information
- [S03] · Application manifests
- [S04] · WinVerifyTrust
- [S05] · CryptCATAdminCalcHashFromFileHandle2
- [S06] · Windows Installer uninstall registry key
- [S07] · PackageManager FindPackagesForUser
- [S08] · Components of a driver package
- [S09] · Win32_Product side effects
- [S10] · CertGetCertificateChain
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S12] · FILE_ID_INFO
- [S13] · Compatibility Administrator
- [S14] · Windows WinVerifyTrust data and revocation URL policy
- [S15] · MSIX app installer update settings
- [S16] · Sysinternals Autoruns
- [S19] · MsiEnumProductsExW
- [W03] · Registry keys, access rights and WOW64
- [W15] · Device interface enumeration

[G06]: https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory
[S01]: https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
[S02]: https://learn.microsoft.com/en-us/windows/win32/menurc/version-information
[S03]: https://learn.microsoft.com/en-us/windows/win32/sbscs/application-manifests
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S05]: https://learn.microsoft.com/en-us/windows/win32/api/mscat/nf-mscat-cryptcatadmincalchashfromfilehandle2
[S06]: https://learn.microsoft.com/en-us/windows/win32/msi/uninstall-registry-key
[S07]: https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser
[S08]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/components-of-a-driver-package
[S09]: https://learn.microsoft.com/en-us/troubleshoot/windows-server/admin-development/windows-installer-reconfigured-all-applications
[S10]: https://learn.microsoft.com/en-us/windows/win32/api/wincrypt/nf-wincrypt-certgetcertificatechain
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S13]: https://learn.microsoft.com/en-us/windows/deployment/planning/compatibility-administrator-users-guide
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
[S15]: https://learn.microsoft.com/en-us/windows/msix/app-installer/update-settings
[S16]: https://learn.microsoft.com/en-us/sysinternals/downloads/autoruns
[S19]: https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msienumproductsexw
[W03]: https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry-key-security-and-access-rights
[W15]: https://learn.microsoft.com/en-us/windows-hardware/drivers/install/enumerating-installed-device-interface-classes
