# Windows Installer qualification for NACHT 0.4.0

The x64 MSI installs two files under Program Files and adds the install directory to machine PATH. The portable executable and MSI are unsigned. The package uses WiX 3.14.1, an embedded cabinet, numeric product version `0.4.0` and the existing NACHT upgrade code.

## Results on a disposable Windows Server 2022 runner

| Scenario | Verified outcome |
| --- | --- |
| Rollback | A copy of the MSI deliberately failed after InstallExecute and before InstallFinalize. The log identified the requested failure. Windows Installer removed the files and restored the original raw PATH string and registry value type. |
| Fresh install and uninstall | The installed CLI reported 0.4.0. PATH contained exactly one NACHT directory. Removal restored the original PATH text and type and removed the executable and notices. |
| Upgrade from public RC1 | The harness verified the RC1 download against its pinned SHA-256, installed it, ran a real Quick scan and exported the result. The 0.4.0 executable reopened the saved report by its original ID. |
| Downgrade | Installing RC1 over 0.4.0 returned Windows Installer error 1603. The installed version remained 0.4.0. |
| Payload and retained data | The installed executable and notices matched the distribution files by SHA-256. The RC1 configuration, history record and text export retained their original hashes after upgrade and removal. |

The initial lifecycle test caught an uninstall changing expandable PATH to a plain registry string. The MSI now records the type present at the start of the operation. Windows Installer manages the directory entry. A first-party action restores the type using the current value in a registry transaction. It also runs during rollback. An upgrade from a previously installed RC preserves the type present **at upgrade time**. The pre-RC type cannot be inferred. [Initial failure](https://github.com/Karg-Nacht/NACHT/actions/runs/48165933368) · [Passing lifecycle and rollback](https://github.com/Karg-Nacht/NACHT/actions/runs/48302526218)

The harness runs on disposable GitHub-hosted Windows workers and uses temporary per-user directories. Re-run the **Qualify Windows release** workflow to build the MSI, test it and download the exact package as `qualified-windows-x64`. The real desktop UAC prompt and an upgrade from the archived 0.2.0 MSI remain unverified. [Workflow](../.github/workflows/windows-release.yml) · [Test script](../scripts/test-windows-installer.ps1)
