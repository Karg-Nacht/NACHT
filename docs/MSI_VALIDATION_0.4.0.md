# NACHT 0.4.0 MSI validation

The Windows x64 package uses WiX 3.14.1, an embedded cabinet, and a per-machine
installation under Program Files. A removable PATH component exposes `nacht`
in new terminals. The installer and portable executable are unsigned.

| Check | Status | Evidence |
|---|---|---|
| Package table and cabinet inspection | PASSED | WiX validation and Windows Installer table queries confirmed x64, per-machine scope, numeric version 0.3.999, embedded cabinet, major-upgrade rows, standard install/remove actions, and removable machine PATH authoring. |
| Standard-user extraction and portable payload comparison | PASSED | WiX cabinet extraction succeeded. The executable and license bundle matched the published standalone files byte-for-byte. |
| Standard-user installation and elevation boundary | UNVERIFIED | No installer was launched against the development host. |
| Elevated fresh installation | UNVERIFIED | No disposable Windows environment was available locally. |
| Major upgrade and downgrade handling | UNVERIFIED | Upgrade authoring requires a live MSI lifecycle test. |
| Uninstallation and real PATH restoration | UNVERIFIED | The development host's machine PATH was left untouched. |
| Configuration migration | PASSED | The portable schema 1 to 2 migration and backup are exercised independently of MSI. |
| Retention during MSI removal | UNVERIFIED | Runtime data resides in per-user directories outside the installer's authored file paths. Live retention still requires testing. |

Use a disposable Windows VM and isolated roaming and local application data.
Snapshot the VM before the test and verify that no NACHT product is installed.
Capture the raw machine PATH registry value and type. Verify fresh install,
upgrade from the archived 0.2.0 package, schema migration with an old config,
and uninstall separately. Confirm registration, installed executable, PATH
entry, and the expected version at each stage. Compare hashes of the test
configuration, history and exports before and after uninstall. In cleanup,
restore the original PATH and verify its raw bytes and type. Revert the VM
snapshot if cleanup fails or the test is interrupted.
