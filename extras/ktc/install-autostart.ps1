$ErrorActionPreference = 'Stop'
$install = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
$exe = Join-Path $install 'KtcDeskflowSwitch.exe'
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    & (Join-Path $PSScriptRoot 'build.ps1') -Install
}
$startup = [Environment]::GetFolderPath("Startup")
$path = Join-Path $startup 'KtcDeskflowSwitch.lnk'
$shell = New-Object -ComObject WScript.Shell
$link = $shell.CreateShortcut($path)
$link.TargetPath = $exe
$link.Arguments = ''
$link.WorkingDirectory = $install
$link.IconLocation = "$exe,0"
$link.Description = 'KTC Deskflow Switch - monitor and Bluetooth'
$link.Save()
if ($shell.CreateShortcut($path).TargetPath -ne $exe) { throw 'Login shortcut verification failed.' }
Write-Output "Login shortcut: $path"
Write-Output "Target: $exe"
