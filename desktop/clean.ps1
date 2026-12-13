[CmdletBinding(SupportsShouldProcess)]
param([switch] $Apply)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

# Only individual generated files are eligible. Keep the release, backups,
# settings and readings even when they share a folder with a test binary.
function Get-HeliosArtifacts {
    foreach ($folder in 'desktop', 'dist') {
        $path = Join-Path $root $folder
        if (-not (Test-Path -LiteralPath $path -PathType Container)) { continue }
        $directory = Get-Item -LiteralPath $path -Force
        if ($directory.Attributes -band [IO.FileAttributes]::ReparsePoint) {
            throw "Linked directory: $path"
        }
        foreach ($item in Get-ChildItem -LiteralPath $path -Force) {
            if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { continue }
            if ($folder -eq 'dist' -and $item.PSIsContainer -and $item.Name -match '^tray-smoke-[a-f0-9]{32}$') {
                Get-ChildItem -LiteralPath $item.FullName -File -Filter 'helios.exe' |
                    Where-Object { $_.Name -eq 'helios.exe' -and -not ($_.Attributes -band [IO.FileAttributes]::ReparsePoint) }
            } elseif (-not $item.PSIsContainer) {
                if (($folder -eq 'desktop' -and $item.Name -match '^helios_windows_(amd64|arm64)\.syso$') -or
                    ($folder -eq 'dist' -and $item.Name -in 'helios-evangelion.exe', 'helios-preferencias.exe')) {
                    $item
                }
            }
        }
    }
}

$files = @(Get-HeliosArtifacts)
if (!$files.Count) { Write-Output 'Nothing to clean.'; return }
foreach ($file in $files) {
    if (!$Apply) {
        Write-Output "Preview: $($file.FullName)"
    } elseif ($PSCmdlet.ShouldProcess($file.FullName, 'Remove generated file')) {
        Remove-Item -LiteralPath $file.FullName
        Write-Output "Removed: $($file.FullName)"
    }
}
