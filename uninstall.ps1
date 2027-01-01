# IAPro Nexus uninstaller for Windows / PowerShell Core.
# Removes Nexus-managed binaries and shortcut while preserving user data.
param(
    [string]$InstallDir = "",
    [switch]$SkipPathCleanup = $false,
    [switch]$SkipDesktopShortcut = $false
)

$ErrorActionPreference = 'Stop'
$IsWindowsOS = if (Test-Path Variable:IsWindows) { [bool]$IsWindows } else { ($env:OS -like "*Windows*") }

function Remove-NexusWebShortcut {
    param([string]$LinkPath, [string]$TargetPath, $Shell, [bool]$Registered = $false)
    if (-not $Registered -or -not (Test-Path -LiteralPath $LinkPath -PathType Leaf)) { return $false }
    $Entry = Get-Item -LiteralPath $LinkPath -Force
    if (($Entry.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) { return $false }
    $Link = $Shell.CreateShortcut($LinkPath)
    if (-not [string]::Equals($Link.Description, "IAPro Nexus Web Workspace", [StringComparison]::Ordinal) -or
        -not [string]::Equals($Link.Arguments, "web", [StringComparison]::Ordinal) -or
        -not [string]::Equals($Link.TargetPath, $TargetPath, [StringComparison]::OrdinalIgnoreCase)) {
        return $false
    }
    Remove-Item -LiteralPath $LinkPath -Force
    return $true
}

if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    if (-not $IsWindowsOS) {
        throw "Default Nexus Windows install location is available only on Windows. Pass -InstallDir for an explicit location."
    }
    $InstallDir = Join-Path $env:LOCALAPPDATA "Programs\IAPro Nexus"
}

$InstallDir = [System.IO.Path]::GetFullPath($InstallDir)
$VolumeRoot = [System.IO.Path]::GetPathRoot($InstallDir)
if ([string]::Equals(
    $InstallDir.TrimEnd('\'), $VolumeRoot.TrimEnd('\'),
    [StringComparison]::OrdinalIgnoreCase
)) {
    throw "Refusing to uninstall from a volume root: $InstallDir"
}

$InstallDir = $InstallDir.TrimEnd([char]92, [char]47)

# Never remove an arbitrary tree. The PowerShell installer writes a marker;
# NSIS installations already carry .nexus-nsis. Pre-marker installs are accepted
# only in the canonical per-user Nexus installation directory.
$CanonicalDir = if ($IsWindowsOS) {
    [System.IO.Path]::GetFullPath((Join-Path $env:LOCALAPPDATA "Programs\\IAPro Nexus"))
} else { "" }
$IsCanonicalDir = $IsWindowsOS -and [string]::Equals(
    $InstallDir.TrimEnd('\\'), $CanonicalDir.TrimEnd('\\'),
    [StringComparison]::OrdinalIgnoreCase
)
$NexusMarkerPath = Join-Path $InstallDir ".nexus-managed"
$NSISMarkerPath = Join-Path $InstallDir ".nexus-nsis"
$MarkerInfo = Get-Item -LiteralPath $NexusMarkerPath -Force -ErrorAction SilentlyContinue
$HasNexusMarker = ($null -ne $MarkerInfo) -and (-not $MarkerInfo.PSIsContainer) -and
    (($MarkerInfo.Attributes -band [IO.FileAttributes]::ReparsePoint) -eq 0) -and
    ((Get-Content -LiteralPath $NexusMarkerPath -TotalCount 1) -eq "IAPro Nexus managed installation")
if (Test-Path -LiteralPath $NSISMarkerPath) {
    throw "Use the native Nexus uninstaller from Windows Installed Apps. PowerShell will not modify a native installation."
}
$LegacyDefaultInstall = $IsCanonicalDir -and (Test-Path -LiteralPath (Join-Path $InstallDir "nexus.exe") -PathType Leaf)
$OwnedFile = Join-Path $InstallDir ".nexus-owned-files.json"
$Ownership = $null
if (Test-Path -LiteralPath $OwnedFile) {
    $Item = Get-Item -LiteralPath $OwnedFile -Force
    if ($Item.PSIsContainer -or (($Item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) -or $Item.Length -gt 32768) {
        throw "Invalid Nexus ownership record. No files were removed."
    }
    $Ownership = Get-Content -LiteralPath $OwnedFile -Raw | ConvertFrom-Json
    if ($Ownership.schema -ne 1 -or -not [string]::Equals([string]$Ownership.directory, $InstallDir, [StringComparison]::OrdinalIgnoreCase)) {
        throw "Nexus ownership record belongs to another installation."
    }
}
$InstallRecognized = ($HasNexusMarker -and $null -ne $Ownership) -or
    ($IsCanonicalDir -and ($HasNexusMarker -or $LegacyDefaultInstall))

if (Test-Path -LiteralPath $InstallDir -PathType Container) {
    $DirectoryInfo = Get-Item -LiteralPath $InstallDir -Force
    if (($DirectoryInfo.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw "Refusing uninstall from a linked/reparse-point installation directory: $InstallDir"
    }
    if (-not $InstallRecognized) {
        throw "Refusing to delete an unrecognized directory: $InstallDir. Run the original uninstaller or reinstall Nexus into this location before uninstalling."
    }
    # Without this the logon task would keep trying to start a removed program.
    if ($IsWindowsOS -and (Get-Command Get-ScheduledTask -ErrorAction SilentlyContinue)) {
        $Task = Get-ScheduledTask -TaskName "IAProNexusWeb" -ErrorAction SilentlyContinue
        $NexusExe = Join-Path $InstallDir "nexus.exe"
        $IsOurs = $null -ne $Task -and @($Task.Actions | Where-Object {
            ("$($_.Execute) $($_.Arguments)").IndexOf($NexusExe, [StringComparison]::OrdinalIgnoreCase) -ge 0
        }).Count -gt 0
        if ($IsOurs) {
            Stop-ScheduledTask -InputObject $Task -ErrorAction SilentlyContinue
            Unregister-ScheduledTask -InputObject $Task -Confirm:$false -ErrorAction SilentlyContinue
            Write-Host "Removed the Nexus background task" -ForegroundColor Green
        }
    }
    $KnownNames = @("nexus.exe", "ai.exe", "nexus-desktop.exe", "nexus-hud.exe", "maestro.cmd")
    if ($null -ne $Ownership) {
        # Validate the list before deleting anything. A matching directory
        # marker alone does not prove a generic filename belongs to Nexus.
        $Seen = @{}
        foreach ($Entry in @($Ownership.files)) {
            if ($null -eq $Entry -or [string]$Entry.name -notin $KnownNames -or $Seen.ContainsKey($Entry.name) -or
                    [string]$Entry.sha256 -notmatch '^[a-fA-F0-9]{64}$') {
                throw "Invalid Nexus ownership file list. No files were removed."
            }
            $Seen[$Entry.name] = $true
        }
        foreach ($Entry in @($Ownership.files)) {
            $ManagedFile = Join-Path $InstallDir $Entry.name
            if (-not (Test-Path -LiteralPath $ManagedFile -PathType Leaf)) { continue }
            $Item = Get-Item -LiteralPath $ManagedFile -Force
            if (($Item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0 -or
                    (Get-FileHash -LiteralPath $ManagedFile -Algorithm SHA256).Hash -ine $Entry.sha256) {
                Write-Warning "Preserved a changed or linked file: $($Entry.name)."
                continue
            }
            Remove-Item -LiteralPath $ManagedFile -Force
        }
        Remove-Item -LiteralPath $OwnedFile -Force
    } else {
        # Legacy records authorize only the dedicated default directory.
        foreach ($name in $KnownNames) {
            $ManagedFile = Join-Path $InstallDir $name
            if (-not (Test-Path -LiteralPath $ManagedFile -PathType Leaf)) { continue }
            $Item = Get-Item -LiteralPath $ManagedFile -Force
            if (($Item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) {
                throw "Refusing to delete a linked Nexus file: $ManagedFile"
            }
            Remove-Item -LiteralPath $ManagedFile -Force
        }
    }
    if ($HasNexusMarker) { Remove-Item -LiteralPath $NexusMarkerPath -Force }
    if (-not @(Get-ChildItem -LiteralPath $InstallDir -Force).Count) {
        Remove-Item -LiteralPath $InstallDir
        Write-Host "Removed empty Nexus installation directory $InstallDir" -ForegroundColor Green
    } else {
        Write-Host "Preserved remaining non-Nexus files in $InstallDir" -ForegroundColor Yellow
    }
} else {
    Write-Host "Nexus install directory already absent: $InstallDir" -ForegroundColor Gray
}

if (-not $SkipDesktopShortcut -and $IsWindowsOS) {
    $DesktopDir = [Environment]::GetFolderPath('Desktop')
    if (-not [string]::IsNullOrWhiteSpace($DesktopDir)) {
        $Shortcut = Join-Path $DesktopDir "IAPro Nexus.lnk"
        if ($InstallRecognized -and (Test-Path -LiteralPath $Shortcut -PathType Leaf)) {
            $Shell = New-Object -ComObject WScript.Shell
            $LinkTarget = $Shell.CreateShortcut($Shortcut).TargetPath
            $ExpectedTarget = Join-Path $InstallDir "nexus-desktop.exe"
            if (-not [string]::IsNullOrWhiteSpace($LinkTarget) -and
                [string]::Equals([System.IO.Path]::GetFullPath($LinkTarget), $ExpectedTarget, [StringComparison]::OrdinalIgnoreCase)) {
                Remove-Item -LiteralPath $Shortcut -Force
                Write-Host "Removed Nexus shortcut $Shortcut" -ForegroundColor Green
            }
        }
    }
}

function Get-NexusPathWithoutOwnedEntry {
    param([AllowEmptyString()][string]$UserPath, [string]$OwnedEntry)
    if ([string]::IsNullOrEmpty($OwnedEntry)) { return $UserPath }
    $Entries = $UserPath.Split([char[]]@(';'), [StringSplitOptions]::None)
    $Kept = @()
    $Removed = $false
    foreach ($Entry in $Entries) {
        if (-not $Removed -and $Entry -ceq $OwnedEntry) {
            $Removed = $true
        } else {
            $Kept += $Entry
        }
    }
    return ($Kept -join ';')
}

if (-not $SkipDesktopShortcut -and $IsWindowsOS -and $InstallRecognized) {
    try {
        $WebShell = New-Object -ComObject WScript.Shell
        $WebTarget = Join-Path $InstallDir "nexus.exe"
        foreach ($Folder in @('Desktop', 'Programs')) {
            $ShortcutFolder = [Environment]::GetFolderPath($Folder)
            if ([string]::IsNullOrWhiteSpace($ShortcutFolder)) { continue }
            $WebLinkPath = Join-Path $ShortcutFolder "IAPro Nexus Web.lnk"
            if (Remove-NexusWebShortcut -LinkPath $WebLinkPath -TargetPath $WebTarget -Shell $WebShell -Registered (@($Ownership.webShortcuts) -ccontains $WebLinkPath)) {
                Write-Host "Removed Nexus Web shortcut $WebLinkPath" -ForegroundColor Green
            }
        }
    } catch {
        Write-Host "WARNING: could not inspect a Web shortcut; left in place." -ForegroundColor Yellow
    }
}

if (-not $SkipPathCleanup -and $IsWindowsOS -and $InstallRecognized -and
        $null -ne $Ownership -and $Ownership.pathEntryAdded -ceq $InstallDir -and
        -not (Test-Path -LiteralPath $InstallDir -PathType Container)) {
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($null -ne $UserPath) {
        $NewPath = Get-NexusPathWithoutOwnedEntry -UserPath $UserPath -OwnedEntry $Ownership.pathEntryAdded
        if ($NewPath -ne $UserPath) {
            [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
            Write-Host "Removed Nexus install directory from user PATH." -ForegroundColor Green
        }
    }
}

Write-Host "IAPro Nexus uninstall complete." -ForegroundColor Green
Write-Host "Profiles and project data were preserved." -ForegroundColor Gray
