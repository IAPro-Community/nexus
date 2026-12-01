# Report only identifiers defined in test source. Never expose raw stderr.
function Get-NexusGoFailureSummary {
    param([AllowEmptyString()][string]$RawDiagnostics = '')

    $testNames = @(
        [regex]::Matches($RawDiagnostics, '(?m)^[ \t]*--- FAIL:\s+(Test[A-Za-z_][A-Za-z0-9_]*)\b') |
            ForEach-Object { $_.Groups[1].Value } |
            Sort-Object -Unique |
            Select-Object -First 8
    )
    if ($testNames.Count -gt 0) {
        return ('Go test failures: ' + ($testNames -join ', ') + '; see private log')
    }
    if ($RawDiagnostics -match 'panic:\s+test timed out') {
        return 'Go test timed out; see private log'
    }
    return 'Go test failed; see private log'
}

# Only report test paths that are in the checked-out source allowlist.
# Never print assertion messages, titles, raw output or absolute paths.
function Get-NexusWebFailureSummary {
    param([AllowEmptyString()][string]$RawDiagnostics = '', [string[]]$AllowedTests = @())

    $plain = [regex]::Replace($RawDiagnostics, '\x1b\[[0-9;]*[A-Za-z]', '')
    $paths = @(
        [regex]::Matches($plain, '(?m)^[ \t]*(?:FAIL[ \t]+|test at[ \t]+)((?:src|scripts)[/\\][A-Za-z0-9_./\\-]+\.(?:test|spec|node-test)\.(?:[cm]?js|tsx?))(?=[:\s>]|$)') |
            ForEach-Object { $_.Groups[1].Value.Replace('\', '/') } |
            Where-Object { $AllowedTests -ccontains $_ } |
            Sort-Object -Unique |
            Select-Object -First 8
    )
    if ($paths.Count -gt 0) {
        return ('Web test failures: ' + ($paths -join ', ') + '; see private log')
    }
    return 'Web tests failed; see private log'
}
