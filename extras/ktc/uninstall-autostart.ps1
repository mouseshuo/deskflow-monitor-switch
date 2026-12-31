$ErrorActionPreference = 'Stop'
$path = Join-Path ([Environment]::GetFolderPath('Startup')) 'KtcDeskflowSwitch.lnk'
if (Test-Path -LiteralPath $path) {
    $shell = New-Object -ComObject WScript.Shell
    $target = $shell.CreateShortcut($path).TargetPath
    if ([IO.Path]::GetFileName($target) -ne 'KtcDeskflowSwitch.exe') { throw 'Unexpected shortcut target.' }
    Remove-Item -LiteralPath $path
}
Write-Output 'KTC login shortcut disabled. The current session is unchanged.'
