[CmdletBinding()]
param([switch]$Install)
$ErrorActionPreference = 'Stop'
$csc = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
if (-not (Test-Path -LiteralPath $csc)) { throw 'The x64 .NET Framework 4.x compiler is missing.' }
$source = Join-Path $PSScriptRoot 'KtcDeskflowSwitch.cs'
$dist = Join-Path $PSScriptRoot 'KtcDeskflowSwitch.exe'
$dir = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$exe = Join-Path $dir 'KtcDeskflowSwitch.exe'
$cfg = Join-Path $dir 'config.ini'
$staging = Join-Path $dir ('tray-' + [guid]::NewGuid().ToString('N') + '.exe')
New-Item -ItemType Directory -Path $dir -Force | Out-Null
try {
    & $csc /nologo /platform:x64 /target:winexe /optimize+ /r:System.dll /r:System.Drawing.dll /r:System.Windows.Forms.dll "/out:$staging" $source (Join-Path $PSScriptRoot "RemoteSession.cs") (Join-Path $PSScriptRoot "smooth\DesktopCore.cs")
    if ($LASTEXITCODE -ne 0) { throw 'Build failed. The previous version is still running.' }
    Copy-Item -LiteralPath $staging -Destination $dist -Force
    if ($Install) {
        if (-not (Test-Path -LiteralPath $cfg)) {
            Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'config.example.ini') -Destination $cfg
        }
        if (Test-Path -LiteralPath $exe) {
            $old = Get-Process -Name 'KtcDeskflowSwitch' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }
            if ($old) {
                & $staging --quit | Out-Null
                foreach ($process in $old) {
                    if (-not $process.WaitForExit(5000)) { throw 'Exit the running KTC tray application and try the install again.' }
                }
            }
            $prev = Join-Path $dir 'KtcDeskflowSwitch.previous.exe'
            if (Test-Path -LiteralPath $prev) { Remove-Item -LiteralPath $prev }
            [IO.File]::Replace($staging, $exe, $prev)
        } else {
            [IO.File]::Move($staging, $exe)
        }
        $p = Start-Process -FilePath $exe -WorkingDirectory $dir -WindowStyle Hidden -PassThru
        if ($p.WaitForExit(1000)) { throw "Tray exited with status $($p.ExitCode)" }
        Write-Output "Installed: $exe"
    }
    Write-Output "Built: $dist"
} finally {
    if (Test-Path -LiteralPath $staging) { Remove-Item -LiteralPath $staging }
}
