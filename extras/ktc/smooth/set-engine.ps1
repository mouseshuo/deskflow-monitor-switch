[CmdletBinding()]
param([Parameter(Mandatory)][ValidateSet('Stock','Smooth')][string]$Mode,
      [ValidateRange(60,240)][int]$Rate=125)
$ErrorActionPreference='Stop'
$app=Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$tray=Join-Path $app 'KtcDeskflowSwitch.exe'
$core=Join-Path $app 'Smooth\deskflow-core.exe'
$rateFile=Join-Path $app 'Smooth\rate.txt'
$ctl=Join-Path $PSScriptRoot 'stock.ps1'
$oldMode=if (Test-Path -LiteralPath $rateFile) {'Smooth'} else {'Stock'}
$oldRate=if ($oldMode -eq 'Smooth'){[int]([IO.File]::ReadAllText($rateFile).Trim())}else{125}
$settings=Join-Path $env:APPDATA 'Deskflow\Deskflow.conf'
foreach ($path in $tray,$ctl,$settings) {
    if (!(Test-Path -LiteralPath $path -PathType Leaf)){throw "Missing $path"}
}
if ($Mode -eq 'Smooth') {
    if (!(Test-Path -LiteralPath $core -PathType Leaf)){throw 'The optimized desktop core has not been installed.'}
    if (!((& $core --version) -match '1\.27\.0\.43 \(f9db2f5d-ktc4\)')){throw 'Unexpected desktop core version.'}
}
& $ctl -Action Status
function Wait-KtcDeskflowExit {
    for($i=0;$i -lt 60;$i++){
        if (!(Get-Process -Name deskflow-core -ErrorAction SilentlyContinue)) {return}
        Start-Sleep -Milliseconds 150
    }
    throw 'A Deskflow process is still active. No additional server was started.'
}
function Stop-KtcEngine {
    & $tray --shutdown | Out-Null
    if ($LASTEXITCODE) {throw "Tray shutdown failed ($LASTEXITCODE)"}
    if (Get-Process -Name deskflow-core -ErrorAction SilentlyContinue) {& $ctl -Action Stop}
    Wait-KtcDeskflowExit
}
function Start-KtcEngine([string]$Target,[int]$Hz) {
    if ($Target -eq 'Stock') {
        if (Test-Path -LiteralPath $rateFile){Remove-Item -LiteralPath $rateFile}
        & $ctl -Action Start
    } else {
        [IO.File]::WriteAllText($rateFile,$Hz.ToString(),[Text.Encoding]::ASCII)
    }
    Start-Process -FilePath $tray -WorkingDirectory $app -WindowStyle Hidden
    for ($i=0;$i -lt 80;$i++) {
        Start-Sleep -Milliseconds 250
        $running=@(Get-Process -Name deskflow-core -ErrorAction SilentlyContinue)
        if ($running.Count -ne 1){continue}
        $local=($running[0].Path -eq $core)
        if (($Target -eq 'Smooth') -ne $local){continue}
        if (!(Get-Process -Name KtcDeskflowSwitch -ErrorAction SilentlyContinue | Where-Object {$_.Path -eq $tray})) {continue}
        if (@([Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners() | Where-Object Port -eq 24800).Count -ge 1) {
            Write-Output "Deskflow $Target is listening, pid=$($running[0].Id)"
            return
        }
    }
    throw "Deskflow $Target failed to start"
}
if (Get-Process -Name 'deskflow' -ErrorAction SilentlyContinue) {throw 'Close the Windows Deskflow GUI before switching engines.'}
Stop-KtcEngine
try {
    Start-KtcEngine $Mode $Rate
} catch {
    $why=$_.Exception.Message
    Stop-KtcEngine
    Start-KtcEngine $oldMode $oldRate
    throw "Restored the previous configuration. $why"
}
