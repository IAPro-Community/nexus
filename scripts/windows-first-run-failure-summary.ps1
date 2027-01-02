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

    # node --test speaks TAP, not the vitest reporter format: a failing case is
    # reported as "not ok <n> - <test name>". Only a conservative identifier
    # shape is surfaced (no paths, separators, assignments or values), so a
    # dynamic test title can never leak environment data.
    $tapFailures = @(
        [regex]::Matches($plain, '(?m)^not ok \d+ - (?<name>[^\r\n]+?)\s*$') |
            ForEach-Object { $_.Groups['name'].Value } |
            Where-Object {
                $_.Length -le 80 -and
                $_ -match "^[A-Za-z0-9 _\-.,()'`]+$" -and
                $_ -notmatch '[\\:=@$]'
            } |
            Sort-Object -Unique |
            Select-Object -First 8
    )
    if ($tapFailures.Count -gt 0) {
        return ('Web test failures: ' + ($tapFailures -join ', ') + '; see private log')
    }

    # A suite that cannot even be collected (import or transform failure) names
    # the module it could not load instead of a failing case.
    $loadFailures = @(
        [regex]::Matches($plain, '(?:Failed to load|Cannot find module|Failed to resolve import)[^\r\n]*?((?:src|scripts)[/\\][A-Za-z0-9_./\\-]+\.(?:test|spec|node-test)\.(?:[cm]?js|tsx?))') |
            ForEach-Object { $_.Groups[1].Value.Replace('\', '/') } |
            Where-Object { $AllowedTests -ccontains $_ } |
            Sort-Object -Unique |
            Select-Object -First 8
    )
    if ($loadFailures.Count -gt 0) {
        return ('Web test load failures: ' + ($loadFailures -join ', ') + '; see private log')
    }

    if ($plain -match '(?m)^\s*Tests\s+(?<failed>\d+)\s+failed') {
        return ('Web test failures: ' + $Matches['failed'] + ' failed test(s); see private log')
    }
    if ($plain -match 'Unhandled (?:Error|Rejection)') {
        # Name the source file and the error class only. Both are identifiers
        # defined in the checked-out sources, never raw output.
        # Restrict the scan to the unhandled-error section: elsewhere in the log
        # every test file is mentioned, which would hide the actual culprit.
        # The matches are wrapped in an array so StrictMode never has to resolve
        # a Count property on a single Match instance.
        $markers = @([regex]::Matches($plain, 'Unhandled (?:Error|Rejection)'))
        $section = if ($markers.Count -gt 0) { $plain.Substring($markers[$markers.Count - 1].Index) } else { $plain }
        $unhandledPaths = @(
            [regex]::Matches($section, '((?:src|scripts)[/\\][A-Za-z0-9_./\\-]+\.(?:test|spec|node-test)\.(?:[cm]?js|tsx?))') |
                ForEach-Object { $_.Groups[1].Value.Replace('\', '/') } |
                Where-Object { $AllowedTests -ccontains $_ } |
                Sort-Object -Unique |
                Select-Object -First 8
        )
        # The exact source position identifies the failing statement without
        # exposing any of the surrounding code or values. The stack of an
        # unhandled error points at the source under test, not only at the
        # test file, so every tracked file under src/ and scripts/ qualifies.
        $unhandledSites = @(
            [regex]::Matches($section, '((?:src|scripts)[/\\][A-Za-z0-9_./\\-]+\.(?:ts|tsx|mts|cts|mjs|cjs|js|jsx)):\d+(?::\d+)?') |
                ForEach-Object { $_.Value.Replace('\', '/') } |
                Where-Object { $AllowedTests -ccontains (($_ -split ':')[0]) } |
                Sort-Object -Unique |
                Select-Object -First 8
        )
        $errorClass = @(
            [regex]::Matches($section, '\b(ReferenceError|TypeError|SyntaxError|RangeError|DOMException|Error)\b') |
                ForEach-Object { $_.Groups[1].Value } |
                Sort-Object -Unique |
                Select-Object -First 3
        )
        $detail = 'Web test runner reported an unhandled error'
        if ($errorClass.Count -gt 0) {
            $detail += ' (' + ($errorClass -join ', ') + ')'
        }
        # Fixed runner messages only. The raw text never leaves the private log.
        if ($section -match 'Cannot log after tests are done') {
            $detail += ' [post-test logging]'
        } elseif ($section -match 'Worker[^\r\n]{0,40}terminated') {
            $detail += ' [worker termination]'
        } elseif ($section -match 'Test timed out') {
            $detail += ' [test timeout]'
        }
        if ($unhandledPaths.Count -gt 0) {
            $detail += ' in ' + ($unhandledPaths -join ', ')
        }
        if ($unhandledSites.Count -gt 0) {
            $detail += ' at ' + ($unhandledSites -join ', ')
        }
        return $detail + '; see private log'
    }
    return 'Web tests failed; see private log'
}
