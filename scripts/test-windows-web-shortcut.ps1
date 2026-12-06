[CmdletBinding()]
param()

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

class FixtureLink {
    [string]$File
    [string]$Conflict
    [string]$TargetPath
    [string]$Arguments
    [string]$WorkingDirectory
    [string]$Description
    FixtureLink([string]$File, [string]$Conflict) {
        $this.File = $File
        $this.Conflict = $Conflict
        if ([IO.File]::Exists($File)) {
            $Record = [IO.File]::ReadAllText($File) | ConvertFrom-Json
            $this.TargetPath = $Record.TargetPath
            $this.Arguments = $Record.Arguments
            $this.WorkingDirectory = $Record.WorkingDirectory
            $this.Description = $Record.Description
        }
    }
    [void] Save() {
        $Record = @{
            TargetPath = $this.TargetPath
            Arguments = $this.Arguments
            WorkingDirectory = $this.WorkingDirectory
            Description = $this.Description
        } | ConvertTo-Json -Compress
        [IO.File]::WriteAllText($this.File, $Record)
        if ($this.Conflict) {
            [IO.File]::WriteAllText($this.Conflict, "different shortcut created before move")
        }
    }
}

class FixtureShell {
    [string]$Conflict
    [FixtureLink] CreateShortcut([string]$Path) {
        return [FixtureLink]::new($Path, $this.Conflict)
    }
}

$Repo = Split-Path -Parent $PSScriptRoot
foreach ($Definition in @(
    @('install.ps1','New-NexusWebShortcut'),
    @('uninstall.ps1','Remove-NexusWebShortcut')
)) {
    $Tokens = $null
    $ParseErrors = $null
    $Ast = [System.Management.Automation.Language.Parser]::ParseFile(
        (Join-Path $Repo $Definition[0]), [ref]$Tokens, [ref]$ParseErrors)
    if ($ParseErrors.Count -ne 0) { throw "Script parse errors: $($ParseErrors -join '; ')" }
    $Name = $Definition[1]
    $Function = $Ast.Find({
        param($Candidate)
        $Candidate -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $Candidate.Name -eq $Name
    }, $true)
    if ($null -eq $Function) { throw "Missing ${Name}" }
    Invoke-Expression $Function.Extent.Text
}

function Assert-True([bool]$Condition, [string]$Reason) {
    if (-not $Condition) { throw "FAILED: $Reason" }
}

$Root = Join-Path ([IO.Path]::GetTempPath()) ("nexus-web-shortcut-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $Root | Out-Null
try {
    $Target = Join-Path $Root "nexus.exe"
    $Path = Join-Path $Root "IAPro Nexus Web.lnk"
    $Shell = [FixtureShell]::new()
    Assert-True (New-NexusWebShortcut $Path $Target $Shell) "creates opt-in shortcut"
    $Link = $Shell.CreateShortcut($Path)
    Assert-True ($Link.Arguments -ceq 'web' -and $Link.TargetPath -ceq $Target -and $Link.WorkingDirectory -ceq $Root) "opens the exact local Web command"

    $Link.Arguments = 'desktop'
    $Link.Save()
    $Before = [IO.File]::ReadAllText($Path)
    Assert-True (-not (New-NexusWebShortcut $Path $Target $Shell)) "does not replace existing shortcut"
    Assert-True (-not (Remove-NexusWebShortcut $Path $Target $Shell $true)) "preserves a changed shortcut"
    Assert-True ([IO.File]::ReadAllText($Path) -ceq $Before) "existing shortcut bytes are unchanged"

    $Link.Arguments = 'web'
    $Link.TargetPath = Join-Path $Root 'other.exe'
    $Link.Save()
    Assert-True (-not (Remove-NexusWebShortcut $Path $Target $Shell $true)) "preserves wrong target"
    $Link.TargetPath = $Target
    $Link.Save()
    Assert-True (-not (Remove-NexusWebShortcut $Path $Target $Shell)) "preserves a matching shortcut without an ownership record"
    Assert-True (Remove-NexusWebShortcut $Path $Target $Shell $true) "removes matching owned shortcut"

    $Shell.Conflict = $Path
    $Refused = $false
    try { New-NexusWebShortcut $Path $Target $Shell | Out-Null } catch { $Refused = $true }
    Assert-True $Refused "refuses to clobber a link created before rename"
    Assert-True ([IO.File]::ReadAllText($Path) -ceq "different shortcut created before move") "concurrent shortcut preserved"
    Assert-True (@(Get-ChildItem -LiteralPath $Root -Force -Filter '.nexus-web-*.lnk').Count -eq 0) "temporary shortcut removed"
    Remove-Item -LiteralPath $Path

    if ($env:OS -like "*Windows*") {
        $Native = New-Object -ComObject WScript.Shell
        New-Item -ItemType File -Path $Target | Out-Null
        Assert-True (New-NexusWebShortcut $Path $Target $Native) "creates a real Windows Shell Link"
        Assert-True (([IO.FileInfo]$Path).Length -gt 0) "native shortcut artifact is present"
        Assert-True (Remove-NexusWebShortcut $Path $Target $Native $true) "removes Windows Shell Link after round-trip"
        Write-Host "Windows COM round-trip passed."
    }
    Write-Host "Nexus Web shortcut contract passed."
} finally {
    Remove-Item -LiteralPath $Root -Recurse -Force
}
