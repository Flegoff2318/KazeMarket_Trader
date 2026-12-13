[CmdletBinding()]
param([string]$OutputPath = (Join-Path $PSScriptRoot 'KazeMarketTrader.exe'))

$ErrorActionPreference = 'Stop'
$output = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputPath)
$env:CGO_ENABLED='0'
$env:GOOS='windows'
$env:GOARCH='amd64'
Push-Location $PSScriptRoot
try {
  go build -trimpath -ldflags '-H=windowsgui' -o $output .
  if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
  Get-FileHash -LiteralPath $output -Algorithm SHA256
} finally {
  Pop-Location
}
