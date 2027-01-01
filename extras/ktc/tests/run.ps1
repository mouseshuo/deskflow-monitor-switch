$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
$dir=Join-Path ([IO.Path]::GetTempPath()) ("ktc-test-" + [guid]::NewGuid().ToString('N'))
New-Item -Path $dir -ItemType Directory | Out-Null
$exe=Join-Path $dir 'SwitchTests.exe'
try {
    $csc=Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
    & $csc /nologo /target:exe /main:SwitchTests /platform:x64 /r:System.dll /r:System.Windows.Forms.dll /r:System.Drawing.dll "/out:$exe" (Join-Path $root 'KtcDeskflowSwitch.cs') (Join-Path $root 'RemoteSession.cs') (Join-Path $root 'smooth\DesktopCore.cs') (Join-Path $PSScriptRoot 'SwitchTests.cs')
    if ($LASTEXITCODE -ne 0) {throw 'Test compilation failed'}
    & $exe $dir
    if ($LASTEXITCODE -ne 0) {throw 'Tests failed'}
} finally {
    foreach ($name in 'SwitchTests.exe','deskflow.log','config.ini'){
        $path=Join-Path $dir $name
        if(Test-Path -LiteralPath $path){Remove-Item -LiteralPath $path}
    }
    if((Get-ChildItem -LiteralPath $dir -Force | Measure-Object).Count -eq 0){Remove-Item -LiteralPath $dir}
}
