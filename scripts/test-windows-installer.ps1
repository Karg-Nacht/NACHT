# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param([Parameter(Mandatory)][string] $Distribution)

$ErrorActionPreference = 'Stop'
if ($env:NACHT_RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'This per-machine installer test requires a disposable GitHub-hosted Windows runner.'
}
$dist = (Resolve-Path -LiteralPath $Distribution).Path
$stable = Join-Path $dist 'nacht-0.4.0-windows-amd64.msi'
$previous = Join-Path $env:RUNNER_TEMP 'nacht-rc1.msi'
$folder = Join-Path $env:ProgramFiles 'NACHT'
$installed = Join-Path $folder 'nacht.exe'
$machine = [Microsoft.Win32.Registry]::LocalMachine.OpenSubKey('SYSTEM\CurrentControlSet\Control\Session Manager\Environment')
function Read-MachinePath {
    $machine.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
}
$originalPath = Read-MachinePath
$originalType = $machine.GetValueKind('Path')
if ((Test-Path $folder) -or (($originalPath -split ';').TrimEnd('\') -contains $folder)) {
    throw 'Expected a clean runner'
}

function Invoke-Installer([string] $action, [string] $package, [int] $expected = 0) {
    $log = Join-Path $env:RUNNER_TEMP 'nacht-msi-test.log'
    $process = Start-Process msiexec.exe -ArgumentList "$action `"$package`" /qn /norestart /l*v `"$log`"" -WindowStyle Hidden -Wait -PassThru
    if ($process.ExitCode -ne $expected) { throw "Windows Installer returned $($process.ExitCode), expected $expected" }
}
function Assert-Installed([string] $version) {
    $reported = & $installed version
    if ($LASTEXITCODE -ne 0 -or "$reported" -notmatch "(?<![\w.-])$([regex]::Escape($version))(?![\w.-])") { throw "Unexpected installed version: $reported" }
    if (@(((Read-MachinePath) -split ';').TrimEnd('\') -eq $folder).Count -ne 1) { throw 'Expected one installation directory on machine PATH' }
    if ($version -eq '0.4.0' -and $machine.GetValueKind('Path') -ne $originalType) { throw 'Install changed machine PATH type' }
}
function Assert-Removed {
    if (Test-Path $installed) { throw 'Uninstall left the installed executable' }
    if (Test-Path (Join-Path $folder 'NACHT-LICENSES.txt')) { throw 'Uninstall left the installed notices' }
    $restored = Read-MachinePath
    $type = $machine.GetValueKind('Path')
    if ($type -ne $originalType) { throw "Machine PATH type changed from $originalType to $type" }
    if ($restored -cne $originalPath) {
        $i = 0
        while ($i -lt [Math]::Min($originalPath.Length,$restored.Length) -and $originalPath[$i] -ceq $restored[$i]) { $i++ }
        $tailOnly = $restored.TrimEnd(';') -ceq $originalPath.TrimEnd(';')
        throw "Machine PATH differs at offset $i. Length $($originalPath.Length) -> $($restored.Length). Only trailing delimiters changed: $tailOnly"
    }
}

function Make-RollbackFixture {
    # Execute the real installation script, then fail before InstallFinalize.
    # The release MSI remains untouched.
    $fixture = Join-Path $env:RUNNER_TEMP 'nacht-rollback-test.msi'
    Copy-Item -LiteralPath $stable -Destination $fixture
    $installer = New-Object -ComObject WindowsInstaller.Installer
    $db = $installer.OpenDatabase($fixture, 1)
    $statements = @(
        "INSERT INTO CustomAction (Action, Type, Target) VALUES ('TestRollback', 19, 'Requested rollback test')",
        "INSERT INTO InstallExecuteSequence (Action, Sequence) VALUES ('InstallExecute', 6500)",
        "INSERT INTO InstallExecuteSequence (Action, Sequence) VALUES ('TestRollback', 6550)"
    )
    try {
        foreach ($sql in $statements) {
            $view = $db.OpenView($sql)
            try { [void]$view.Execute() } finally {
                [void]$view.Close()
                [void][Runtime.InteropServices.Marshal]::FinalReleaseComObject($view)
            }
        }
        [void]$db.Commit()
    } finally {
        [void][Runtime.InteropServices.Marshal]::FinalReleaseComObject($db)
        [void][Runtime.InteropServices.Marshal]::FinalReleaseComObject($installer)
    }
    return $fixture
}

Invoke-WebRequest 'https://github.com/Karg-Nacht/NACHT/releases/download/v0.4.0-rc.1/nacht-windows-amd64.msi' -OutFile $previous
if ((Get-FileHash $previous).Hash -ne '03FC1BB799AA94D50604D6ACF39554F19F8E166020A3DFF13ADECB27D78A7B38') { throw 'RC1 digest mismatch' }
$env:APPDATA = Join-Path $env:RUNNER_TEMP 'nacht-roaming'
$env:LOCALAPPDATA = Join-Path $env:RUNNER_TEMP 'nacht-local'

$failedInstall = Make-RollbackFixture
Invoke-Installer /i $failedInstall 1603
if (!(Select-String -Quiet -SimpleMatch 'Requested rollback test' -LiteralPath (Join-Path $env:RUNNER_TEMP 'nacht-msi-test.log'))) {
    throw 'The test MSI failed before the requested rollback'
}
Assert-Removed
Invoke-Installer /i $stable
Assert-Installed '0.4.0'
Invoke-Installer /x $stable
Assert-Removed
Invoke-Installer /i $previous
Assert-Installed '0.4.0-rc.1'
# An already-installed RC can have changed the registry type before the
# upgrade starts. Preserve the administrator's current type across the upgrade.
$originalType = $machine.GetValueKind('Path')
$record = (& $installed scan quick --json | Out-String) | ConvertFrom-Json
if ($LASTEXITCODE -notin @(0,6) -or !$record.id) { throw 'RC1 scan failed' }
& $installed reports export $record.id --format txt
if ($LASTEXITCODE -ne 0) { throw 'RC1 export failed' }
$files = @(Get-ChildItem "$env:APPDATA/nacht","$env:LOCALAPPDATA/nacht" -Recurse -File |
    Where-Object { $_.Name -in @('config.toml', "$($record.id).json") -or $_.Name -like "$($record.id)-*.txt" })
if ($files.Count -ne 3) { throw 'Expected configuration, history and exported report' }
$before = $files | Get-FileHash
Invoke-Installer /i $stable
Assert-Installed '0.4.0'
foreach ($pair in @(@($installed,'nacht-windows-amd64.exe'), @((Join-Path $folder 'NACHT-LICENSES.txt'),'NACHT-LICENSES.txt'))) {
    if ((Get-FileHash $pair[0]).Hash -ne (Get-FileHash (Join-Path $dist $pair[1])).Hash) { throw 'Installed payload differs from release' }
}
Invoke-Installer /i $previous 1603
Assert-Installed '0.4.0'
$reloaded = (& $installed reports show $record.id --json | Out-String) | ConvertFrom-Json
if ($LASTEXITCODE -ne 0 -or $reloaded.id -ne $record.id) { throw 'Could not replay RC1 history after upgrade' }
Invoke-Installer /x $stable
Assert-Removed
foreach ($file in $before) {
    if ((Get-FileHash -LiteralPath $file.Path).Hash -ne $file.Hash) { throw 'Installer changed per-user data' }
}
Write-Output 'Rollback, fresh install, RC1 upgrade, downgrade rejection, payload, history and PATH restoration passed.'
