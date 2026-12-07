[CmdletBinding()]
param(
  [string]$OutputDirectory = (Join-Path $PSScriptRoot 'dist'),
  [string]$MakeNsisPath,
  [ValidatePattern('^\d+\.\d+\.\d+$')]
  [string]$Version = '0.18.1'
)

$ErrorActionPreference = 'Stop'

if (!$MakeNsisPath) {
  $command = Get-Command makensis.exe -CommandType Application -ErrorAction SilentlyContinue
  if ($command) {
    $MakeNsisPath = $command.Source
  } else {
    foreach ($programFiles in @(${env:ProgramFiles(x86)}, $env:ProgramFiles)) {
      if (!$programFiles) { continue }
      $candidate = Join-Path $programFiles 'NSIS\makensis.exe'
      if (Test-Path -LiteralPath $candidate -PathType Leaf) {
        $MakeNsisPath = $candidate
        break
      }
    }
  }
}
if (!$MakeNsisPath -or !(Test-Path -LiteralPath $MakeNsisPath -PathType Leaf)) {
  throw 'Install NSIS 3 or pass -MakeNsisPath with the path to makensis.exe.'
}
$compiler = (Resolve-Path -LiteralPath $MakeNsisPath).Path
$output = (New-Item -ItemType Directory -Force -Path $OutputDirectory).FullName
$app = Join-Path $output 'KazeMarketTrader.exe'
$setup = Join-Path $output 'KazeMarketTrader-Setup-x64.exe'
$script = Join-Path $PSScriptRoot 'installer\KazeMarketTrader.nsi'

& (Join-Path $PSScriptRoot 'build.ps1') -OutputPath $app
& $compiler /WX /INPUTCHARSET UTF8 "/DAPP_VERSION=$Version" "/DAPP_EXE=$app" "/DSETUP_EXE=$setup" $script
if ($LASTEXITCODE -ne 0) { throw 'Windows installer compilation failed.' }

Get-FileHash -LiteralPath $setup -Algorithm SHA256
