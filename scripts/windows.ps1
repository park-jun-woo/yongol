# Run from a Windows x64 PowerShell session with Go and MinGW-w64 on PATH.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$work = Join-Path ([IO.Path]::GetTempPath()) ("yongol-" + [guid]::NewGuid().ToString('N'))
$spec = Join-Path $repo 'yongol'
$first = Join-Path $work 'seed'
$next = Join-Path $work 'release'
$exe = Join-Path $work 'yongl.exe'
$previousWorkspace = $env:GOWORK

function Invoke-YongolStep([string] $Tool, [string[]] $Arguments) {
    & $Tool @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Tool $Arguments failed ($LASTEXITCODE)" }
}

New-Item -ItemType Directory -Path $work | Out-Null
Write-Host "Build directory: $work"
Push-Location -LiteralPath $work
try {
    $env:GOWORK = 'off'
    Set-Location -LiteralPath (Join-Path $spec 'cli/custom')
    if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64' -or (go env CGO_ENABLED) -ne '1') {
        throw 'Requires Windows x64 Go with CGO enabled and a C compiler.'
    }
    Invoke-YongolStep go @('run', '-trimpath', (Join-Path $repo 'scripts/bootstrap.go'), $spec, $first)
    Set-Location -LiteralPath (Join-Path $first 'backend')
    Invoke-YongolStep go @('mod','tidy')
    $seed = Join-Path $first 'yongl.exe'
    Invoke-YongolStep go @('build','-trimpath','-o',$seed,'./cmd/yongl')
    Set-Location -LiteralPath $repo
    Invoke-YongolStep $seed @('check',$spec)
    Invoke-YongolStep $seed @('gen',$spec,$next)
    Set-Location -LiteralPath (Join-Path $next 'backend')
    Invoke-YongolStep go @('build','-trimpath','-ldflags','-s -w -extldflags=-static','-o',$exe,'./cmd/yongl')
    # Check that the portable binary starts without MinGW runtime DLLs.
    $savedPath = $env:Path
    try {
        $env:Path = "$env:SystemRoot\System32;$env:SystemRoot"
        Invoke-YongolStep $exe @('--version')
    } finally {
        $env:Path = $savedPath
    }
    Set-Location -LiteralPath $work
    Invoke-YongolStep $exe @('init','demo')
    Set-Location -LiteralPath 'demo'
    Invoke-YongolStep $exe @('check','yongol')
    Invoke-YongolStep $exe @('gen','yongol','artifacts')
    Set-Location -LiteralPath 'artifacts/backend'
    Invoke-YongolStep go @('build','-o','demo.exe','./cmd/demo')
    Invoke-YongolStep '.\demo.exe' @()
    Get-FileHash -Algorithm SHA256 -LiteralPath $exe | Format-List
} finally {
    Pop-Location
    $env:GOWORK = $previousWorkspace
}
