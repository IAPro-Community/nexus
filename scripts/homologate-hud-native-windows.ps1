[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$HudExe,
    [Parameter(Mandatory)][string]$EvidenceDirectory,
    [string]$ExpectedSha = '',
    [ValidateRange(1, 50)][int]$Cycles = 20,
    [switch]$Detached,
    [switch]$NexPersistent,
    [switch]$SmokeOnly
)

# Real mouse/geometry acceptance needs an interactive desktop. The persistent
# launch smoke only inspects an owned WebView2 window and never sends input.
# No signing, installer, registry edits, credential access or global process kills.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
if ($SmokeOnly -and -not $NexPersistent) { throw '-SmokeOnly requires -NexPersistent.' }
if ($Detached -and $NexPersistent) { throw '-Detached is a legacy HUD option.' }
if (-not $IsWindows) { throw 'This HUD acceptance probe requires Windows.' }
if (-not $SmokeOnly -and -not [Environment]::UserInteractive) { throw 'BLOCKED: an interactive desktop session is required.' }
if (-not $SmokeOnly) {
    Add-Type -AssemblyName System.Drawing
    Add-Type -AssemblyName System.Windows.Forms
}
$exe = (Resolve-Path -LiteralPath $HudExe -ErrorAction Stop).Path
$root = Split-Path -Parent $PSScriptRoot
$sha = (& git -C $root rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $sha -notmatch '^[a-f0-9]{40}$') { throw 'Cannot identify the source SHA.' }
if ($ExpectedSha -and $sha -ne $ExpectedSha) { throw "SHA mismatch: $sha != $ExpectedSha" }

# Never interact with an existing user HUD or accidentally terminate it.
if (@(Get-Process -Name 'nexus-hud*' -ErrorAction SilentlyContinue).Count -gt 0) {
    throw 'BLOCKED: another Nexus HUD is already running; use an isolated machine/session.'
}

$dest = [IO.Path]::GetFullPath($EvidenceDirectory)
New-Item -ItemType Directory -Path $dest -Force | Out-Null
$original = @{}
foreach ($key in @('NEXUS_DATA_DIR', 'NEXUS_CONFIG_DIR', 'NEXUS_STATE_DIR', 'NEXUS_ENABLE_HUD', 'NEXUS_DISABLE_HUD', 'NEXUS_HUD_DETACHED_POPOVER',
                   'NEXUS_FEATURE_NEX_V2', 'NEXUS_HUD_MODE', 'NEXUS_HUD_LAB', 'LOCALAPPDATA', 'APPDATA', 'AI_MANAGER_DATA_DIR')) {
    $original[$key] = [Environment]::GetEnvironmentVariable($key, 'Process')
}
$isolated = Join-Path $dest ('isolated-state-' + [Guid]::NewGuid().ToString('N'))
foreach ($key in @('NEXUS_DATA_DIR', 'NEXUS_CONFIG_DIR', 'NEXUS_STATE_DIR', 'LOCALAPPDATA', 'APPDATA')) {
    $value = Join-Path $isolated $key
    New-Item -ItemType Directory -Path $value -Force | Out-Null
    [Environment]::SetEnvironmentVariable($key, $value, 'Process')
}
[Environment]::SetEnvironmentVariable('NEXUS_ENABLE_HUD', $null, 'Process')
[Environment]::SetEnvironmentVariable('NEXUS_DISABLE_HUD', $null, 'Process')
[Environment]::SetEnvironmentVariable('NEXUS_HUD_DETACHED_POPOVER', $(if ($Detached) { '1' } else { $null }), 'Process')
$env:AI_MANAGER_DATA_DIR = $env:NEXUS_DATA_DIR
$env:NEXUS_FEATURE_NEX_V2 = if ($NexPersistent) { 'true' } else { 'false' }
$env:NEXUS_HUD_MODE = 'persistent'
$env:NEXUS_HUD_LAB = '0'

if (-not ('NexusHUDNativeMouseProbe' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class NexusHUDNativeMouseProbe {
    [StructLayout(LayoutKind.Sequential)]
    public struct Rect { public int Left, Top, Right, Bottom; }
    private delegate bool Callback(IntPtr hwnd, IntPtr param);
    [DllImport("user32.dll")] private static extern bool EnumWindows(Callback callback, IntPtr param);
    [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetWindowText(IntPtr hwnd, StringBuilder text, int length);
    [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr hwnd, Callback callback, IntPtr param);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetClassName(IntPtr hwnd, StringBuilder text, int length);
    [DllImport("user32.dll")] private static extern bool IsWindowVisible(IntPtr hwnd);
    [DllImport("user32.dll")] private static extern bool GetWindowRect(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] private static extern bool SetForegroundWindow(IntPtr hwnd);
    [DllImport("user32.dll")] private static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] private static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extra);
    public static bool HasWebView(IntPtr hwnd, int processId) {
        var name = new StringBuilder(128);
        GetClassName(hwnd, name, name.Capacity);
        if (name.ToString() != "WailsWebviewWindow") return false;
        bool found = false;
        EnumChildWindows(hwnd, (child, _) => {
            uint pid;
            GetWindowThreadProcessId(child, out pid);
            GetClassName(child, name, name.Capacity);
            found = pid == processId && name.ToString() == "Chrome_WidgetWin_0";
            return !found;
        }, IntPtr.Zero);
        return found;
    }
    public static IntPtr FindNamed(int processId, string expectedTitle) {
        IntPtr found = IntPtr.Zero;
        EnumWindows((hwnd, _) => {
            uint pid;
            GetWindowThreadProcessId(hwnd, out pid);
            if (pid != processId || !IsWindowVisible(hwnd)) return true;
            var title = new StringBuilder(512);
            GetWindowText(hwnd, title, title.Capacity);
            if (title.ToString() == expectedTitle) { found = hwnd; return false; }
            return true;
        }, IntPtr.Zero);
        return found;
    }
    public static int[] Bounds(IntPtr hwnd) {
        Rect r;
        if (hwnd == IntPtr.Zero || !GetWindowRect(hwnd, out r)) return new int[0];
        return new int[] { r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top };
    }
    public static void Click(IntPtr hwnd, int x, int y) {
        SetForegroundWindow(hwnd);
        SetCursorPos(x, y);
        System.Threading.Thread.Sleep(100);
        mouse_event(0x0002, 0, 0, 0, UIntPtr.Zero);
        mouse_event(0x0004, 0, 0, 0, UIntPtr.Zero);
    }
}
'@
}

function Capture-Hud([int[]]$Bounds, [string]$Filename) {
    # Save a small region around the window to include OS shadows.
    $screen = [System.Windows.Forms.SystemInformation]::VirtualScreen
    $pad = 28
    $x = [Math]::Max($screen.Left, $Bounds[0] - $pad)
    $y = [Math]::Max($screen.Top, $Bounds[1] - $pad)
    $w = [Math]::Min($Bounds[0] + $Bounds[2] + $pad, $screen.Right) - $x
    $h = [Math]::Min($Bounds[1] + $Bounds[3] + $pad, $screen.Bottom) - $y
    if ($w -le 0 -or $h -le 0) { throw 'HUD lies outside virtual screen.' }
    $bitmap = New-Object System.Drawing.Bitmap($w, $h)
    $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
    try {
        $graphics.CopyFromScreen($x, $y, 0, 0, (New-Object System.Drawing.Size($w, $h)))
        $bitmap.Save((Join-Path $dest $Filename), [System.Drawing.Imaging.ImageFormat]::Png)
    } finally { $graphics.Dispose(); $bitmap.Dispose() }
}

function Wait-Geometry([IntPtr]$Handle, [bool]$Expanded) {
    $deadline = [DateTime]::UtcNow.AddSeconds(4)
    while ([DateTime]::UtcNow -lt $deadline) {
        $b = [NexusHUDNativeMouseProbe]::Bounds($Handle)
        if ($b.Count -eq 4) {
            if ($Expanded -and $b[2] -ge 300 -and $b[3] -ge 300 -and
                (-not $NexPersistent -or $b[3] -gt $b[2])) { return ,$b }
            if (-not $Expanded -and $NexPersistent -and $b[2] -ge 128 -and $b[3] -ge 128 -and [Math]::Abs($b[2] - $b[3]) -le 2) { return ,$b }
            if (-not $Expanded -and -not $NexPersistent -and $b[2] -le 330 -and $b[3] -le 140) { return ,$b }
        }
        Start-Sleep -Milliseconds 120
    }
    throw "HUD did not transition to Expanded=$Expanded"
}

function Wait-DetachedPopup([int]$ProcessId, [bool]$Visible) {
    $deadline = [DateTime]::UtcNow.AddSeconds(5)
    while ([DateTime]::UtcNow -lt $deadline) {
        $popup = [NexusHUDNativeMouseProbe]::FindNamed($ProcessId, 'Nexus HUD Popup')
        if (-not $Visible -and $popup -eq [IntPtr]::Zero) { return ,@() }
        if ($Visible -and $popup -ne [IntPtr]::Zero) {
            $bounds = [NexusHUDNativeMouseProbe]::Bounds($popup)
            if ($bounds.Count -eq 4 -and $bounds[2] -ge 280 -and $bounds[3] -ge 240) {
                return ,$bounds
            }
        }
        Start-Sleep -Milliseconds 120
    }
    throw "Detached popup did not change visibility to $Visible"
}

$title = if ($NexPersistent) { 'Nexus · Nex 2.0' } else { 'Nexus HUD' }
$report = if ($SmokeOnly) { 'NEX_PERSISTENT_SMOKE.json' } else { 'HUD_NATIVE_RESULTS.json' }
$proc = $null
$result = [ordered]@{
    sha = $sha
    platform = 'windows'
    type = $(if ($SmokeOnly) { 'native_window_smoke' } else { 'native_interactive_mouse' })
    presentation = $(if ($NexPersistent) { 'nex_v2_persistent' } elseif ($Detached) { 'detached_popover' } else { 'legacy_single_window' })
    cycles_requested = $(if ($SmokeOnly) { 0 } else { $Cycles })
    cycles_completed = 0
    binary_sha256 = (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash.ToLowerInvariant()
    screenshot_compact = $null
    screenshot_expanded = $null
    verdict = 'INCONCLUSIVE'
    failure = $null
    visual_shadow_review = 'NOT_TESTED'
    transparent_click_through = 'NOT_TESTED'
    note = 'Visual and click-through approval require separate manual review.'
}
function Assert-NativeSourceClean([string]$RepositoryRoot, [string]$OutputDirectory) {
    $repoPath = [IO.Path]::GetFullPath($RepositoryRoot).TrimEnd([char[]]@('\', '/'))
    $evidencePath = [IO.Path]::GetFullPath($OutputDirectory)
    $rootPrefix = $repoPath + [IO.Path]::DirectorySeparatorChar
    $allowEvidence = $evidencePath.StartsWith($rootPrefix, [StringComparison]::OrdinalIgnoreCase)
    if ($allowEvidence) {
        $evidenceRelative = [IO.Path]::GetRelativePath($repoPath, $evidencePath).Replace('\', '/')
        $trackedEvidence = @(& git -c core.quotePath=false -C $repoPath ls-files -- "$evidenceRelative/")
        if ($LASTEXITCODE -ne 0) { throw 'BLOCKED: cannot inspect tracked evidence directory contents.' }
        if ($trackedEvidence.Count -gt 0) { $allowEvidence = $false }
    }
    $entries = @(& git -c core.quotePath=false -C $repoPath status --porcelain=v1 --untracked-files=all --no-renames)
    if ($LASTEXITCODE -ne 0) { throw 'BLOCKED: cannot inspect source checkout status.' }
    foreach ($entry in $entries) {
        if ([string]::IsNullOrEmpty($entry)) { continue }
        if ($entry.Length -lt 4) { throw 'BLOCKED: invalid Git status output.' }
        $state = $entry.Substring(0, 2)
        $relativePath = $entry.Substring(3)
        if ($state -eq '??' -and $allowEvidence) {
            $nativePath = $relativePath.Replace('/', [IO.Path]::DirectorySeparatorChar)
            $changedPath = [IO.Path]::GetFullPath((Join-Path $repoPath $nativePath))
            $evidencePrefix = $evidencePath.TrimEnd([char[]]@('\', '/')) + [IO.Path]::DirectorySeparatorChar
            if ($changedPath.Equals($evidencePath, [StringComparison]::OrdinalIgnoreCase) -or
                $changedPath.StartsWith($evidencePrefix, [StringComparison]::OrdinalIgnoreCase)) { continue }
        }
        throw "BLOCKED: source checkout is dirty: $relativePath"
    }
}
try {
    Assert-NativeSourceClean -RepositoryRoot $root -OutputDirectory $dest
    $proc = Start-Process -FilePath $exe -PassThru -RedirectStandardOutput (Join-Path $dest 'private-stdout.log') -RedirectStandardError (Join-Path $dest 'private-stderr.log')
    $handle = [IntPtr]::Zero
    $deadline = [DateTime]::UtcNow.AddSeconds(25)
    while ([DateTime]::UtcNow -lt $deadline) {
        $proc.Refresh()
        if ($proc.HasExited) { throw 'Native HUD exited before showing a window.' }
        $handle = [NexusHUDNativeMouseProbe]::FindNamed($proc.Id, $title)
        if ($handle -ne [IntPtr]::Zero -and (-not $NexPersistent -or [NexusHUDNativeMouseProbe]::HasWebView($handle, $proc.Id))) { break }
        $handle = [IntPtr]::Zero
        Start-Sleep -Milliseconds 200
    }
    if ($handle -eq [IntPtr]::Zero) { throw 'No visible Nexus HUD window was found for the isolated process.' }
    $collapsed = Wait-Geometry $handle $false
    if ($NexPersistent) {
        $profile = Join-Path $env:LOCALAPPDATA 'IAPro\Nexus\hud-v2\WebView2'
        if (-not (Test-Path -LiteralPath $profile -PathType Container)) { throw 'Missing isolated Nex 2.0 WebView2 profile.' }
        $result.webview2_profile = 'hud-v2'
        $result.window_width = $collapsed[2]
        $result.window_height = $collapsed[3]
    }
    if ($SmokeOnly) {
        Start-Sleep -Seconds 8
        $proc.Refresh()
        if ($proc.HasExited -or [NexusHUDNativeMouseProbe]::FindNamed($proc.Id, $title) -ne $handle -or
            -not [NexusHUDNativeMouseProbe]::HasWebView($handle, $proc.Id)) { throw 'Nex 2.0 WebView2 did not remain open.' }
        $null = Wait-Geometry $handle $false
        $result.verdict = 'PASS_LAUNCH_ONLY'
        return
    }
    Capture-Hud $collapsed 'HUD_BEFORE.png'
    $result.screenshot_compact = 'HUD_BEFORE.png'

    for ($i=0; $i -lt $Cycles; $i++) {
        $b = [NexusHUDNativeMouseProbe]::Bounds($handle)
        if ($NexPersistent) {
            $x = $b[0] + [int]($b[2]/2)
            $y = $b[1] + [int]($b[3]/2)
        } else {
            $x = $b[0] + [int]($b[2]*0.68)
            $y = $b[1] + $b[3] - 27
        }
        [NexusHUDNativeMouseProbe]::Click($handle, $x, $y)
        if (-not $NexPersistent -and -not $Detached -and $i -eq 0) {
            # Current installs may start with Mascot + detached popup enabled.
            # Detect the actual native presentation instead of assuming that
            # the old single-window capsule grows on click.
            $detectUntil = [DateTime]::UtcNow.AddSeconds(3)
            while ([DateTime]::UtcNow -lt $detectUntil) {
                $openedPopup = [NexusHUDNativeMouseProbe]::FindNamed($proc.Id, 'Nexus HUD Popup')
                if ($openedPopup -ne [IntPtr]::Zero) {
                    $Detached = $true
                    $result.presentation = 'detached_popover'
                    break
                }
                $possibleExpanded = [NexusHUDNativeMouseProbe]::Bounds($handle)
                if ($possibleExpanded.Count -eq 4 -and $possibleExpanded[2] -ge 300 -and $possibleExpanded[3] -ge 300) {
                    break
                }
                Start-Sleep -Milliseconds 120
            }
        }
        if ($Detached) {
            # The capsule must stay compact; a distinct Wails HWND hosts
            # the detail panel instead of resizing the capsule itself.
            $compactStill = Wait-Geometry $handle $false
            $expanded = Wait-DetachedPopup $proc.Id $true
            if ($i -eq 0) {
                Capture-Hud $expanded 'HUD_EXPANDED.png'
                $result.screenshot_expanded = 'HUD_EXPANDED.png'
            }
            $popup = [NexusHUDNativeMouseProbe]::FindNamed($proc.Id, 'Nexus HUD Popup')
            if ($popup -eq [IntPtr]::Zero) { throw 'Detached popup vanished before close click.' }
            # Close button in the popup header; never click the drag grip.
            [NexusHUDNativeMouseProbe]::Click(
                $popup,
                ($expanded[0] + $expanded[2] - 36),
                ($expanded[1] + 36)
            )
            $null = Wait-DetachedPopup $proc.Id $false
            $collapsed = Wait-Geometry $handle $false
        } else {
            $expanded = Wait-Geometry $handle $true
            if ($i -eq 0) {
                Capture-Hud $expanded 'HUD_EXPANDED.png'
                $result.screenshot_expanded = 'HUD_EXPANDED.png'
            }
            $x = $expanded[0] + [int]($expanded[2]*0.68)
            $y = $expanded[1] + $expanded[3] - 27
            if ($NexPersistent) {
                # The same square avatar toggles the panel from the lower right.
                $x = $expanded[0] + $expanded[2] - [int]($collapsed[2]/2)
                $y = $expanded[1] + $expanded[3] - [int]($collapsed[3]/2)
            }
            [NexusHUDNativeMouseProbe]::Click($handle, $x, $y)
            $collapsed = Wait-Geometry $handle $false
        }
        $result.cycles_completed = $i+1
    }
    $result.verdict = 'PASS_FUNCTIONAL_PENDING_VISUAL'
} catch {
    $result.verdict = if ($_.Exception.Message.StartsWith('BLOCKED:')) { 'BLOCKED' } else { 'NO_GO' }
    $result.failure = $_.Exception.Message
} finally {
    if ($null -ne $proc) {
        $proc.Refresh()
        if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue }
    }
    foreach ($key in $original.Keys) {
        [Environment]::SetEnvironmentVariable($key, $original[$key], 'Process')
    }
    $result | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $dest $report) -Encoding utf8
}
Write-Host "HUD native evidence: $dest"
Write-Host "Result: $($result.verdict); completed $($result.cycles_completed)/$Cycles"
if ($result.verdict -eq 'NO_GO') { throw "Native HUD interaction failed: $($result.failure)" }
