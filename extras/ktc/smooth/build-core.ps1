[CmdletBinding()]
param(
    [string]$Qt = "$env:LOCALAPPDATA\KtcDeskflowSwitch\build\qt",
    [string]$OpenSSL = $env:OPENSSL_ROOT_DIR,
    [string]$BuildDirectory,
    [string]$VS
)
$ErrorActionPreference = 'Stop'
$homeDir = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
if (!$BuildDirectory) {
    $BuildDirectory = Join-Path $homeDir ('build\rebuild-' + [DateTime]::Now.ToString('yyyyMMdd-HHmmss'))
}
if (Test-Path -LiteralPath $BuildDirectory) {throw 'Provide an unused build directory.'}
if (!(Test-Path -LiteralPath $Qt) -and !$PSBoundParameters.ContainsKey('Qt')) {
    & "$PSScriptRoot\prepare-qt.ps1" -Destination $Qt
}
$Qt=(Resolve-Path -LiteralPath $Qt).Path
if (!$OpenSSL) { throw "Pass -OpenSSL with the root directory of OpenSSL 3 development files." }
$OpenSSL=(Resolve-Path -LiteralPath $OpenSSL).Path
if (!$VS) {
    $discover = Join-Path ([Environment]::GetFolderPath('ProgramFilesX86')) 'Microsoft Visual Studio\Installer\vswhere.exe'
    $VS = & $discover -latest -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
}
if (!$VS) { throw 'Visual Studio C++ Build Tools not found' }
Import-Module "$VS\Common7\Tools\Microsoft.VisualStudio.DevShell.dll"
Enter-VsDevShell -VsInstallPath $VS -SkipAutomaticLocation -DevCmdArguments '-no_logo -arch=x64 -host_arch=x64'
$tools = "$VS\Common7\IDE\CommonExtensions\Microsoft\CMake"
$env:Path = "$Qt\bin;$tools\CMake\bin;$tools\Ninja;$env:Path"
$stock = Join-Path $env:ProgramFiles 'Deskflow'
if ((Get-Item "$stock\Qt6Core.dll").VersionInfo.FileVersion -ne (Get-Item "$Qt\bin\Qt6Core.dll").VersionInfo.FileVersion) {
    throw 'Use the same Qt version as the installed Deskflow runtime.'
}
foreach ($file in "$Qt\bin\windeployqt.exe", "$OpenSSL\lib\libcrypto.lib", "$OpenSSL\lib\libssl.lib", "$OpenSSL\include\openssl\ssl.h") {
    if (!(Test-Path -LiteralPath $file)){throw "Missing dependency $file"}
}
New-Item -ItemType Directory -Path $BuildDirectory | Out-Null
$BuildDirectory = (Resolve-Path -LiteralPath $BuildDirectory).Path
$src = Join-Path $BuildDirectory 'deskflow'
$out = Join-Path $BuildDirectory 'out'
$bin = Join-Path $out 'bin'
& python (Join-Path $PSScriptRoot 'unpack.py') $src
if ($LASTEXITCODE) {throw 'Deskflow source validation failed'}
& git -C $src apply --no-index --check "$PSScriptRoot\deskflow-ktc.patch"
if ($LASTEXITCODE) {throw 'Unexpected Deskflow source revision'}
& git -C $src apply --no-index "$PSScriptRoot\deskflow-ktc.patch"
if ($LASTEXITCODE) {throw 'Patch failed'}
Copy-Item -LiteralPath "$PSScriptRoot\RemoteMotion.h" -Destination "$src\src\lib\server"
Push-Location $BuildDirectory
try {
    & cl.exe /nologo /std:c++20 /EHsc /O2 /W4 "/I$src\src\lib\server" /Fe:MotionTests.exe "$PSScriptRoot\MotionTests.cpp"
    if ($LASTEXITCODE) {throw 'Motion test compilation failed'}
    & .\MotionTests.exe
    if ($LASTEXITCODE) {throw 'Motion test failed'}
    & cmake -S $src -B $out -G Ninja -DCMAKE_BUILD_TYPE=Release "-DCMAKE_PREFIX_PATH=$Qt" -DBUILD_TESTS=OFF -DBUILD_INSTALLER=OFF "-DOPENSSL_ROOT_DIR=$OpenSSL" "-DOPENSSL_INCLUDE_DIR=$OpenSSL/include" "-DOPENSSL_SSL_LIBRARY=$OpenSSL/lib/libssl.lib" "-DOPENSSL_CRYPTO_LIBRARY=$OpenSSL/lib/libcrypto.lib" '-DCMAKE_CXX_FLAGS=/utf-8 /EHsc /GR /DOPENSSL_NO_FILENAMES'
    if ($LASTEXITCODE) {throw 'CMake configuration failed'}
    & cmake --build $out --target deskflow-core --parallel 6 > "$BuildDirectory\compile.log"
    if ($LASTEXITCODE) {Get-Content "$BuildDirectory\compile.log" -Tail 25; throw 'Deskflow build failed'}
    foreach ($file in 'Qt6Core.dll','Qt6Network.dll','Qt6Gui.dll','Qt6Widgets.dll','Qt6Svg.dll','libcrypto-3-x64.dll','libssl-3-x64.dll') {
        Copy-Item -LiteralPath (Join-Path $stock $file) -Destination $bin
    }
    Copy-Item -LiteralPath "$stock\plugins" -Destination $bin -Recurse
    Copy-Item -LiteralPath "$src\LICENSE" -Destination $bin
    Copy-Item -LiteralPath "$src\LICENSES\LicenseRef-OpenSSL-Exception.txt" -Destination "$bin\LICENSE_EXCEPTION"
    $report = & "$bin\deskflow-core.exe" --version
    if ($LASTEXITCODE -or !($report -match '1\.27\.0\.43 \(f9db2f5d-ktc4\)')) {throw 'Unexpected core version'}
    $report
    Write-Output "Staged in $bin. The running installation has not been modified."
} finally { Pop-Location }
