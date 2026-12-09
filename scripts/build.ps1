# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param(
    [ValidateSet('all', 'windows', 'linux')]
    [string] $Target = 'windows',
    [ValidatePattern('^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$')]
    [string] $Version,
    [string] $OutputDirectory,
    [string] $Go = 'go'
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$previous = @($env:GOOS, $env:GOARCH, $env:CGO_ENABLED)
Push-Location $root
try {
    $env:CGO_ENABLED = '0'
    $env:GOARCH = 'amd64'
    foreach ($os in @('windows', 'linux')) {
        if ($Target -ne 'all' -and $Target -ne $os) { continue }
        $buildVersion = if ($Version) { $Version } elseif ($os -eq 'windows') { '0.4.0' } else { '0.1.1' }
        $dist = if ($OutputDirectory) { $OutputDirectory } else { Join-Path 'dist' $buildVersion }
        New-Item -ItemType Directory -Force $dist | Out-Null
        $env:GOOS = $os
        $suffix = if ($os -eq 'windows') { '.exe' } else { '' }
        $binary = Join-Path $dist "nacht-$os-amd64$suffix"
        $linkFlags = "-X main.version=$buildVersion"
        if ($os -eq 'windows') {
            # Go's action ID varies between checkouts even with identical payloads.
            $linkFlags += ' -buildid='
        }
        & $Go build -trimpath -buildvcs=false -mod=vendor -ldflags $linkFlags -o $binary ./cmd/nacht
        if ($LASTEXITCODE -ne 0) { throw "Go build failed for $os" }
        Write-Output (Resolve-Path -LiteralPath $binary).Path
    }
}
finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $previous
    Pop-Location
}
