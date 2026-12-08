# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $Baseline,
    [string] $Candidate,
    [ValidateRange(1, 200)] [int] $Samples = 30,
    [string[]] $Scenarios = @('startup', 'quick', 'full', 'security', 'providers', 'host'),
    [switch] $Evidence,
    [switch] $ProcessMetrics
)

$ErrorActionPreference = 'Stop'
if ($Evidence -and !$Candidate) { throw 'Evidence mode requires a candidate.' }
$binaries = [ordered] @{ baseline = (Get-Item -LiteralPath $Baseline).FullName }
if ($Candidate) { $binaries.candidate = (Get-Item -LiteralPath $Candidate).FullName }
$commands = @{
    startup = @('reports', 'list', '--json')
    quick = @('scan', 'quick', '--json')
    full = @('scan', 'full', '--json')
    security = @('scan', 'security', '--json')
    network = @('scan', 'network', '--json')
    'startup-scan' = @('scan', 'startup', '--json')
    performance = @('scan', 'performance', '--duration', '1s', '--json')
    custom = @('scan', 'custom', '--checks', 'system.host,storage.volumes', '--json')
    providers = @('scan', 'custom', '--checks', 'system.providers', '--json')
    host = @('scan', 'custom', '--checks', 'system.host', '--json')
}
foreach ($key in $Scenarios) {
    if (!$commands.ContainsKey($key)) { throw "Unknown benchmark scenario $key" }
}
$parent = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
$workspace = Join-Path $parent ('nacht-wave01-' + [Guid]::NewGuid().ToString('N'))
$devices = Get-CimInstance Win32_OperatingSystem -Property BuildNumber, Version, FreePhysicalMemory
$meta = [ordered] @{
    windows_build = $devices.BuildNumber
    windows_version = $devices.Version
    architecture = [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
    logical_processors = [Environment]::ProcessorCount
    available_memory_mib = [math]::Round($devices.FreePhysicalMemory / 1024)
    elevated = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
    binaries = @{}
}
foreach ($label in $binaries.Keys) {
    $meta.binaries[$label] = @{
        application = ((& $binaries[$label] --version) -join ' ')
        sha256 = (Get-FileHash -LiteralPath $binaries[$label]).Hash
    }
}
$oldLocalAppData = $env:LOCALAPPDATA
$oldAppData = $env:APPDATA
$series = [ordered] @{}
$coverage = [ordered] @{}
function Add-Sample($label, $temperature, $scenario, $base) {
    $env:LOCALAPPDATA = $base
    $env:APPDATA = $base
    $scanArgs = $commands[$scenario]
    if ($Evidence -and $label -eq 'candidate' -and $scenario -ne 'startup') {
        $scanArgs += @('--schema', 'evidence-v1')
    }
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $resource = @{}
    if ($ProcessMetrics) {
        $info = [Diagnostics.ProcessStartInfo]::new($binaries[$label])
        $info.UseShellExecute = $false
        $info.RedirectStandardOutput = $true
        $info.RedirectStandardError = $true
        foreach ($arg in $scanArgs) { $info.ArgumentList.Add($arg) }
        $child = [Diagnostics.Process]::Start($info)
        try {
            $stdout = $child.StandardOutput.ReadToEndAsync()
            $stderr = $child.StandardError.ReadToEndAsync()
            $peak = 0L
            while (!$child.WaitForExit(20)) {
                $child.Refresh()
                try { $peak = [math]::Max($peak, $child.PeakWorkingSet64) } catch [InvalidOperationException] {}
            }
            $output = $stdout.GetAwaiter().GetResult()
            $null = $stderr.GetAwaiter().GetResult()
            $code = $child.ExitCode
            $clock.Stop()
            try { $resource.cpu_ms = $child.TotalProcessorTime.TotalMilliseconds } catch [InvalidOperationException] {}
            try { $peak = [math]::Max($peak, $child.PeakWorkingSet64) } catch [InvalidOperationException] {}
            if ($peak -gt 0) { $resource.peak_working_set_mib = $peak / 1MB }
        } finally {
            $child.Dispose()
        }
    } else {
        $output = & $binaries[$label] @scanArgs 2>$null
        $code = $LASTEXITCODE
        $clock.Stop()
    }
    $doc = ($output -join "`n") | ConvertFrom-Json
    if ($null -ne $doc.schema) { $doc = $doc.record }
    if ($code -notin @(0, 6, 7) -or ($scenario -ne 'startup' -and !$doc.id)) {
        throw "$label $scenario exited $code with no valid result"
    }
    $times = @{ wall = $clock.Elapsed.TotalMilliseconds }
    foreach ($metric in $resource.Keys) { $times[$metric] = $resource[$metric] }
    if ($scenario -ne 'startup') {
        $times.scan = ([datetime]$doc.completed_at - [datetime]$doc.started_at).TotalMilliseconds
        foreach ($check in $doc.checks) { $times[$check.check_id] = [double]$check.duration_ms }
        $ck = "$label/$temperature/$scenario"
        if (!$coverage.Contains($ck)) {
            $statuses = [ordered] @{}
            $providers = @()
            $capabilities = @()
            foreach ($check in $doc.checks) {
                $statuses[$check.check_id] = @{ status = $check.status; data_present = ($null -ne $check.data) }
                if ($check.check_id -eq 'system.providers') {
                    $providers = @($check.data.providers | ForEach-Object {
                        @{ id = $_.id; health = $_.health; discovery = $_.discovery_status; timeouts = $_.timeout_count }
                    })
                    $capabilities = @($check.data.capabilities | ForEach-Object {
                        @{ id = $_.id; status = $_.status; selected = $_.selected_provider }
                    })
                }
            }
            $coverage[$ck] = @{ exit = $code; status = $doc.status; checks = $statuses; providers = $providers; capabilities = $capabilities }
        }
    }
    foreach ($metric in $times.Keys) {
        $key = "$label/$temperature/$scenario/$metric"
        if (!$series.Contains($key)) { $series[$key] = [Collections.Generic.List[double]]::new() }
        $series[$key].Add($times[$metric])
    }
}
try {
    [IO.Directory]::CreateDirectory($workspace) | Out-Null
    foreach ($scenario in $Scenarios) {
        for ($i = 0; $i -lt $Samples; $i++) {
            $labels = @($binaries.Keys)
            if ($i % 2 -eq 1) { [array]::Reverse($labels) }
            foreach ($label in $labels) {
                Add-Sample $label cold $scenario (Join-Path $workspace "$label-$scenario-$i")
                Add-Sample $label warm $scenario (Join-Path $workspace "$label-$scenario-$i")
            }
        }
    }
    $stats = [ordered] @{}
    foreach ($key in ($series.Keys | Sort-Object)) {
        $values = @($series[$key] | Sort-Object)
        $n = $values.Count
        $median = ($values[[int][math]::Floor(($n-1)/2)] + $values[[int][math]::Floor($n/2)]) / 2
        $stats[$key] = @{ n = $n; min_ms = [math]::Round($values[0], 2); median_ms = [math]::Round($median, 2)
            p95_ms = [math]::Round($values[[int][math]::Ceiling($n*0.95)-1], 2); max_ms = [math]::Round($values[$n-1], 2) }
    }
    [ordered] @{ environment = $meta; measurements = $stats; first_sample_coverage = $coverage } |
        ConvertTo-Json -Depth 12
}
finally {
    $env:LOCALAPPDATA = $oldLocalAppData
    $env:APPDATA = $oldAppData
    if ([IO.Path]::GetFullPath($workspace).StartsWith($parent, [StringComparison]::OrdinalIgnoreCase) -and
        (Split-Path -Leaf $workspace) -match '^nacht-wave01-[0-9a-f]{32}$') {
        Remove-Item -LiteralPath $workspace -Recurse -Force
    }
}
