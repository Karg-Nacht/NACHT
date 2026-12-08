# Software Reputation Engine

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-SOFTWARE-REPUTATION | algorithms | 2026-12-05 | PROPOSED · UNVERIFIED | Software Reputation Engine |

## Overview

Локальная идентификация и доверие к файлу с явным источником.

## Technical Details

Decision table. Exact digest → known match каталога с происхождением. Identified package при совместимом publisher/identity. Signal conflict если digest поменялся или trust violation. Если ни одно условие не выполнено, unknown.

**Выход.** Identity, trust under policy, reputation and scope отдельно. Конфликт сообщает, какие атрибуты разошлись.

**Псевдокод.**

```text
snapshot = bounded_read_with_identity(file)
if snapshot.raced: return inconsistent
return classify(local_catalog, snapshot, trust_under_policy, package_evidence)
```

**Сложность и память.** O(bytes) для хэша, O(1) lookup с индексом. Память O(B) для потокового буфера и O(K) для ограниченного локального каталога.

## Data Sources

Стабильный file identity и stat, SHA-256, actual trust result, package membership, версионированный local catalog. Два чтения stat на одном процессе проверки. [S04] [S11] [S12]

## APIs

Операция над нормализованными наблюдениями. Windows API и их семантика перечислены в [матрице источников](../05_PROVIDER_MATRIX.md).

## Permissions

Алгоритм использует уже собранный scope. ACL каждого исходного наблюдения наследуются из провайдера.

## Alternative Methods

При недостаточной телеметрии использовать явно ограниченный диагностический результат согласно условиям ниже.

## Limitations

Использовать отдельные trust modes для различных файлов/пакетов. Подпись не сообщает функцию/поведение. [S01] [S04] [S14]

**Пропуски и противоречия.** Denied, hash cap reached, unknown revocation и unsupported type различны. Новая версия неизвестна, пока нет достоверного источника. Противоречивые записи каталога сохраняют provenance.

## Reliability

Сравнивать output на фиксированной версии входного контракта, сохранять первичные причины исхода.

## False Positives

Использовать отдельные trust modes для различных файлов/пакетов. Подпись не сообщает функцию/поведение. [S01] [S04] [S14]

## NACHT Integration

`internal/security`, `internal/app/security_windows.go`, инвентарь `internal/app/inventory_windows.go`. Согласовать поля с [архитектурой](../architecture/INTELLIGENCE_ARCHITECTURE.md).

## Testing Strategy

**Синтетика.** Unsigned benign неизвестен, недействующий cached revocation остаётся unknown freshness, digest mismatch даёт отдельный сигнал, raced file не кешируется.

**Метрики и приёмка.** 0 unknown → malicious, exact-match precision и reproducibility, cap exceeded outcome без маскировки.

## Предлагаемые проверки

Локальная идентификация и доверие к файлу с явным источником.

## Предлагаемые алгоритмы

Decision table. Exact digest → known match каталога с происхождением. Identified package при совместимом publisher/identity. Signal conflict если digest поменялся или trust violation. Если ни одно условие не выполнено, unknown.

## Связанные документы

[Каталог алгоритмов](ALGORITHM_RESEARCH.md) · [Программа верификации](../testing/VALIDATION.md)

## References

- [S01] · PE format
- [S04] · WinVerifyTrust
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [S12] · FILE_ID_INFO
- [S14] · Windows WinVerifyTrust data and revocation URL policy

[S01]: https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[S12]: https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info
[S14]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data
