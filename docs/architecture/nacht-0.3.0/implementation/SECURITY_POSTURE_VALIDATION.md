# Security posture validation

| ID | Standard-token results | Remaining |
|---|---|---|
| R017 | INetFwPolicy2 returned separate Domain, Private and Public rows. WSC reported unavailable monitoring on a host with Security Center disabled. WMI confirmed Defender’s status class was absent. | Active/passive Defender, third-party AV product state, mixed and domain-managed firewall configurations. |
| R018 | Firmware reported UEFI, Secure Boot reported disabled, and TPM Base Services reported TPM 2.0. FVE did not return volume rows within its two-second collection budget. A separate local CIM query confirmed FVE access was denied by this token. | Secure Boot enabled and legacy BIOS, TPM absent and known vTPM, encrypted/locked/converting volumes and elevated FVE. The current TPM interface does not establish whether the guest’s TPM is virtual. |

The WSC aggregate health and product views are distinct from Defender state. All three firewall profiles retain their own live enabled and active values. Secure Boot uses the OS boot-state registry value once firmware type reports UEFI. TBS exposes TPM presence and interface information. FVE requests only protection, conversion, encrypted percentage and lock status. The collector does not enumerate key protectors or recovery material.

Protection datasets are factual and do not emit infection findings. The BitLocker classifier fixture preserves encryption, protection and lock status independently.

- [Windows Security Center health](https://learn.microsoft.com/en-us/windows/win32/api/wscapi/nf-wscapi-wscgetsecurityproviderhealth)
- [Firewall profile interface](https://learn.microsoft.com/en-us/windows/win32/api/netfw/nn-netfw-inetfwpolicy2)
- [BitLocker conversion status](https://learn.microsoft.com/en-us/windows/win32/secprov/getconversionstatus-win32-encryptablevolume)
