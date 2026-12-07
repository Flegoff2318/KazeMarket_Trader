$ErrorActionPreference = 'Stop'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\KazeMarketTrader'
$menu = Join-Path ([Environment]::GetFolderPath('Programs')) 'KazeMarket Trader.lnk'
Remove-Item $menu -Force -ErrorAction SilentlyContinue
Remove-Item (Join-Path $dest 'KazeMarketTrader.exe') -Force
Write-Host 'Application removed. Personal data retained in APPDATA.'
