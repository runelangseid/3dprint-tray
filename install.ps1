# Installerer Heat Button i Programfiler og legger den i oppstart.
# Krever administrator for selve kopieringen. Appen starter uten administrator.
param(
    [switch]$Uninstall,
    [switch]$InstallFiles,
    [switch]$RemoveFiles,
    [string]$SourceExe,
    [string]$InstallDir
)

$ErrorActionPreference = "Stop"

function Test-Admin {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($identity)
    return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Get-InstallDir {
    $base = $env:ProgramW6432
    if (-not $base) {
        $base = $env:ProgramFiles
    }
    return Join-Path $base "Heat Button"
}

function Stop-HeatButton {
    $procs = Get-Process -Name "preheat" -ErrorAction SilentlyContinue
    if (-not $procs) {
        return
    }
    $procs | Stop-Process -Force
    $procs | Wait-Process -Timeout 5 -ErrorAction SilentlyContinue
}

function Invoke-Elevated {
    param([string]$Arguments)
    $proc = Start-Process -FilePath "powershell.exe" -Verb RunAs -Wait -PassThru -ArgumentList $Arguments
    if (-not $proc -or $proc.ExitCode -ne 0) {
        throw "Handlingen ble avbrutt."
    }
}

if (-not $InstallDir) {
    $InstallDir = Get-InstallDir
}
$destExe = Join-Path $InstallDir "preheat.exe"

if ($InstallFiles) {
    if (-not (Test-Admin)) {
        throw "Kopiering til Programfiler krever administrator."
    }
    if (-not $SourceExe -or -not (Test-Path -LiteralPath $SourceExe)) {
        throw "Fant ikke $SourceExe"
    }
    Stop-HeatButton
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Copy-Item -LiteralPath $SourceExe -Destination $destExe -Force
    exit 0
}

if ($RemoveFiles) {
    if (-not (Test-Admin)) {
        throw "Sletting i Programfiler krever administrator."
    }
    Stop-HeatButton
    if (Test-Path -LiteralPath $InstallDir) {
        Remove-Item -LiteralPath $InstallDir -Recurse -Force
    }
    exit 0
}

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$startup = Join-Path ([Environment]::GetFolderPath("Startup")) "Heat Button.lnk"
$programs = Join-Path ([Environment]::GetFolderPath("Programs")) "Heat Button.lnk"
$configDir = Join-Path $env:APPDATA "Heat Button"

try {
    if ($Uninstall) {
        foreach ($link in @($startup, $programs)) {
            if (Test-Path -LiteralPath $link) {
                Remove-Item -LiteralPath $link -Force
            }
        }
        if (Test-Admin) {
            Stop-HeatButton
            if (Test-Path -LiteralPath $InstallDir) {
                Remove-Item -LiteralPath $InstallDir -Recurse -Force
            }
        } else {
            $arg = "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`" -RemoveFiles -InstallDir `"$InstallDir`""
            Invoke-Elevated $arg
        }
        Write-Host "Heat Button er avinstallert."
        Write-Host "Innstillingene ligger igjen i $configDir"
        exit 0
    }

    $built = Join-Path $root "preheat.exe"
    Push-Location $root
    try {
        & go build -ldflags "-s -w -H windowsgui" -o $built ./cmd/preheat
        if ($LASTEXITCODE -ne 0) {
            throw "Bygget feilet."
        }
    } finally {
        Pop-Location
    }

    if (Test-Admin) {
        Stop-HeatButton
        New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
        Copy-Item -LiteralPath $built -Destination $destExe -Force
    } else {
        $arg = "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`" -InstallFiles -SourceExe `"$built`" -InstallDir `"$InstallDir`""
        Invoke-Elevated $arg
    }

    New-Item -ItemType Directory -Force -Path $configDir | Out-Null
    $settingsDst = Join-Path $configDir "settings.ini"
    $settingsSrc = Join-Path $root "settings.ini"
    if (Test-Path -LiteralPath $settingsSrc) {
        Copy-Item -LiteralPath $settingsSrc -Destination $settingsDst -Force
    } elseif (-not (Test-Path -LiteralPath $settingsDst)) {
        Copy-Item -LiteralPath (Join-Path $root "settings.example.ini") -Destination $settingsDst
        Write-Host "Kopierte eksempeloppsett. Fyll inn passord i $settingsDst"
    }

    $shell = New-Object -ComObject WScript.Shell
    foreach ($link in @($startup, $programs)) {
        $shortcut = $shell.CreateShortcut($link)
        $shortcut.TargetPath = $destExe
        $shortcut.WorkingDirectory = $InstallDir
        $shortcut.Description = "Heat Button"
        $shortcut.Save()
    }

    Start-Process -FilePath $destExe -WorkingDirectory $InstallDir
    Write-Host "Installert: $destExe"
    Write-Host "Oppstart: $startup"
    Write-Host "Innstillinger: $settingsDst"
} catch {
    Write-Host "Feil: $($_.Exception.Message)"
    exit 1
} finally {
    Read-Host "Trykk Enter for å lukke"
}
