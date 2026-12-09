# Build and package

The Windows 0.4.0 release uses Go 1.26.12 and the packages pinned under `vendor/`. Install that toolchain before an offline build. With automatic toolchain selection, Go can download the version specified in `go.mod`. Binaries are built with CGO disabled.

## Portable builds

From the project directory on Windows, run:

```powershell
./scripts/build.ps1
./dist/0.4.0/nacht-windows-amd64.exe version
```

For the same x64 target from Bash, run `NACHT_DIST=dist/0.4.0 bash scripts/build.sh windows`. Both build scripts use the vendored dependencies, omit the host-specific Go build ID, and embed version 0.4.0. Use the SHA-256 manifest to compare the resulting executable with the published one.

On Linux, run:

```sh
NACHT_DIST=dist/0.1.1 bash scripts/build.sh linux
./dist/0.1.1/nacht-linux-amd64 version
```

The PowerShell build defaults to Windows x64 and stores the result in `dist/0.4.0`. Use `-Target linux -OutputDirectory PATH` for a Linux 0.1.1 compatibility build. The portable Windows executable opens its dashboard in a terminal or from Explorer. On Linux, grant execute permission with `chmod +x nacht-linux-amd64` after copying a file that has lost its executable bit.

## Windows MSI

Use WiX Toolset 3.14.1 and Visual Studio C++ Build Tools with the Windows SDK. The MSI build uses the x64 C compiler for the installer action that preserves the registry type of machine PATH. Put `candle.exe` and `light.exe` on PATH or pass their directory with `-WixBin`.

```powershell
./scripts/build.ps1
./scripts/package-windows.ps1
Get-FileHash ./dist/0.4.0/nacht-windows-amd64.exe, ./dist/0.4.0/nacht-0.4.0-windows-amd64.msi
```

Distribute the generated `NACHT-LICENSES.txt` with the portable executable. The unsigned MSI includes a copy and installs `nacht.exe` under `%ProgramFiles%\NACHT`. Per-machine installation requires administrator approval. Open a new terminal to use `nacht` on PATH. Uninstall from **Settings → Apps → Installed apps → NACHT**.

The **Qualify Windows release** workflow packages the MSI on a disposable Windows runner and uploads the tested executable, installer and notices. Release assets use that tested MSI. WiX generates a new MSI product code for each build.

## Linux RPM and DEB

For the archived Linux 0.1.1 source, use GoReleaser 2.12 or newer from a Git checkout. Run a 0.1.1 tagged build locally with publishing disabled or generate a snapshot.

```sh
goreleaser check
goreleaser release --snapshot --skip=publish
# For a local tagged build, use: goreleaser release --skip=publish,announce
```

GoReleaser writes the packages in `dist/`. The RPM and DEB install `/usr/bin/nacht` and an example configuration in `/usr/share/nacht`. Install with `sudo dnf install ./PACKAGE.rpm` or `sudo apt install ./PACKAGE.deb`. Remove with `sudo dnf remove nacht` or `sudo apt remove nacht`.

The application creates per-user files on first use. Uninstalling the program leaves per-user files available. See [User configuration](CONFIGURATION.md) for their locations.

