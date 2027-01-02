# Called by NSIS as a child process; no profiles and no persistent policy changes.
param([Parameter(Mandatory=$true)][ValidateSet('Add','Remove')][string]$Mode)
$ErrorActionPreference = 'Stop'
$dir = $env:NEXUS_PATH_INSTALL_DIR
if ([string]::IsNullOrEmpty($dir) -or $dir.Contains(';')) { exit 3 }
$registry = [Microsoft.Win32.Registry]::CurrentUser
$options = [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames
$envKey = $registry.CreateSubKey('Environment')
$appKey = $registry.CreateSubKey('Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus')
try {
    $raw = $envKey.GetValue('Path', $null, $options)
    $kind = if ($null -eq $raw) { [Microsoft.Win32.RegistryValueKind]::ExpandString } else { $envKey.GetValueKind('Path') }
    if ($kind -notin @([Microsoft.Win32.RegistryValueKind]::String,[Microsoft.Win32.RegistryValueKind]::ExpandString)) { exit 3 }
    $parts = @(([string]$raw).Split(';'))
    $matches = @($parts | Where-Object { $_.TrimEnd('\') -ieq $dir.TrimEnd('\') })
    if ($Mode -eq 'Add') {
        # Do not claim a literal or case/trailing-slash equivalent entry.
        if ($matches.Count -ne 0) { exit 0 }
        $next = if ([string]::IsNullOrEmpty($raw)) { $dir } else { $raw + ';' + $dir }
        $envKey.SetValue('Path', $next, $kind)
        $appKey.SetValue('UserPathOriginalExists', [int]($null -ne $raw), [Microsoft.Win32.RegistryValueKind]::DWord)
        $appKey.SetValue('OwnedUserPathEntry', $dir, [Microsoft.Win32.RegistryValueKind]::String)
    } else {
        # Any duplicate or spelling edit makes ownership ambiguous; retain it.
        if ($matches.Count -ne 1 -or $matches[0] -cne $dir -or
            $appKey.GetValue('OwnedUserPathEntry', '', $options) -cne $dir) { exit 0 }
        $remaining = @($parts | Where-Object { $_ -cne $dir })
        if ($remaining.Count -eq 0 -and $appKey.GetValue('UserPathOriginalExists', 1) -eq 0) {
            $envKey.DeleteValue('Path', $false)
        } else {
            $envKey.SetValue('Path', ($remaining -join ';'), $kind)
        }
    }
    exit 10
} finally {
    $appKey.Dispose()
    $envKey.Dispose()
}
