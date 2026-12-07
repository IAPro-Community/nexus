[CmdletBinding()]
param([Parameter(Mandatory)][string]$Compiler)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT' -or $env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {
    throw 'Unsigned ownership fixture must run only on a disposable GitHub-hosted Windows runner.'
}
$compilerPath = (Resolve-Path -LiteralPath $Compiler).ProviderPath
$repo = Split-Path -Parent $PSScriptRoot
$build = Join-Path $env:RUNNER_TEMP "nexus-unsigned-nsis-$([Guid]::NewGuid().ToString('N'))"
try {
    New-Item -ItemType Directory -Path (Join-Path $build 'payload') | Out-Null
    Copy-Item -LiteralPath (Join-Path $repo 'packaging\windows\nexus.nsi') -Destination $build
    Copy-Item -LiteralPath (Join-Path $repo 'packaging\windows\nexus-user-path.ps1') -Destination $build
    # Test inputs are data files, never executed. Omitting the optional Desktop
    # keeps the fixture from creating a real user's Desktop shortcut.
    foreach ($name in @('nexus.exe', 'nexus-hud.exe')) {
        [IO.File]::WriteAllText((Join-Path $build "payload\$name"), "unsigned fixture payload $name")
    }
    Push-Location $build
    try {
        & $compilerPath '/V3' '.\nexus.nsi'
        if ($LASTEXITCODE -ne 0) { throw 'Unsigned fixture build failed.' }
    } finally { Pop-Location }
    $installer = Join-Path $build 'nexus-setup-Windows_x86_64.exe'
    if (-not (Test-Path -LiteralPath $installer -PathType Leaf)) { throw 'Missing fixture output.' }
    $dir = Join-Path $env:RUNNER_TEMP "nexus-shared-$([Guid]::NewGuid().ToString('N'))"
    $appKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus'
    if (Test-Path -LiteralPath $appKey) { throw 'Isolation prerequisite: a Nexus installation is already registered' }
    $envKey = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    if ($null -eq $envKey) { throw 'Cannot access the test user environment' }
    $hadPath = $envKey.GetValueNames() -contains 'Path'
    $oldKind = if ($hadPath) { $envKey.GetValueKind('Path') } else { [Microsoft.Win32.RegistryValueKind]::ExpandString }
    $oldPath = if ($hadPath) { [string]$envKey.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames) } else { '' }
    if ($oldKind -notin @([Microsoft.Win32.RegistryValueKind]::String, [Microsoft.Win32.RegistryValueKind]::ExpandString)) {
        $envKey.Dispose()
        throw 'Refusing to replace an unexpected PATH registry type.'
    }
    # Exercise more than the standard NSIS 1024-character string capacity.
    $longPrefix = (1..60 | ForEach-Object { "C:\nexus-fixture-tool-$($_)-long-segment" }) -join ';'
    $fixturePath = "$longPrefix;;$dir;"; if ($fixturePath.Length -lt 2048) { throw 'PATH fixture unexpectedly short' }
    $fixtureKind = [Microsoft.Win32.RegistryValueKind]::ExpandString
    try {
      New-Item -ItemType Directory -Path $dir | Out-Null
      $foreign = Join-Path $dir 'Uninstall.exe'
      Set-Content -LiteralPath $foreign -Value 'other tool' -NoNewline
      $hash = (Get-FileHash -LiteralPath $foreign).Hash
      $result = Start-Process -FilePath $installer -ArgumentList @('/S', "/D=$dir") -Wait -PassThru
      if ($result.ExitCode -eq 0 -or (Get-FileHash -LiteralPath $foreign).Hash -ne $hash) {
        throw 'NSIS did not reject a colliding unowned uninstaller'
      }
      if (Test-Path -LiteralPath (Join-Path $dir 'nexus.exe')) { throw 'Payload was written before collision check' }
      Remove-Item -LiteralPath $foreign
      $powerShellMarker = Join-Path $dir '.nexus-managed'
      Set-Content -LiteralPath $powerShellMarker -Value 'IAPro Nexus managed installation' -NoNewline
      $result = Start-Process -FilePath $installer -ArgumentList @('/S', "/D=$dir") -Wait -PassThru
      if ($result.ExitCode -eq 0 -or (Test-Path -LiteralPath (Join-Path $dir 'nexus.exe'))) {
        throw 'NSIS crossed the PowerShell ownership boundary'
      }
      Remove-Item -LiteralPath $powerShellMarker
      $envKey.SetValue('Path', $fixturePath, $fixtureKind)
      $result = Start-Process -FilePath $installer -ArgumentList @('/S', "/D=$dir") -Wait -PassThru
      if ($result.ExitCode -ne 0) { throw 'NSIS fixture installation failed' }
      if ((Get-ItemProperty -LiteralPath $appKey).PSObject.Properties.Name -contains 'OwnedUserPathEntry') {
        throw 'NSIS claimed an existing PATH entry'
      }
      $replaced = Join-Path $dir 'nexus-hud.exe'
      Set-Content -LiteralPath $replaced -Value 'replacement managed by another tool, with a distinct size' -NoNewline
      $hash = (Get-FileHash -LiteralPath $replaced).Hash
      $result = Start-Process -FilePath (Join-Path $dir 'Uninstall.exe') -ArgumentList '/S' -Wait -PassThru
      if ($result.ExitCode -ne 0) { throw 'NSIS fixture uninstall failed' }
      if ((Get-FileHash -LiteralPath $replaced).Hash -ne $hash -or (Test-Path -LiteralPath (Join-Path $dir 'nexus.exe'))) {
        throw 'NSIS did not preserve the replaced file while removing its original payload'
      }
      $actual = [string]$envKey.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
      if ($actual -cne $fixturePath -or $envKey.GetValueKind('Path') -ne $fixtureKind) {
        throw 'NSIS changed an unowned PATH entry or its registry type'
      }
      if (Test-Path -LiteralPath $appKey) { throw 'NSIS left fixture registration after uninstall.' }
      Remove-Item -LiteralPath $replaced
      $ownedOriginal = $longPrefix + ';;%LOCALAPPDATA%\other-tool;'
      $plain = [Microsoft.Win32.RegistryValueKind]::String
      $envKey.SetValue('Path', $ownedOriginal, $plain)
      $result = Start-Process -FilePath $installer -ArgumentList @('/S', "/D=$dir") -Wait -PassThru
      if ($result.ExitCode -ne 0 -or (Get-ItemProperty -LiteralPath $appKey).OwnedUserPathEntry -cne $dir) {
        throw 'NSIS failed to record its own added PATH entry'
      }
      $result = Start-Process -FilePath (Join-Path $dir 'Uninstall.exe') -ArgumentList '/S' -Wait -PassThru
      if ($result.ExitCode -ne 0 -or (Test-Path -LiteralPath $dir) -or (Test-Path -LiteralPath $appKey)) {
        throw 'NSIS did not clean up its owned fixture installation'
      }
      $actual = [string]$envKey.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
      if ($actual -cne $ownedOriginal -or $envKey.GetValueKind('Path') -ne $plain) {
        throw 'NSIS did not preserve unrelated PATH segments and type on cleanup'
      }
      Write-Host 'NATIVE_UNSIGNED_NSIS_OWNERSHIP_FIXTURE_PASSED'
    } finally {
      if ($hadPath) { $envKey.SetValue('Path', $oldPath, $oldKind) } else { $envKey.DeleteValue('Path', $false) }
      $envKey.Dispose()
      $registered = Get-ItemProperty -LiteralPath $appKey -ErrorAction SilentlyContinue
      if ($registered -and $registered.InstallLocation -eq $dir) { Remove-Item -LiteralPath $appKey -Recurse -Force }
      if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
    }
} finally {
    if (Test-Path -LiteralPath $build) { Remove-Item -LiteralPath $build -Recurse -Force }
}
