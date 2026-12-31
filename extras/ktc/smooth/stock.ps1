[CmdletBinding()]
param([ValidateSet('Status','Stop','Start')][string]$Action='Status')
$ErrorActionPreference = 'Stop'
# Same local management messages as Deskflow's GUI. No changes to the Windows service.
$daemon = Join-Path $env:ProgramFiles 'Deskflow\deskflow-daemon.exe'
$settings = Join-Path $env:APPDATA 'Deskflow\Deskflow.conf'
if (!(Test-Path -LiteralPath $settings -PathType Leaf)) { throw 'No existing Deskflow configuration' }
$version = (Get-Item -LiteralPath $daemon).VersionInfo.FileVersion
if ($version -ne '1.27.0.0') { throw 'This helper supports Deskflow 1.27.0 only. Use the Deskflow GUI for other versions.' }
$pipe = [IO.Pipes.NamedPipeClientStream]::new('.', 'deskflow-daemon', [IO.Pipes.PipeDirection]::InOut,[IO.Pipes.PipeOptions]::Asynchronous)
function Invoke-DeskflowMessage([string]$Text) {
    $msg = [Text.Encoding]::UTF8.GetBytes($Text + [char]10)
    $pipe.Write($msg,0,$msg.Length)
    $pipe.Flush()
    $read = $reader.ReadLineAsync()
    if (-not $read.Wait(3000)) { throw 'Deskflow did not answer' }
    return $read.Result
}
try {
    $pipe.Connect(1500)
    $reader = [IO.StreamReader]::new($pipe,[Text.Encoding]::UTF8)
    $hello = Invoke-DeskflowMessage "hello=$version+"
    if ($hello -like "versionMismatch=$version+*") {
        $remote = $hello.Substring('versionMismatch='.Length)
        if ($remote -notmatch '^1\.27\.0\.0\+[0-9a-fA-F]{7,40}$') { throw 'Unexpected Deskflow version' }
        $hello = Invoke-DeskflowMessage "hello=$remote"
    }
    if ($hello -notlike "hello=$version+*") { throw "Unexpected Deskflow daemon response $hello" }
    Write-Output "Deskflow service $hello"
    if ($Action -eq 'Stop') {
        if ((Invoke-DeskflowMessage 'stop') -ne 'ok') { throw 'Deskflow declined to stop' }
    } elseif ($Action -eq 'Start') {
        if (Get-Process -Name 'deskflow-core' -ErrorAction SilentlyContinue) { throw 'A Deskflow core is already running.' }
        if ((Invoke-DeskflowMessage ("configFile="+$settings.Replace('\','/'))) -ne 'ok') { throw 'Deskflow did not accept the current settings file' }
        if ((Invoke-DeskflowMessage 'start') -ne 'ok') { throw 'Deskflow declined to start' }
    } elseif ((Invoke-DeskflowMessage 'noop') -ne 'ok') { throw 'Deskflow is unresponsive' }
} finally {
    if ($reader) { $reader.Dispose() }
    $pipe.Dispose()
}
Write-Output "$Action OK"
