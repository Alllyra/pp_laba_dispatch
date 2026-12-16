$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    New-Item -ItemType Directory -Force coverage | Out-Null
    go vet ./...
    if ($LASTEXITCODE) { throw 'go vet failed' }
    go test -count=1 '-coverprofile=coverage/all.out' ./...
    if ($LASTEXITCODE) { throw 'tests failed' }
    Get-Content coverage/all.out | Where-Object { $_ -notmatch '^sdn/api/' } | Set-Content -Encoding ascii coverage/hand.out
    foreach ($name in 'all','hand') {
        Write-Output $name
        go tool cover "-func=coverage/$name.out" | Select-Object -Last 1
        go tool cover "-html=coverage/$name.out" "-o=coverage/$name.html"
        if ($LASTEXITCODE) { throw 'coverage failed' }
    }
} finally { Pop-Location }
