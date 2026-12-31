[CmdletBinding()]
param([switch]$Login)
$ErrorActionPreference='Stop'
$dir=Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$exe=Join-Path $dir 'KtcDeskflowSwitch.exe'
$ini=Join-Path $dir 'config.ini'
if ((Test-Path -LiteralPath $exe) -or (Test-Path -LiteralPath $ini)){
    throw 'An installation already exists. This installer only handles first setup.'
}
if(!(Test-Path -LiteralPath "$PSScriptRoot\KtcDeskflowSwitch.exe" -PathType Leaf)){
    throw 'Build the tray or download the KTC kit first.'
}
New-Item -ItemType Directory -Path $dir -Force |Out-Null
Copy-Item -LiteralPath "$PSScriptRoot\config.example.ini" -Destination $ini
Copy-Item -LiteralPath "$PSScriptRoot\KtcDeskflowSwitch.exe" -Destination $exe
if($Login){& "$PSScriptRoot\install-autostart.ps1"}
Write-Output "Edit $ini before launching $exe. Automatic DDC switching is disabled until you enable it."
