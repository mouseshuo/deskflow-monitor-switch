[CmdletBinding()]
param()
$ErrorActionPreference='Stop'
$stock=Join-Path $env:ProgramFiles 'Deskflow'
$app=Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$target=Join-Path $app 'Smooth'
$exe=Join-Path $PSScriptRoot 'deskflow-core.exe'
$sum=Join-Path $PSScriptRoot 'deskflow-core.sha256'
if (!(Test-Path -LiteralPath "$app\KtcDeskflowSwitch.exe" -PathType Leaf)) {throw 'Install the KTC tray first.'}
if (Test-Path -LiteralPath $target) {throw 'A Smooth installation already exists. No files changed.'}
if ((Get-Item -LiteralPath "$stock\deskflow-daemon.exe").VersionInfo.FileVersion -ne '1.27.0.0' -or
    (Get-Item -LiteralPath "$stock\Qt6Core.dll").VersionInfo.FileVersion -ne '6.11.3.0') {
    throw 'This optional core requires the x64 Deskflow 1.27.0 installation with Qt 6.11.3.'
}
if ((Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash -ne [IO.File]::ReadAllText($sum).Trim()) {
    throw 'The optional core failed its checksum check.'
}
$files=@('Qt6Core.dll','Qt6Network.dll','Qt6Gui.dll','Qt6Widgets.dll','Qt6Svg.dll','libcrypto-3-x64.dll','libssl-3-x64.dll')
foreach ($name in $files) {
    if (!(Test-Path -LiteralPath "$stock\$name" -PathType Leaf)) {throw "Missing runtime file $name"}
}
if (!(Test-Path -LiteralPath "$stock\plugins" -PathType Container)) {throw 'No Deskflow plugins were found.'}
$root=(Resolve-Path -LiteralPath $app).ProviderPath
if ((Get-Item -LiteralPath $root).Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Use a local application directory.'}
$temp=Join-Path $root ('core-install-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $temp |Out-Null
foreach ($name in $files) {Copy-Item -LiteralPath "$stock\$name" -Destination $temp}
Copy-Item -LiteralPath "$stock\plugins" -Destination $temp -Recurse
Copy-Item -LiteralPath $exe,"$PSScriptRoot\LICENSE","$PSScriptRoot\LICENSE_EXCEPTION" -Destination $temp
$version=& "$temp\deskflow-core.exe" --version
if ($LASTEXITCODE -or !($version -match '1\.27\.0\.43 \(f9db2f5d-ktc4\)')) {throw 'Core self-check failed.'}
$source=(Resolve-Path -LiteralPath $temp).ProviderPath
$dest=[IO.Path]::GetFullPath($target)
if ([IO.Path]::GetDirectoryName($source) -ne $root -or [IO.Path]::GetDirectoryName($dest) -ne $root -or
    [IO.Path]::GetFileName($source) -notmatch '^core-install-[0-9a-f]{32}$' -or [IO.Path]::GetFileName($dest) -ne 'Smooth') {
    throw 'Unexpected installation path.'
}
[IO.Directory]::Move($source,$dest)
Write-Output 'The optional core is staged. The running Deskflow session is unchanged.'
Write-Output 'To use it, close the Deskflow GUI and run .\set-engine.ps1 -Mode Smooth -Rate 125.'
