$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:CGO_ENABLED='0'
$env:GOOS='windows'
$env:GOARCH='amd64'
go build -trimpath -ldflags '-H=windowsgui' -o KazeMarketTrader.exe .
if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
Get-FileHash KazeMarketTrader.exe -Algorithm SHA256
