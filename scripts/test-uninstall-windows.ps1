[CmdletBinding()]
param()

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$TempRoot = [IO.Path]::GetTempPath()
$uninstaller = Join-Path $repoRoot 'uninstall.ps1'
$tokens = $null
$parseErrors = $null
$ast = [System.Management.Automation.Language.Parser]::ParseFile($uninstaller, [ref]$tokens, [ref]$parseErrors)
if ($parseErrors.Count -gt 0) {
    throw "uninstall.ps1 parse failed: $($parseErrors -join '; ')"
}
function Assert-Equal {
    param([string]$Expected, [string]$Actual, [string]$Name)
    if ($Expected -cne $Actual) {
        throw "$Name failed. Expected [$Expected], got [$Actual]."
    }
}

function Assert-True {
    param([bool]$Condition, [string]$Name)
    if (-not $Condition) { throw "$Name failed." }
}

function Get-InstallerFunctionDefinition {
    param([string]$Name)
    $source = Join-Path $repoRoot 'install.ps1'
    $tokens = $null
    $errors = $null
    $sourceAst = [System.Management.Automation.Language.Parser]::ParseFile($source, [ref]$tokens, [ref]$errors)
    if ($errors.Count -gt 0) { throw "install.ps1 parse failed: $($errors -join '; ')" }
    $definition = $sourceAst.Find({
        param($node)
        $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq $Name
    }, $true)
    if ($null -eq $definition) { throw "$Name was not found in install.ps1." }
    return $definition.Extent.Text
}

$installer = Join-Path $repoRoot 'install.ps1'
$installTokens = $null
$installParseErrors = $null
$installAst = [System.Management.Automation.Language.Parser]::ParseFile(
    $installer, [ref]$installTokens, [ref]$installParseErrors
)
if ($installParseErrors.Count -gt 0) {
    throw "install.ps1 parse failed: $($installParseErrors -join '; ')"
}
$installPathFunction = $installAst.Find({
    param($node)
    $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and
        $node.Name -eq 'Assert-NexusTargetDirectoryIsNotVolumeRoot'
}, $true)
if ($null -eq $installPathFunction) {
    throw 'Assert-NexusTargetDirectoryIsNotVolumeRoot was not found in install.ps1.'
}
Invoke-Expression $installPathFunction.Extent.Text
Assert-NexusTargetDirectoryIsNotVolumeRoot -Path (Join-Path $TempRoot 'nexus-safe-install')
$installerRefusedRoot = $false
try {
    Assert-NexusTargetDirectoryIsNotVolumeRoot -Path ([System.IO.Path]::GetPathRoot($env:TEMP))
} catch {
    $installerRefusedRoot = $true
}
Assert-True $installerRefusedRoot 'installer volume root refusal'

Invoke-Expression (Get-InstallerFunctionDefinition 'Resolve-LatestVersion')
Invoke-Expression (Get-InstallerFunctionDefinition 'Get-NexusReleaseCoordinate')
Invoke-Expression (Get-InstallerFunctionDefinition 'Assert-NexusManifestMatchesRequestedRelease')
Invoke-Expression (Get-InstallerFunctionDefinition 'Test-NexusArtifactSha256')
Invoke-Expression (Get-InstallerFunctionDefinition 'Extract-ShaFromManifest')
$GithubApi = 'https://fixture.invalid'
function Invoke-RestMethod {
    param([string]$Uri, [hashtable]$Headers)
    if ($Uri -ne 'https://fixture.invalid/releases/latest') { throw "Unexpected fixture URI: $Uri" }
    return [pscustomobject]@{ tag_name = 'v1.0.0-beta.10' }
}
Assert-Equal 'v1.0.0-beta.10' (Resolve-LatestVersion) 'offline latest tag resolution'

$betaWithV = Get-NexusReleaseCoordinate -RequestedVersion 'v1.0.0-beta.10'
Assert-Equal '1.0.0-beta.10' $betaWithV.Version 'v-prefixed beta normalization'
Assert-Equal 'channel-beta' $betaWithV.ReleaseTag 'beta rolling channel resolution'
Assert-Equal 'beta' $betaWithV.ManifestChannel 'beta manifest channel resolution'
$betaWithoutV = Get-NexusReleaseCoordinate -RequestedVersion '1.0.0-beta.10'
Assert-Equal $betaWithV.ReleaseTag $betaWithoutV.ReleaseTag 'unprefixed beta channel resolution'
$stable = Get-NexusReleaseCoordinate -RequestedVersion 'v1.0.0'
Assert-Equal 'v1.0.0' $stable.ReleaseTag 'stable immutable tag resolution'
Assert-Equal 'stable' $stable.ManifestChannel 'stable manifest channel resolution'
$invalidVersionRejected = $false
try { Get-NexusReleaseCoordinate -RequestedVersion 'latest' | Out-Null } catch { $invalidVersionRejected = $true }
Assert-True $invalidVersionRejected 'latest must be resolved before coordinate parsing'

$matchingManifest = [pscustomobject]@{ version = '1.0.0-beta.10'; channel = 'beta' }
Assert-NexusManifestMatchesRequestedRelease -Manifest $matchingManifest -Version '1.0.0-beta.10' -Channel 'beta'
$olderBetaRejected = $false
try {
    Assert-NexusManifestMatchesRequestedRelease `
        -Manifest ([pscustomobject]@{ version = '1.0.0-beta.9'; channel = 'beta' }) `
        -Version '1.0.0-beta.10' -Channel 'beta'
} catch { $olderBetaRejected = $true }
Assert-True $olderBetaRejected 'advanced beta pointer version mismatch rejection'
$wrongChannelRejected = $false
try {
    Assert-NexusManifestMatchesRequestedRelease `
        -Manifest ([pscustomobject]@{ version = '1.0.0-beta.10'; channel = 'stable' }) `
        -Version '1.0.0-beta.10' -Channel 'beta'
} catch { $wrongChannelRejected = $true }
Assert-True $wrongChannelRejected 'signed manifest channel mismatch rejection'
Assert-True (Test-NexusArtifactSha256 -Expected ('a' * 64) -Actual ('A' * 64)) 'case-insensitive SHA-256 match'
Assert-True (-not (Test-NexusArtifactSha256 -Expected ('b' * 64) -Actual ('a' * 64))) 'wrong SHA-256 rejection'

$manifestFixturePath = Join-Path $TempRoot "nexus-installer-manifest-$PID.json"
$manifestFixture = [ordered]@{
    version = '1.0.0-beta.10'
    channel = 'beta'
    artifacts = [ordered]@{
        nexus_windows_x86_64_shadow = @{
            url = 'https://fixture.invalid/download/othernexus_Windows_x86_64.zip'
            sha256 = ('b' * 64)
        }
    }
}
$manifestFixture | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $manifestFixturePath -Encoding utf8
try {
    Assert-Equal '' (Extract-ShaFromManifest -ManifestPath $manifestFixturePath -ArtifactName 'nexus_Windows_x86_64.zip') `
        'similar but missing artifact rejection'
    $manifestFixture.artifacts['nexus_windows_x86_64'] = @{
        url = 'https://fixture.invalid/download/nexus_Windows_x86_64.zip'
        sha256 = ('a' * 64)
    }
    $manifestFixture | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $manifestFixturePath -Encoding utf8
    Assert-Equal ('a' * 64) `
        (Extract-ShaFromManifest -ManifestPath $manifestFixturePath -ArtifactName 'nexus_Windows_x86_64.zip') `
        'exact manifest artifact resolution'
} finally {
    Remove-Item -LiteralPath $manifestFixturePath -Force -ErrorAction SilentlyContinue
}

$testRoot = Join-Path $TempRoot "nexus-uninstall-smoke-$([Guid]::NewGuid().ToString('N'))"
$unknownDir = Join-Path $testRoot 'unknown-install'
$managedDir = Join-Path $testRoot 'managed-install'
$emptyDir = Join-Path $testRoot 'empty-install'
$legacyDir = Join-Path $testRoot 'legacy-shared'
New-Item -ItemType Directory -Path $unknownDir, $managedDir, $emptyDir, $legacyDir -Force | Out-Null

Invoke-Expression (Get-InstallerFunctionDefinition -Name 'Read-NexusInstallOwnership')
Invoke-Expression (Get-InstallerFunctionDefinition -Name 'Assert-NexusInstallSlot')
$ownedPath = $ast.Find({
    param($node)
    $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and
        $node.Name -eq 'Get-NexusPathWithoutOwnedEntry'
}, $true)
Invoke-Expression $ownedPath.Extent.Text
$owned = 'D:/Programs/Nexus'
Assert-Equal 'D:/Keep;D:/Programs/Nexus;d:/programs/nexus;' (Get-NexusPathWithoutOwnedEntry -UserPath "D:/Keep;$owned;$owned;d:/programs/nexus;" -OwnedEntry $owned) 'remove only one exact owned PATH entry'
Assert-Equal 'D:/Keep;D:/Programs/Nexus' (Get-NexusPathWithoutOwnedEntry -UserPath "D:/Keep;$owned" -OwnedEntry '') 'preexisting PATH with no ownership is untouched'
Assert-Equal ';D:/Keep;;' (Get-NexusPathWithoutOwnedEntry -UserPath ";D:/Keep;;$owned;" -OwnedEntry $owned) 'preserve empty PATH entries'
Assert-Equal '%LOCALAPPDATA%/Programs/Nexus;D:/Keep' (Get-NexusPathWithoutOwnedEntry -UserPath '%LOCALAPPDATA%/Programs/Nexus;D:/Keep' -OwnedEntry $owned) 'do not reinterpret or remove preexisting variable entries'

function Write-OwnershipFixture {
    param([string]$Directory,[string[]]$Names)
    $Files = @($Names | ForEach-Object {
        @{name = $_; sha256 = (Get-FileHash -LiteralPath (Join-Path $Directory $_) -Algorithm SHA256).Hash}
    })
    @{schema = 1; directory = $Directory; pathEntryAdded = ''; files = $Files} |
        ConvertTo-Json -Depth 4 | Set-Content -LiteralPath (Join-Path $Directory '.nexus-owned-files.json') -Encoding utf8
}

try {
    $unknownFile = Join-Path $unknownDir 'valuable-data.txt'
    Set-Content -LiteralPath $unknownFile -Value 'preserve this file' -NoNewline
    $refusedUnknown = $false
    try {
        & $uninstaller -InstallDir $unknownDir -SkipPathCleanup -SkipDesktopShortcut
    } catch {
        $refusedUnknown = $true
    }
    Assert-True $refusedUnknown 'unknown directory refusal'
    Assert-True (Test-Path -LiteralPath $unknownFile -PathType Leaf) 'unknown directory data preservation'

    Set-Content -LiteralPath (Join-Path $managedDir '.nexus-managed') `
        -Value 'IAPro Nexus managed installation' -NoNewline
    Set-Content -LiteralPath (Join-Path $managedDir 'nexus.exe') -Value 'fixture binary' -NoNewline
    Set-Content -LiteralPath (Join-Path $managedDir 'project.db') -Value 'fixture user data' -NoNewline
    Set-Content -LiteralPath (Join-Path $managedDir 'Uninstall.exe') -Value 'other app' -NoNewline
    Set-Content -LiteralPath (Join-Path $managedDir 'ai.exe') -Value 'different owner' -NoNewline
    Set-Content -LiteralPath (Join-Path $managedDir 'maestro.cmd') -Value 'original alias' -NoNewline
    Write-OwnershipFixture -Directory $managedDir -Names @('nexus.exe', 'maestro.cmd')
    $record = Read-NexusInstallOwnership -Directory $managedDir
    Assert-NexusInstallSlot -Directory $managedDir -Name 'nexus.exe' -Ownership $record -AllowCanonicalLegacy $false
    $refusedCollision = $false
    try {
        Assert-NexusInstallSlot -Directory $managedDir -Name 'ai.exe' -Ownership $record -AllowCanonicalLegacy $false
    } catch { $refusedCollision = $true }
    Assert-True $refusedCollision 'install refuses overwriting unrelated alias'
    Set-Content -LiteralPath (Join-Path $managedDir 'maestro.cmd') -Value 'changed by another tool' -NoNewline
    & $uninstaller -InstallDir $managedDir -SkipPathCleanup -SkipDesktopShortcut
    Assert-True (-not (Test-Path -LiteralPath (Join-Path $managedDir 'nexus.exe'))) 'known binary removal'
    Assert-True (Test-Path -LiteralPath (Join-Path $managedDir 'project.db') -PathType Leaf) 'project data preservation'
    Assert-True (Test-Path -LiteralPath $managedDir -PathType Container) 'unknown file keeps install directory'
    Assert-Equal 'other app' (Get-Content -LiteralPath (Join-Path $managedDir 'Uninstall.exe') -Raw) 'other uninstaller preservation'
    Assert-Equal 'different owner' (Get-Content -LiteralPath (Join-Path $managedDir 'ai.exe') -Raw) 'other alias preservation'
    Assert-Equal 'changed by another tool' (Get-Content -LiteralPath (Join-Path $managedDir 'maestro.cmd') -Raw) 'changed alias preservation'
    Set-Content -LiteralPath (Join-Path $legacyDir '.nexus-managed') -Value 'IAPro Nexus managed installation' -NoNewline
    Set-Content -LiteralPath (Join-Path $legacyDir 'Uninstall.exe') -Value 'legacy external installer' -NoNewline
    $refusedLegacy = $false
    try {
        & $uninstaller -InstallDir $legacyDir -SkipPathCleanup -SkipDesktopShortcut
    } catch { $refusedLegacy = $true }
    Assert-True $refusedLegacy 'legacy marker alone is insufficient outside default folder'
    Assert-True (Test-Path -LiteralPath (Join-Path $legacyDir 'Uninstall.exe')) 'legacy external installer stays untouched'
    Set-Content -LiteralPath (Join-Path $legacyDir '.nexus-nsis') -Value '' -NoNewline
    Write-OwnershipFixture -Directory $legacyDir -Names @('Uninstall.exe')
    $refusedNative = $false
    try {
        & $uninstaller -InstallDir $legacyDir -SkipPathCleanup -SkipDesktopShortcut
    } catch { $refusedNative = $_.Exception.Message -like '*native Nexus uninstaller*' }
    Assert-True $refusedNative 'PowerShell must delegate native install even if both markers exist'
    Assert-Equal 'legacy external installer' (Get-Content -LiteralPath (Join-Path $legacyDir 'Uninstall.exe') -Raw) 'native uninstaller remains intact'
 

    Set-Content -LiteralPath (Join-Path $emptyDir '.nexus-managed') `
        -Value 'IAPro Nexus managed installation' -NoNewline
    Set-Content -LiteralPath (Join-Path $emptyDir 'nexus.exe') -Value 'fixture binary' -NoNewline
    Write-OwnershipFixture -Directory $emptyDir -Names @('nexus.exe')
    & $uninstaller -InstallDir $emptyDir -SkipPathCleanup -SkipDesktopShortcut
    Assert-True (-not (Test-Path -LiteralPath $emptyDir)) 'empty managed directory removal'
    & $uninstaller -InstallDir $emptyDir -SkipPathCleanup -SkipDesktopShortcut

    $volumeRoot = [System.IO.Path]::GetPathRoot($testRoot)
    $refusedRoot = $false
    try {
        & $uninstaller -InstallDir $volumeRoot -SkipPathCleanup -SkipDesktopShortcut
    } catch {
        $refusedRoot = $true
    }
    Assert-True $refusedRoot 'volume root refusal'

    Write-Output 'Windows uninstaller isolation smoke: PASS'
} finally {
    Remove-Item -LiteralPath $testRoot -Recurse -Force -ErrorAction SilentlyContinue
}
