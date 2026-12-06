# IAPro Nexus uninstaller for Windows / PowerShell Core.
# Removes Nexus-managed binaries and shortcut while preserving user data.
param(
    [string]$InstallDir = "",
    [switch]$SkipPathCleanup = $false,
    [switch]$SkipDesktopShortcut = $false
)

$ErrorActionPreference = 'Stop'
$IsWindowsOS = ($IsWindows -or ($env:OS -like "*Windows*"))

if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    if (-not $IsWindowsOS) {
        throw "Default Nexus Windows install location is available only on Windows. Pass -InstallDir for an explicit location."
    }
    $InstallDir = Join-Path $env:LOCALAPPDATA "Programs\IAPro Nexus"
}

$InstallDir = [System.IO.Path]::GetFullPath($InstallDir)

if (Test-Path $InstallDir) {
    # Remove only files Nexus installs. -InstallDir may point at a shared folder
    # (NEXUS_INSTALL_DIR=C:\tools), so a recursive delete could destroy
    # unrelated programs. The directory itself goes only when left empty.
    $NexusFiles = @("nexus.exe", "ai.exe", "nexus-desktop.exe", "nexus-hud.exe", "maestro.cmd", ".nexus-nsis", "Uninstall.exe", "nexus.ico",
                    "nexus", "ai", "nexus-desktop", "nexus-hud")
    $Running = Get-Process -Name "nexus", "ai", "nexus-desktop", "nexus-hud" -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -and $_.Path.StartsWith($InstallDir.TrimEnd('\') + '\', [StringComparison]::OrdinalIgnoreCase) }
    if ($Running) {
        $Ids = ($Running | ForEach-Object { $_.Id }) -join ', '
        throw "Nexus is still running from $InstallDir (PID $Ids). Close it (Ctrl+C in its terminal) and run the uninstaller again."
    }
    foreach ($Name in $NexusFiles) {
        $Candidate = Join-Path $InstallDir $Name
        if (Test-Path -LiteralPath $Candidate -PathType Leaf) {
            Remove-Item -LiteralPath $Candidate -Force
        }
    }
    if (-not (Get-ChildItem -LiteralPath $InstallDir -Force | Select-Object -First 1)) {
        Remove-Item -LiteralPath $InstallDir -Force
        Write-Host "Removed $InstallDir" -ForegroundColor Green
    } else {
        Write-Host "Removed Nexus files from $InstallDir (other files were left in place)." -ForegroundColor Green
    }
} else {
    Write-Host "Nexus install directory already absent: $InstallDir" -ForegroundColor Gray
}

if (-not $SkipDesktopShortcut -and $IsWindowsOS) {
    $DesktopDir = [Environment]::GetFolderPath('Desktop')
    if (-not [string]::IsNullOrWhiteSpace($DesktopDir)) {
        $Shortcut = Join-Path $DesktopDir "IAPro Nexus.lnk"
        if (Test-Path $Shortcut) {
            Remove-Item -Path $Shortcut -Force
            Write-Host "Removed $Shortcut" -ForegroundColor Green
        }
    }
    $StartMenuDir = Join-Path ([Environment]::GetFolderPath('Programs')) "IAPro Nexus"
    $StartMenuShortcut = Join-Path $StartMenuDir "IAPro Nexus.lnk"
    if (Test-Path -LiteralPath $StartMenuShortcut) {
        Remove-Item -LiteralPath $StartMenuShortcut -Force
        Write-Host "Removed $StartMenuShortcut" -ForegroundColor Green
    }
    if ((Test-Path -LiteralPath $StartMenuDir) -and -not (Get-ChildItem -LiteralPath $StartMenuDir -Force | Select-Object -First 1)) {
        Remove-Item -LiteralPath $StartMenuDir -Force
    }
}

if (-not $SkipPathCleanup -and $IsWindowsOS) {
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($null -ne $UserPath) {
        $Entries = @(
            $UserPath -split ';' |
                Where-Object {
                    -not [string]::IsNullOrWhiteSpace($_) -and
                    -not [string]::Equals(
                        [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\'),
                        $InstallDir.TrimEnd('\'),
                        [StringComparison]::OrdinalIgnoreCase
                    )
                }
        )
        $NewPath = ($Entries -join ';')
        if ($NewPath -ne $UserPath) {
            [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
            Write-Host "Removed Nexus install directory from user PATH." -ForegroundColor Green
        }
    }
}

Write-Host "IAPro Nexus uninstall complete." -ForegroundColor Green
Write-Host "Profiles and project data were preserved." -ForegroundColor Gray
