[CmdletBinding()]
param([switch]$PrepareOnly)
$ErrorActionPreference='Stop'
$root=Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch\Bluetooth'
$exe=Join-Path $root 'KtcDirect.exe'
$pair=Join-Path $root 'pair.conf'
$choice=Join-Path $root 'direct.conf'
$flag=Join-Path $root 'direct.enabled'
if (Test-Path -LiteralPath $pair){throw 'Pairing already exists. No files were changed.'}
if (Test-Path -LiteralPath $choice){throw 'An existing radio configuration was found. No files were changed.'}
if (Test-Path -LiteralPath $exe){throw 'An existing transport was found. No files were changed.'}
$binary=Join-Path $PSScriptRoot 'KtcDirect.exe'
if (!(Test-Path -LiteralPath $binary -PathType Leaf)){throw 'Place the compiled KtcDirect.exe beside this script.'}
New-Item -ItemType Directory -Path $root -Force |Out-Null
$random=New-Object byte[] 32
$rng=[Security.Cryptography.RandomNumberGenerator]::Create()
try {
    $rng.GetBytes($random)
    $contents=[guid]::NewGuid().ToString() + [char]10 + [Convert]::ToBase64String($random) + [char]10
    $f=[IO.File]::Open($pair,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
    try {
        $data=[Text.Encoding]::ASCII.GetBytes($contents)
        $f.Write($data,0,$data.Length)
    } finally {$f.Dispose()}
} finally {
    [Array]::Clear($random,0,$random.Length)
    $rng.Dispose()
}
Copy-Item -LiteralPath $binary -Destination $exe
[IO.File]::WriteAllText($flag,"on",[Text.Encoding]::ASCII)
if ($PrepareOnly){Write-Output 'Prepared private Windows pairing. Start KtcDirect later to allocate a channel.';return}
$p=Start-Process -FilePath $exe -WorkingDirectory $root -WindowStyle Hidden -PassThru
for ($n=0;$n -lt 50;$n++){
    if ($p.HasExited){throw 'KtcDirect could not start. Check the paired Bluetooth adapter and direct.log.'}
    if (Test-Path -LiteralPath $choice){break}
    Start-Sleep -Milliseconds 200
}
if (!(Test-Path -LiteralPath $choice)){throw 'Waiting for a Bluetooth radio. Check direct.log.'}
Write-Output "Transfer pair.conf and direct.conf privately from $root to your other computer."
Write-Output 'The key is private. Do not attach it to bug reports or commit it to Git.'
