param(
    [string]$InstallDir = "$env:LOCALAPPDATA\FileNet",
    [switch]$KeepConfig
)

$ErrorActionPreference = "SilentlyContinue"
Stop-Process -Name filenet -Force
Unregister-ScheduledTask -TaskName "FileNet" -Confirm:$false

$startMenu = Join-Path ([Environment]::GetFolderPath("Programs")) "FileNet.lnk"
$desktop = Join-Path ([Environment]::GetFolderPath("Desktop")) "FileNet.lnk"

Remove-Item -Force $startMenu
Remove-Item -Force $desktop

if ($KeepConfig) {
    Get-ChildItem $InstallDir -Exclude "config.yaml" | Remove-Item -Recurse -Force
    Write-Host "Removed FileNet except config: $InstallDir\config.yaml"
} else {
    Remove-Item -Recurse -Force $InstallDir
    Write-Host "Removed: $InstallDir"
}

Write-Host "FileNet uninstalled."
