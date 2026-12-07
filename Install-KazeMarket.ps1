$ErrorActionPreference = 'Stop'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\KazeMarketTrader'
New-Item -ItemType Directory -Force $dest | Out-Null
Copy-Item (Join-Path $PSScriptRoot 'KazeMarketTrader.exe') $dest -Force
$menu = Join-Path ([Environment]::GetFolderPath('Programs')) 'KazeMarket Trader.lnk'
$shell = New-Object -ComObject WScript.Shell
$link = $shell.CreateShortcut($menu)
$link.TargetPath = Join-Path $dest 'KazeMarketTrader.exe'
$link.WorkingDirectory = $dest
$link.Save()
Copy-Item (Join-Path $PSScriptRoot 'Uninstall-KazeMarket.ps1') $dest -Force
Write-Host 'Installed. Launch KazeMarket Trader from Start menu.'
