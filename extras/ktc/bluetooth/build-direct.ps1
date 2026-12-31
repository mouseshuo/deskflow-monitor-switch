[CmdletBinding()]
param([string]$Output)
$ErrorActionPreference = 'Stop'
$root = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
if (!$Output) { $Output = Join-Path $root 'build\radio\KtcDirect.exe' }
$outDir = Split-Path -Parent $Output
if ($outDir) { New-Item -ItemType Directory -Path $outDir -Force | Out-Null }
$fx = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319'
$kits = Join-Path ([Environment]::GetFolderPath('ProgramFilesX86')) 'Windows Kits\10\UnionMetadata'
$sdk = Get-ChildItem -LiteralPath $kits -Directory | Where-Object {
    $_.Name -match '^\d+\.\d+\.\d+\.\d+$' -and (Test-Path -LiteralPath (Join-Path $_.FullName 'Windows.winmd'))
} | Sort-Object { [Version]$_.Name } -Descending | Select-Object -First 1
if (!$sdk) {throw 'Windows 10 or 11 SDK is required.'}
$refs = @("/r:$($sdk.FullName)\Windows.winmd")
foreach ($n in 'System.Runtime.WindowsRuntime','System.Runtime','System.Runtime.InteropServices.WindowsRuntime','System.Collections','System.Threading.Tasks') {
    $refs += "/r:$fx\$n.dll"
}
& "$fx\csc.exe" /nologo /optimize+ /platform:x64 /target:winexe @refs "/out:$Output" (Join-Path $PSScriptRoot 'KtcDirect.cs')
if ($LASTEXITCODE) {throw 'KTC Direct build failed'}
Write-Output "Staged $Output. The active Bluetooth session has not been changed."
