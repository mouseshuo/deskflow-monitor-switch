[CmdletBinding()]
param(
  [string]$Destination="$env:LOCALAPPDATA\KtcDeskflowSwitch\build\qt",
  [string]$Cache="$env:LOCALAPPDATA\KtcDeskflowSwitch\build\qt-dl"
)
$ErrorActionPreference='Stop'
if (Test-Path -LiteralPath $Destination){throw 'Specify a new, empty location for Qt.'}
$hashes=[ordered]@{
  qtbase='68BE61B613B963DAF206834FDCC57DD3B84BAFF3082E50679E5846CA4A7A8B86'
  qtsvg='E8C789E1A059601DD82114DD9560952891E7C8E94E1CB291166EB61D74800353'
  qttools='B519F552424D8C748ED37C6B3A7615D29A1E3920383EE8CCF9B2066998341C2C'
  qttranslations='FA6DA593EA97824C83ACAEADDBE15D51224DF5586A0609F7C2D9D8891D40C55A'
}
$base='https://download.qt.io/online/qtsdkrepository/windows_x86/desktop/qt6_6113/qt6_6113_msvc2022_64/qt.qt6.6113.win64_msvc2022_64/6.11.3-0-202610220312'
New-Item -Path $Cache -ItemType Directory -Force |Out-Null
$archives=foreach($id in $hashes.Keys) {
    $name=$id+'-Windows-Windows_11_24H2-MSVC2022-Windows-Windows_11_24H2-X86_64.7z'
    $file=Join-Path $Cache $name
    if (!(Test-Path -LiteralPath $file -PathType Leaf)) {
        & "$env:SystemRoot\System32\curl.exe" --proto '=https' --proto-redir '=https' --fail --location --retry 2 --output $file ($base + $name)
        if ($LASTEXITCODE){throw "Cannot retrieve $name from Qt"}
    }
    if ((Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash -ne $hashes[$id]) {throw "Qt checksum mismatch for $name"}
    $file
}
New-Item -ItemType Directory -Path $Destination |Out-Null
foreach($file in $archives) {
    & "$env:SystemRoot\System32\tar.exe" -xf $file -C $Destination
    if ($LASTEXITCODE) {throw "Unable to extract $file"}
}
[IO.File]::WriteAllLines((Join-Path $Destination 'bin\qt.conf'),@('[Paths]','Prefix=..'),[Text.Encoding]::ASCII)
Write-Output "Verified Qt 6.11.3 for local compilation at $Destination"
