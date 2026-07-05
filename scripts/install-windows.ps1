param(
    [string]$InstallDir = "$env:LOCALAPPDATA\FileNet",
    [string]$ConfigPath = "$env:LOCALAPPDATA\FileNet\config.yaml",
    [switch]$DesktopShortcut,
    [switch]$NoAutostart
)

$ErrorActionPreference = "Stop"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

$exeSource = Join-Path $Root "dist\filenet.exe"
if (-not (Test-Path $exeSource)) {
    Write-Host "Building FileNet..."
    Push-Location $Root
    go build -o dist/filenet.exe ./cmd/network-drive
    Pop-Location
}

Push-Location $Root
go run ./scripts/export-icons.go
Pop-Location

$exeDest = Join-Path $InstallDir "filenet.exe"
$iconIco = Join-Path $InstallDir "filenet.ico"
$iconPng = Join-Path $InstallDir "filenet.png"

Copy-Item -Force $exeSource $exeDest
Copy-Item -Force (Join-Path $Root "assets\filenet.ico") $iconIco
Copy-Item -Force (Join-Path $Root "assets\filenet.png") $iconPng

if (-not (Test-Path $ConfigPath)) {
    Copy-Item -Force (Join-Path $Root "configs\config.example.yaml") $ConfigPath
    Write-Host "Created $ConfigPath - edit peer_host and shared_secret."
}

function New-FileNetShortcut {
    param([string]$ShortcutPath)

    $wsh = New-Object -ComObject WScript.Shell
    $lnk = $wsh.CreateShortcut($ShortcutPath)
    $lnk.TargetPath = $exeDest
    $lnk.Arguments = '-config "' + $ConfigPath + '"'
    $lnk.WorkingDirectory = $InstallDir
    $lnk.IconLocation = ($iconIco + ",0")
    $lnk.Description = "FileNet cross-device file transfer"
    $lnk.Save()
}

$startMenu = [Environment]::GetFolderPath("Programs")
$startShortcut = Join-Path $startMenu "FileNet.lnk"
New-FileNetShortcut -ShortcutPath $startShortcut
Write-Host "Start Menu shortcut: $startShortcut"

if ($DesktopShortcut.IsPresent) {
    $desktopFolder = [Environment]::GetFolderPath("Desktop")
    $desktopLnk = Join-Path $desktopFolder "FileNet.lnk"
    New-FileNetShortcut -ShortcutPath $desktopLnk
    Write-Host "Desktop shortcut: $desktopLnk"
}

if (-not $NoAutostart) {
    try {
        $action = New-ScheduledTaskAction -Execute $exeDest -Argument ('-config "' + $ConfigPath + '"')
        $trigger = New-ScheduledTaskTrigger -AtLogOn
        $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
        Register-ScheduledTask -TaskName "FileNet" -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
        Write-Host "Auto-start enabled at logon (Task Scheduler: FileNet)."
    } catch {
        Write-Host "Warning: could not register auto-start task: $_"
        Write-Host "Launch FileNet manually from the Start Menu shortcut."
    }
} else {
    Write-Host "Skipped auto-start. Launch FileNet from the Start Menu shortcut."
}

Write-Host ""
Write-Host "FileNet installed. Search FileNet in Start Menu to launch or pin to taskbar."
Write-Host "Config: $ConfigPath"
