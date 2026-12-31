$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$exe = Join-Path $dir 'KtcDeskflowSwitch.exe'
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    & (Join-Path $PSScriptRoot 'build.ps1') -Install
} else {
    Start-Process -FilePath $exe -WorkingDirectory $dir -WindowStyle Hidden
}
