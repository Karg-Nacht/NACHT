# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param(
    [ValidatePattern('^\d+\.\d+\.\d+$')]
    [string] $Version = '0.4.0',
    [string] $OutputDirectory,
    [string] $WixBin,
    [string] $Binary,
    [string] $Go = 'go'
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$dist = if ($OutputDirectory) { $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDirectory) } else { Join-Path $root "dist/$Version" }
if (-not $Binary) { $Binary = Join-Path $dist 'nacht-windows-amd64.exe' }
$Binary = (Resolve-Path -LiteralPath $Binary).Path
$candle = if ($WixBin) { Join-Path $WixBin 'candle.exe' } else { 'candle.exe' }
$light = if ($WixBin) { Join-Path $WixBin 'light.exe' } else { 'light.exe' }
New-Item -ItemType Directory -Force $dist | Out-Null
$work = Join-Path $dist 'wix'
New-Item -ItemType Directory -Force $work | Out-Null
$object = Join-Path $work 'nacht.wixobj'
$msi = Join-Path $dist "nacht-$Version-windows-amd64.msi"
$pathDll = Join-Path $work 'path_type.dll'
if (-not (Get-Command cl.exe -ErrorAction SilentlyContinue) -or $env:VSCMD_ARG_TGT_ARCH -ne 'x64') {
    $locator = Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio/Installer/vswhere.exe'
    $vs = & $locator -latest -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
    if (!$vs) { throw 'The MSI build requires the Visual Studio x64 C++ build tools and Windows SDK' }
    Import-Module (Join-Path $vs 'Common7/Tools/Microsoft.VisualStudio.DevShell.dll')
    Enter-VsDevShell -VsInstallPath $vs -SkipAutomaticLocation -DevCmdArguments '-arch=x64 -host_arch=x64'
}
& cl.exe /nologo /W4 /WX /O2 /std:c17 /LD (Join-Path $root 'packaging/windows/path_type.c') "/Fo$work/path_type.obj" /link /NOENTRY /NODEFAULTLIB /DYNAMICBASE /NXCOMPAT "/OUT:$pathDll" "/IMPLIB:$work/path_type.lib" kernel32.lib advapi32.lib ktmw32.lib msi.lib
if ($LASTEXITCODE -ne 0) { throw 'Could not build Windows Installer PATH type actions' }

$goRoot = & $Go env GOROOT
if ($LASTEXITCODE -ne 0) { throw 'Could not locate Go toolchain notices' }
$notices = Join-Path $dist 'NACHT-LICENSES.txt'
$sections = [Collections.Generic.List[string]]::new()
foreach ($name in @('COPYRIGHT', 'LICENSE', 'THIRD_PARTY_NOTICES.md', 'packaging/licenses/Unicode-LICENSE.txt')) {
    $sections.Add("$name$([Environment]::NewLine)" + [IO.File]::ReadAllText((Join-Path $root $name)))
}
foreach ($source in @(
    @{ Base = $root; Prefix = ''; Directory = (Join-Path $root 'vendor') },
    @{ Base = $goRoot; Prefix = 'Go toolchain/'; Directory = (Join-Path $goRoot 'src/vendor') }
)) {
    $noticeFiles = Get-ChildItem -LiteralPath $source.Directory -Recurse -File |
        Where-Object Name -Match '^(LICENSE|NOTICE|PATENTS|COPYRIGHT|COPYING)(\..*)?$' |
        Sort-Object FullName
    foreach ($file in $noticeFiles) {
        $label = $source.Prefix + $file.FullName.Substring($source.Base.Length + 1).Replace('\','/')
        $sections.Add($label + [Environment]::NewLine + [IO.File]::ReadAllText($file.FullName))
    }
}
foreach ($name in @('LICENSE', 'PATENTS')) {
    $sections.Add("Go toolchain/$name$([Environment]::NewLine)" + [IO.File]::ReadAllText((Join-Path $goRoot $name)))
}
$localeReader = 'vendor/github.com/mattn/go-localereader/README.md'
$sections.Add("$localeReader$([Environment]::NewLine)" + [IO.File]::ReadAllText((Join-Path $root $localeReader)))
$separator = [Environment]::NewLine + ('-' * 72) + [Environment]::NewLine
[IO.File]::WriteAllText($notices, ($sections -join $separator))

& $candle -nologo -arch x64 "-dProductVersion=$Version" "-dBinaryPath=$Binary" "-dNoticesPath=$notices" "-dPathTypeDll=$pathDll" -out $object (Join-Path $root 'packaging/windows/nacht.wxs')
if ($LASTEXITCODE -ne 0) { throw 'WiX compile failed' }
& $light -nologo -out $msi -pdbout (Join-Path $work 'nacht.wixpdb') $object
if ($LASTEXITCODE -ne 0) { throw 'WiX link or MSI validation failed' }
Write-Output $msi
