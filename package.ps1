# Builds the installer and the portable zip into dist. Needs Go, Node.js and Inno Setup 6.
# To release a new version, change version.txt first.
$ErrorActionPreference = 'Stop'
$version = (Get-Content "$PSScriptRoot\version.txt" -Raw).Trim()
$iscc = "$env:LOCALAPPDATA\Programs", ${env:ProgramFiles(x86)}, $env:ProgramFiles |
    ForEach-Object { Join-Path $_ 'Inno Setup 6\ISCC.exe' } | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $iscc) { throw 'Inno Setup 6 is missing. Install it with: winget install JRSoftware.InnoSetup' }

foreach ($program in 'afterboot', 'afterboot-ui') {
    Push-Location "$PSScriptRoot\cmd\$program"
    try {
        go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --file-version "$version.0" --product-version "$version.0"
        if ($LASTEXITCODE -ne 0) { throw 'Adding the icon and version failed' }
    } finally { Pop-Location }
}
& "$PSScriptRoot\build.ps1"

& $iscc /Qp "/DVersion=$version" "$PSScriptRoot\installer\afterboot.iss"
if ($LASTEXITCODE -ne 0) { throw 'Building the installer failed' }
Compress-Archive -Force -DestinationPath "$PSScriptRoot\dist\afterboot-portable-$version.zip" -Path `
    "$PSScriptRoot\bin\afterboot.exe", "$PSScriptRoot\bin\afterboot-ui.exe", "$PSScriptRoot\README.md"
Get-Item "$PSScriptRoot\dist\*$version*" | Select-Object Name, Length
