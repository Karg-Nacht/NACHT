# Защитная телеметрия Windows

| Идентификатор | Категория | Дата исследования | Статус сведений | Область NACHT |
|---|---|---|---|---|
| NACHT-K-DEFENSIVE-SECURITY | security | 2026-12-05 | DOCUMENTED · PROPOSED · UNVERIFIED | Защитная телеметрия Windows |

## Overview

Факт. Доступное состояние хоста и события разных провайдеров могут подтверждать одно наблюдение на разных временных уровнях. ATT&CK даёт классификацию наблюдений, NIST — процесс анализа, CISA — контекст инцидентов и защитных мер. [D01] [D11] [D15]

## Technical Details

| Проверка | Наблюдаемые признаки и источники | Ограничение · отрицательный тест |
|---|---|---|
| Неожиданная задача | COM Task Scheduler — текущая конфигурация. Security 4698 или журнал Task Scheduler при наличии — регистрация. Проверять историю и доверие к целевому файлу отдельно. [W06] [D03] [D30] | Агент обновления, административный планировщик, denied child folder. Fixture с задачей, подтвержденной без последующего запуска. |
| Неожиданная служба | SCM status/config, PnP context и доступные журналы установки. Связать service name с сущностью образа, источником и окном изменения. [W05] [W32] [D04] | Новые драйверы, managed software, уже удалённая служба. Проверить совпадение имён в разных окнах. |
| Изменение автозапуска | Инвентарь известных точек, фича Audit/Sysmon Registry events если настроена. Отметить срок и scope baseline. [W03] [D05] [D12] | Первая установка или смена профиля. Fixture hash/path change в утвержденное окно. |
| Необычная связка процессов | Событие создания, идентичность родителя и потомка, доверие к образу. Security 4688 и Sysmon 1 имеют разные поля и условия. [W22] [D12] [D24] | Wrapper IDE, обновление, PID reuse. Fixture с пропущенным parent и конфликтом времени. |
| Сетевое поведение | Локальные TCP/UDP snapshots и опциональная процессная сетевая телеметрия Sysmon 3 при наличии. Подтверждать идентичность процесса с учётом времени. [W23] [W27] [D12] | VPN, Node build, CDN, DNS и UDP отсутствуют в read-only packet history. Тест в fixture с normal loopback/IPv6/snapshot churn. |
| Целостность файла | Сравнить точные байты с доверенным local baseline, проверить текущую подпись и release context. [S04] [S11] | Автоматическое обновление, замена файла во время чтения. Fixture с unsigned benign и digest mismatch. |
| Индикация credential theft | Использовать только события защитного продукта, уже имеющуюся audit/Sysmon ProcessAccess при доступе и контекст установки. Заключение — отсутствие или наличие обоснованного подозрения по метаданным. [D07] [D12] [D13] | EDR, AV, диагностика. Тест на синтетических событиях, не обращаться к памяти целевого процесса. |
| Сбой видимости или защиты | WSC/Defender status, Defender Operational, Security 1102 при доступе. Связать с плановым изменением политики, другими источниками и состоянием канала. [W33] [D08] [D13] [D26] [D28] | Пассивный Defender при другом AV, обслуживание и ограничение ACL. Fixture с отсутствующим журналом без finding. |
| Конфигурационные отклонения | Active firewall profile, boot trust, TPM, BitLocker per volume, текущая и заявленная политика. [W34] [D25] [H29] [D29] | VM с vTPM или BIOS, отключенный профиль VPN, volume protection suspended, отказ чтения. Fixture по каждому различному состоянию. |

## Data Sources

SCM, Task Scheduler, WSC, Defender, firewall, Event Log, локальные подписи, сетевые snapshot и аккуратно нормализованные ранее записанные журналы. У источников фиксировать конфигурацию, окно и ACL. [W04] [W06] [W08] [W33] [W34] [S04] [D12] [D13]

## APIs

Стандартные readers `EvtQuery/EvtRender`, SCM query rights, Task Scheduler COM, `INetFwPolicy2`, `WscGetSecurityProviderHealth`, Defender status, Storage protection status и IP Helper. Доступ к Security channel и аудит проверяются отделённо. [W05] [W06] [W08] [W09] [W23] [W33] [W34] [D24] [D26] [D29]

## Permissions

Под текущим токеном частичная видимость ожидаема. Не запрашивать process access для чтения содержимого памяти. Результат чужого AV или Security channel допускает `restricted` и явный scope. [W12] [W21] [W31] [D26]

## Alternative Methods

При отсутствии Sysmon сохранить доступные 4688 и snapshot с отметкой, что network history и process GUID могут отсутствовать. При отсутствии Defender status применить WSC как агрегат продукта и доступный журнал для истории. [W23] [W33] [D12] [D13] [D24]

## Limitations

Техника ATT&CK указывает на возможный класс поведения. Политики, журналы и состояние агента защиты различаются. У NACHT нет полной видимости истории, kernel/firmware, внешней сети и действий других хостов. [D01] [D12] [D15]

## Reliability

Вывод. Findings требуют структурированного evidence и оценки охвата. Если спорная идентичность процесса или файла влияет на правило, ослабить вывод или остановить атрибуцию.

## False Positives

Отдельные классы benign подписанных и unsigned установщиков, приложений доставки, архиваторов, резервного копирования, VPN и администратора. Для каждого правила предусмотреть отрицательный пример в типичном окружении.

## NACHT Integration

Расширить существующий Security Inspector общим evidence и coverage, сохранив текущие ID и их defaults. Для новых наборов правил фиксировать источник, область применения, версию и ограничения.

## Testing Strategy

Воспроизвести только обезличенные записи или синтетические структуры. Проверить duplicate event, изменение порядка, revocation unknown, denied channel, отсутствие Sysmon, mismatch process time и штатное обновление.

## Предлагаемые проверки

Добавить типовые состояния AV, firewall, Secure Boot, TPM и BitLocker и связывать их с доступной историей. [W33] [W34] [D25] [H29] [D29]

## Предлагаемые алгоритмы

Оценивать evidence и coverage отдельно. Привязывать историю к объекту и ограничивать окна корреляции.

## Связанные документы

[Поведение вредоносного ПО](MALWARE_BEHAVIOR.md) · [Инструменты обнаружения](DETECTION_TECHNOLOGIES.md) · [Спецификация защитных правил](../algorithms/DEFENSIVE_DETECTION.md)

## References

- [D01] · MITRE ATT&CK Detection Strategies
- [D03] · Scheduled Task
- [D04] · Windows Service
- [D05] · Registry Run Keys and Startup Folder
- [D07] · Credential access detection context
- [D08] · Disable or Modify Tools T1685
- [D11] · Joint CISA and FBI StopRansomware guide
- [D12] · Sysinternals Sysmon
- [D13] · Defender Antivirus event reference
- [D15] · NIST SP 800-61 Rev. 3 incident response
- [D24] · Security event 4688 process creation
- [D25] · Secure Boot and Trusted Boot
- [D26] · Microsoft Defender Antivirus Get-MpComputerStatus
- [D28] · Microsoft Security event 1102
- [D29] · Win32_EncryptableVolume
- [D30] · Security audit event 4698
- [H29] · Tbsi_GetDeviceInfo
- [S04] · WinVerifyTrust
- [S11] · NIST FIPS 180-4 Secure Hash Standard
- [W03] · Registry keys, access rights and WOW64
- [W04] · Service security and access rights
- [W05] · EnumServicesStatusExW
- [W06] · Task Scheduler 2.0 interfaces
- [W08] · EvtQuery
- [W09] · EvtRender
- [W12] · Process security and access rights
- [W21] · Access control model
- [W22] · GetProcessTimes
- [W23] · GetExtendedTcpTable
- [W27] · GetExtendedUdpTable
- [W31] · Event logging channel access
- [W32] · QueryServiceConfigW
- [W33] · Security Center provider health
- [W34] · INetFwPolicy2

[D01]: https://attack.mitre.org/detectionstrategies/
[D03]: https://attack.mitre.org/techniques/T1053/005/
[D04]: https://attack.mitre.org/techniques/T1543/003/
[D05]: https://attack.mitre.org/techniques/T1547/001/
[D07]: https://attack.mitre.org/tactics/TA0006/
[D08]: https://attack.mitre.org/techniques/T1685/
[D11]: https://www.ic3.gov/CSA/2023/231019.pdf
[D12]: https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon
[D13]: https://learn.microsoft.com/en-us/defender-endpoint/troubleshoot-microsoft-defender-antivirus
[D15]: https://csrc.nist.gov/pubs/sp/800/61/r3/final
[D24]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4688
[D25]: https://learn.microsoft.com/en-us/windows/security/operating-system-security/system-security/secure-the-windows-10-boot-process
[D26]: https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus
[D28]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-1102
[D29]: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
[D30]: https://learn.microsoft.com/en-us/windows/security/threat-protection/auditing/event-4698
[H29]: https://learn.microsoft.com/en-us/windows/win32/api/tbs/nf-tbs-tbsi_getdeviceinfo
[S04]: https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust
[S11]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
[W03]: https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry-key-security-and-access-rights
[W04]: https://learn.microsoft.com/en-us/windows/win32/services/service-security-and-access-rights
[W05]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-enumservicesstatusexw
[W06]: https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-2-0-interfaces
[W08]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery
[W09]: https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtrender
[W12]: https://learn.microsoft.com/en-us/windows/win32/procthread/process-security-and-access-rights
[W21]: https://learn.microsoft.com/en-us/windows/win32/secauthz/access-control-model
[W22]: https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes
[W23]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable
[W27]: https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedudptable
[W31]: https://learn.microsoft.com/en-us/windows/win32/wes/windows-event-log
[W32]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-queryserviceconfigw
[W33]: https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth
[W34]: https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2
