# Builds afterboot.exe and afterboot-ui.exe into bin. Needs Go and Node.js.
param([string]$OutDir = "$PSScriptRoot\bin")
$ErrorActionPreference = 'Stop'
function Invoke-Step([scriptblock]$Step) {
    & $Step
    if ($LASTEXITCODE -ne 0) { throw "Failed: $Step" }
}
Push-Location $PSScriptRoot
try {
    if (-not (Test-Path frontend\node_modules)) { Invoke-Step { npm --prefix frontend ci } }
    Invoke-Step { npm --prefix frontend run build }
    Invoke-Step { go test ./... }
    Invoke-Step { go build -trimpath -ldflags '-H=windowsgui -s -w' -o "$OutDir\afterboot.exe" ./cmd/afterboot }
    Invoke-Step { go build -trimpath -tags 'desktop,production' -ldflags '-H=windowsgui -s -w' -o "$OutDir\afterboot-ui.exe" ./cmd/afterboot-ui }
    Get-Item "$OutDir\afterboot*.exe" | Select-Object Name, Length, LastWriteTime
} finally {
    Pop-Location
}
