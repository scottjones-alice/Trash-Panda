# Run from a clean source checkout with -Build, or from the extracted Windows package.
[CmdletBinding()]
param([switch]$Build, [switch]$Interactive, [int]$Seconds=0,
      [string]$Archive, [string]$Manifest)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
if ($Archive -or $Manifest) {
    if (!$Archive -or !$Manifest) { throw 'Specify both Archive and Manifest' }
    $hash = Get-FileHash -Algorithm SHA256 -LiteralPath $Archive
    $expected = $hash.Hash + '  ' + (Split-Path -Leaf $Archive)
    if ((Get-Content -LiteralPath $Manifest) -notcontains $expected) { throw 'Archive checksum mismatch' }
    Write-Output 'Archive SHA-256 matched'
}
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    if ($env:OS -ne 'Windows_NT' -or ![Environment]::Is64BitOperatingSystem) { throw 'Use Windows x64' }
    if ($Build) {
        if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') { throw 'Expected native Windows amd64 Go toolchain' }
        $old = $env:PANDA_DESKTOP_TEST
        try {
            $env:PANDA_DESKTOP_TEST = if ($Interactive) { '1' } else { '0' }
            go vet ./...
            if ($LASTEXITCODE) { throw 'go vet failed' }
            go test -count=1 -timeout 90s -v ./...
            if ($LASTEXITCODE) { throw 'go test failed' }
        } finally { $env:PANDA_DESKTOP_TEST = $old }
        New-Item -ItemType Directory -Path dist -Force | Out-Null
        go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/TrashPanda.exe ./cmd/trashpanda
        if ($LASTEXITCODE) { throw 'GUI build failed' }
        go build -trimpath -ldflags="-s -w" -o dist/Pair.exe ./cmd/pair
        if ($LASTEXITCODE) { throw 'Pair build failed' }
        Set-Location dist
    }
    Get-FileHash -Algorithm SHA256 -LiteralPath '.\TrashPanda.exe','.\Pair.exe'
    if ($Seconds -gt 0) {
        $exe = (Resolve-Path '.\TrashPanda.exe').Path
        $app = Get-Process -Name TrashPanda -ErrorAction SilentlyContinue | Where-Object Path -eq $exe
        if (@($app).Count -ne 1 -or !$app) { throw 'Launch the matching TrashPanda.exe before sampling' }
        $out = Join-Path $env:TEMP ("Panda-" + (Get-Date -Format yyyyMMdd-HHmmss) + ".csv")
        $clock = [Diagnostics.Stopwatch]::StartNew()
        $last = $app.CPU
        $prev = 0
        while ($clock.Elapsed.TotalSeconds -lt $Seconds) {
            Start-Sleep -Seconds 5
            $app.Refresh()
            if ($app.HasExited) { throw 'Companion exited during sampling' }
            $now = $clock.Elapsed.TotalSeconds
            $cpu = $app.CPU
            [pscustomobject]@{
                TimeSeconds=[math]::Round($now,2)
                TotalCpuPercent=[math]::Round(100*($cpu-$last)/(($now-$prev)*[Environment]::ProcessorCount),3)
                WorkingSetMiB=[math]::Round($app.WorkingSet64/1MB,2)
                PrivateBytesMiB=[math]::Round($app.PrivateMemorySize64/1MB,2)
                Handles=$app.HandleCount
            } | Export-Csv -NoTypeInformation -Append -Path $out
            $last=$cpu
            $prev=$now
        }
        Write-Output $out
    }
} finally { Pop-Location }
