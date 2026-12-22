# Installs a published Intelli release on Windows as a temporary standard user, the way a user would,
# then checks the installed commands and the updater. Run on a runner that is an elevated Administrator.
param(
    [Parameter(Mandatory = $true)][string]$Version
)
$ErrorActionPreference = 'Stop'
$user = 'intelliinst'
$bytes = New-Object byte[] 18
[Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$plain = 'Aa1!' + [Convert]::ToBase64String($bytes).Replace('/', 'x').Replace('+', 'y')
$secure = ConvertTo-SecureString $plain -AsPlainText -Force
if (Get-LocalUser -Name $user -ErrorAction SilentlyContinue) { Remove-LocalUser -Name $user }
New-LocalUser -Name $user -Password $secure -PasswordNeverExpires -AccountNeverExpires | Out-Null
Add-LocalGroupMember -SID 'S-1-5-32-545' -Member $user
$work = 'C:\intelli-inst'
if (Test-Path $work) { Remove-Item -Recurse -Force $work }
New-Item -ItemType Directory -Path $work | Out-Null
Copy-Item -Path (Join-Path $PSScriptRoot 'install.ps1') -Destination $work
foreach ($d in 'home\AppData\Local', 'home\AppData\Roaming', 'home\Temp') { New-Item -ItemType Directory -Force -Path (Join-Path $work $d) | Out-Null }
icacls $work /grant "${user}:(OI)(CI)M" /T | Out-Null
$lines = @(
    '@echo off',
    "set `"USERPROFILE=$work\home`"", "set `"LOCALAPPDATA=$work\home\AppData\Local`"",
    "set `"APPDATA=$work\home\AppData\Roaming`"", "set `"TEMP=$work\home\Temp`"", "set `"TMP=$work\home\Temp`"",
    "powershell -NoProfile -ExecutionPolicy Bypass -File `"$work\install.ps1`" -Version $Version -AddToPath > `"$work\install.out.txt`" 2>&1",
    'exit /b %ERRORLEVEL%'
)
Set-Content -Path (Join-Path $work 'run.cmd') -Value ($lines -join "`r`n")
$credential = New-Object Management.Automation.PSCredential(".\$user", $secure)
try {
    $p = Start-Process -FilePath "$env:SystemRoot\System32\cmd.exe" -ArgumentList "/c `"$work\run.cmd`"" -Credential $credential -LoadUserProfile -WorkingDirectory $work -Wait -PassThru
    Get-Content (Join-Path $work 'install.out.txt') -ErrorAction SilentlyContinue | Select-Object -Last 60
    Write-Output "installer exit code: $($p.ExitCode)"
    if ($p.ExitCode -ne 0) { throw 'install.ps1 failed as a standard user' }
    $bin = Join-Path $work 'home\AppData\Local\Intelli\bin'
    foreach ($exe in 'intelli.exe', 'rystem.exe') {
        if (-not (Test-Path (Join-Path $bin $exe))) { throw "$exe was not installed" }
    }
    $check = "@echo off`r`n`"$bin\intelli.exe`" --version`r`n`"$bin\intelli.exe`" update --check`r`n`"$bin\rystem.exe`" --version`r`n"
    Set-Content -Path (Join-Path $work 'check.cmd') -Value $check
    $p2 = Start-Process -FilePath "$env:SystemRoot\System32\cmd.exe" -ArgumentList "/c `"$work\check.cmd`"" -Credential $credential -LoadUserProfile -WorkingDirectory $work -Wait -PassThru -RedirectStandardOutput (Join-Path $work 'check.out.txt') -RedirectStandardError (Join-Path $work 'check.err.txt')
    Get-Content (Join-Path $work 'check.out.txt'), (Join-Path $work 'check.err.txt') -ErrorAction SilentlyContinue
    if ($p2.ExitCode -ne 0) { throw 'installed commands failed' }
    $versions = Get-Content (Join-Path $work 'check.out.txt') | Where-Object { $_ -match '^\d+\.\d+\.\d+$' }
    if (@($versions | Where-Object { $_ -ne $Version }).Count -ne 0 -or $versions.Count -ne 2) { throw "expected intelli and rystem to report $Version, got: $versions" }
    Write-Output "OK: installed intelli and rystem $Version as a standard user"
}
finally {
    Remove-LocalUser -Name $user -ErrorAction SilentlyContinue
}
