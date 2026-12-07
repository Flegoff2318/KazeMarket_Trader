param([string]$Destination = (Join-Path $env:USERPROFILE 'KazeMarketPortableBackups'))
$ErrorActionPreference = 'Stop'
$src = Join-Path $env:APPDATA 'KazeMarketTrader'
$target = Join-Path $Destination (Get-Date -Format 'yyyyMMdd-HHmmss-fff')
New-Item -ItemType Directory -Path $target -Force | Out-Null
foreach ($name in @('portfolio','wishlist','tracked','preferences')) {
  foreach ($suffix in @('.json','.json.bak')) {
    $file = Join-Path $src ($name + $suffix)
    if (Test-Path -LiteralPath $file) { Copy-Item -LiteralPath $file -Destination $target }
  }
}
Get-ChildItem -LiteralPath $target -File | Get-FileHash -Algorithm SHA256 | Select-Object Hash, @{Name='File';Expression={Split-Path $_.Path -Leaf}} | ConvertTo-Json | Set-Content (Join-Path $target 'manifest.json') -Encoding UTF8
Write-Host "Local JSON backup: $target"
