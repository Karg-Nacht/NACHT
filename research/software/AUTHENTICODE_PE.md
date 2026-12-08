# Authenticode, PE и идентичность файла

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-AUTHENTICODE-PE | software | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Authenticode, PE и идентичность файла |

## Overview

Windows trust API проверяет действие по выбранному policy provider. Каталог или embedded signature и version resource представляют разные данные. [S01] [S02] [S04] [S05]

## Technical Details

Открыть файл только для чтения, зафиксировать FileIdInfo и размер/время. Ограниченным чтением извлечь PE Machine и version metadata. Проверить Authenticode в явно выбранном offline mode, учесть время, scope результата и фактически использованный путь проверки. SHA-256 по raw bytes использовать для exact match. После чтений повторно сверить идентичность и метаданные. Их совпадение снижает вероятность гонки, но не гарантирует атомарное чтение изменяемого файла. [S01] [S02] [S04] [S05] [S10] [S11] [S12] [S14]

## Data Sources

PE headers/resources, embedded signature, local catalog/trust stores, file identity, SHA-256. [S01] [S02] [S04] [S05] [S11] [S12]

## APIs

`WinVerifyTrust`, `CryptCATAdminCalcHashFromFileHandle2`, `CertGetCertificateChain`, `GetFileInformationByHandleEx(FileIdInfo)`. Для WinVerifyTrust успех только return 0. Для stateful verification закрыть выделенный state handle в конце. [S04] [S05] [S10] [S12] [S14]

## Permissions

Читаемый файл/каталог и подходящая Windows policy. Режим проверки revocation и разрешение URL retrieval — разные настройки. Для локального режима документировать cache-only и тестировать блокировку egress. [S10] [S14]

## Alternative Methods

Встроенный анализ version/PE даёт идентификационные подсказки; если доверие unavailable, выдавать его отдельным состоянием. Сравнивать только эквивалентные trust policy. [S01] [S02] [S04]

## Limitations

TOCTOU, reparse points, изменяемые файлы, locality каталога, неподдерживаемый тип и неизвестная свежесть revocation. Каталожный member digest не использовать для raw SHA-256. [S05] [S11] [S12] [S14]

## Reliability

Ответы valid under policy, unsigned, digest mismatch, trust failure, access denied, unsupported and inconsistent file snapshot различаются. Display publisher хранить отдельно от подписавшего субъекта.

## False Positives

Корпоративные сертификаты, timestamped подпись с истёкшим листом, локальная разработка и безопасный portable файл. Тестировать trust policy каждого случая. [S04] [S10] [S14]

## NACHT Integration

Расширить существующее bounded file inspection в `internal/security`. Общий cache только для совпадающего identity, hash scope и policy, несколько consumers использовать один snapshot.

## Testing Strategy

Тестовые benign PE, resource only, embedded/catalog trust, unknown revocation, tampered, huge, file swap и offline/denied. Проверять, что не запускается обнаруженный target.

## Предлагаемые проверки

Наблюдать trust chain policy, shared file identity, exact hash и bounded limits. [S04] [S05] [S10] [S11] [S12]

## Предлагаемые алгоритмы

Хэш и идентичность обновлять только для того же сырого объекта и scope. При гонке сохранить статус источника.

## Связанные документы

[Программная экосистема](SOFTWARE_ECOSYSTEM.md) · [Software Reputation](../algorithms/SOFTWARE_REPUTATION.md)

## References

- [S01] · PE format
- [S02] · Version information
- [S04] · WinVerifyTrust
- [S05] · CryptCATAdminCalcHashFromFileHandle2
- [S10] · CertGetCertificateChain
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy

[S01]: https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
[S02]: https://learn.microsoft.com/en-us/windows/win32/menurc/version-information
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S05]: https://learn.microsoft.com/en-us/windows/win32/api/mscat/nf-mscat-cryptcatadmincalchashfromfilehandle2
[S10]: https://learn.microsoft.com/en-us/windows/win32/api/wincrypt/nf-wincrypt-certgetcertificatechain
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
