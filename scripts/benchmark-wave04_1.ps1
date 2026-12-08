# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $Wave03,
    [Parameter(Mandatory)] [string] $Wave04,
    [Parameter(Mandatory)] [string] $Candidate,
    [Parameter(Mandatory)] [string] $Output,
    [ValidateRange(1, 200)] [int] $QuickSamples = 30,
    [ValidateRange(1, 30)] [int] $ProfileSamples = 5,
    [ValidateRange(1, 30)] [int] $IntelligenceSamples = 6
)

$ErrorActionPreference = 'Stop'
$paths = [ordered] @{
    wave03 = (Get-Item -LiteralPath $Wave03).FullName
    wave04 = (Get-Item -LiteralPath $Wave04).FullName
    candidate = (Get-Item -LiteralPath $Candidate).FullName
}
$root = Join-Path $PWD ('.tools/wave04_1-paired-' + [Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($root) | Out-Null
$outputPath = [IO.Path]::GetFullPath($Output, $PWD.Path)
$samples = [Collections.Generic.List[object]]::new()

function Measure-Run($Binary, $Mode, $Profile, $Phase, $Pair, $StatePath, $Arguments) {
    $info = [Diagnostics.ProcessStartInfo]::new($paths[$Binary])
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $info.Environment['APPDATA'] = $StatePath
    $info.Environment['LOCALAPPDATA'] = $StatePath
    foreach ($arg in $Arguments) { $info.ArgumentList.Add($arg) }
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $proc = [Diagnostics.Process]::Start($info)
    try {
        $stdout = $proc.StandardOutput.ReadToEndAsync()
        $stderr = $proc.StandardError.ReadToEndAsync()
        $peakRSS = 0L
        $peakHandles = 0
        while (!$proc.WaitForExit(20)) {
            $proc.Refresh()
            try {
                $peakRSS = [Math]::Max($peakRSS, $proc.PeakWorkingSet64)
                $peakHandles = [Math]::Max($peakHandles, $proc.HandleCount)
            } catch [InvalidOperationException] {}
            if ($clock.Elapsed.TotalSeconds -gt 75) {
                $proc.Kill()
                throw "$Binary $Mode $Profile exceeded benchmark timeout"
            }
        }
        $raw = $stdout.GetAwaiter().GetResult()
        $err = $stderr.GetAwaiter().GetResult()
        $clock.Stop()
        try { $peakRSS = [Math]::Max($peakRSS, $proc.PeakWorkingSet64) } catch [InvalidOperationException] {}
        if ($proc.ExitCode -notin @(0, 6, 7)) { throw "$Binary $Mode $Profile exited $($proc.ExitCode). $err" }
        $doc = ConvertFrom-Json -InputObject $raw
        $record = if ($Mode -eq 'evidence') { $doc.record } else { $doc }
        if (($Mode -eq 'evidence' -and ($doc.schema -ne 'nacht.evidence.v1' -or $record.profile -ne $Profile)) -or
            ($Mode -eq 'intelligence' -and $doc.schema -ne 'nacht.intelligence.v1') -or
            ($Mode -eq 'legacy' -and $record.profile -ne $Profile)) {
            throw "$Binary $Mode $Profile returned unexpected JSON"
        }
        $samples.Add([ordered] @{
            binary = $Binary
            mode = $Mode
            profile = $Profile
            phase = $Phase
            pair = $Pair
            exit_code = $proc.ExitCode
            status = if ($Mode -eq 'intelligence') { $doc.scan_status } else { $record.status }
            checks = @($record.checks.check_id | Where-Object { $_ })
            wall_ms = $clock.Elapsed.TotalMilliseconds
            cpu_ms = $proc.TotalProcessorTime.TotalMilliseconds
            peak_mib = $peakRSS / 1MB
            sampled_peak_handles = $peakHandles
            metrics = $doc.metrics
        })
    } finally { $proc.Dispose() }
}

function Save-Samples {
    $data = [ordered] @{
        state_root = $root
        windows_build = [Environment]::OSVersion.Version.ToString()
        binaries = $paths
        samples = $samples
    }
    [IO.File]::WriteAllText($outputPath, (ConvertTo-Json -InputObject $data -Depth 10), [Text.UTF8Encoding]::new($false))
}

foreach ($scenario in @(
    @{mode = 'legacy'; profile = 'quick'; pairs = $QuickSamples },
    @{mode = 'evidence'; profile = 'quick'; pairs = $QuickSamples },
    @{mode = 'evidence'; profile = 'full'; pairs = $ProfileSamples },
    @{mode = 'evidence'; profile = 'performance'; pairs = $ProfileSamples },
    @{mode = 'evidence'; profile = 'security'; pairs = $ProfileSamples },
    @{mode = 'evidence'; profile = 'network'; pairs = $ProfileSamples },
    @{mode = 'evidence'; profile = 'startup'; pairs = $ProfileSamples },
    @{mode = 'evidence'; profile = 'custom'; pairs = $ProfileSamples }
)) {
    $profile = $scenario.profile
    $mode = $scenario.mode
    $argsList = @('scan', $profile, '--json')
    if ($mode -eq 'evidence') { $argsList += @('--schema', 'evidence-v1') }
    if ($profile -eq 'performance') { $argsList += @('--duration', '1s') }
    if ($profile -eq 'custom') { $argsList += @('--checks', 'system.host,storage.volumes') }
    for ($i = 0; $i -lt $scenario.pairs; $i++) {
        $labels = switch ($i % 6) {
            0 { 'wave03', 'wave04', 'candidate' }
            1 { 'candidate', 'wave04', 'wave03' }
            2 { 'wave04', 'candidate', 'wave03' }
            3 { 'wave03', 'candidate', 'wave04' }
            4 { 'candidate', 'wave03', 'wave04' }
            5 { 'wave04', 'wave03', 'candidate' }
        }
        foreach ($label in $labels) {
            $dir = Join-Path $root "$mode-$profile-$i-$label"
            Measure-Run $label $mode $profile 'fresh' $i $dir $argsList
            if ($profile -eq 'quick') { Measure-Run $label $mode $profile 'warm' $i $dir $argsList }
        }
    }
    Save-Samples
    Write-Output "Measured $mode $profile"
}
for ($i = 0; $i -le $IntelligenceSamples; $i++) {
    $labels = if ($i % 2 -eq 0) { 'wave04', 'candidate' } else { 'candidate', 'wave04' }
    foreach ($label in $labels) {
        $phase = if ($i -eq 0) { 'warmup' } else { 'warm' }
        $dir = Join-Path $root "intelligence-$label"
        Measure-Run $label 'intelligence' 'intelligence' $phase $i $dir @('intelligence', 'run', '--duration', '3s', '--learn', '--json')
    }
    Save-Samples
}
Write-Output 'Measured Intelligence'
