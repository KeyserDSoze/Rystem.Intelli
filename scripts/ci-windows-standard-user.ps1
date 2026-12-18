# GitHub's Windows runner is an elevated Administrator, and Intelli refuses to run elevated.
# This script creates a temporary standard user, runs the native acceptance there, and removes it.
param(
    [Parameter(Mandatory = $true)][string]$Binaries,   # directory with intelli.exe and *.test.exe
    [string]$Model = '',                               # when set, also run the real-model tests
    [string[]]$BenchmarkModels = @()                   # planner benchmark per model: evidence only, never a gate
)
$ErrorActionPreference = 'Stop'
$Binaries = (Resolve-Path -LiteralPath $Binaries).Path
$user = 'intellici'
$bytes = New-Object byte[] 18
[Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$plain = 'Aa1!' + [Convert]::ToBase64String($bytes).Replace('/', 'x').Replace('+', 'y')
$secure = ConvertTo-SecureString $plain -AsPlainText -Force
if (Get-LocalUser -Name $user -ErrorAction SilentlyContinue) { Remove-LocalUser -Name $user }
New-LocalUser -Name $user -Password $secure -PasswordNeverExpires -AccountNeverExpires | Out-Null
Add-LocalGroupMember -SID 'S-1-5-32-545' -Member $user   # Users, not Administrators
$work = 'C:\intelli-ci'
if (Test-Path $work) { Remove-Item -Recurse -Force $work }
New-Item -ItemType Directory -Path $work | Out-Null
Copy-Item -Path (Join-Path $Binaries '*') -Destination $work -Recurse
foreach ($d in 'home', 'home\AppData\Local', 'home\AppData\Roaming', 'home\Temp') { New-Item -ItemType Directory -Force -Path (Join-Path $work $d) | Out-Null }

# The child inherits the administrator's environment; give it its own profile directories.
$envLines = @('@echo off',
    'set "USERPROFILE=C:\intelli-ci\home"', 'set "HOME=C:\intelli-ci\home"',
    'set "LOCALAPPDATA=C:\intelli-ci\home\AppData\Local"', 'set "APPDATA=C:\intelli-ci\home\AppData\Roaming"',
    'set "TEMP=C:\intelli-ci\home\Temp"', 'set "TMP=C:\intelli-ci\home\Temp"',
    'set "PATH=%SystemRoot%\System32;%SystemRoot%;%SystemRoot%\System32\WindowsPowerShell\v1.0;C:\intelli-ci"')
Set-Content -Path (Join-Path $work 'env.cmd') -Value ($envLines -join "`r`n")
function New-Step([string]$name, [string[]]$commands) {
    Set-Content -Path (Join-Path $work "$name.cmd") -Value ((@('@echo off', 'call env.cmd') + $commands) -join "`r`n")
}
$steps = @()
New-Step 'version' @('intelli.exe --version');                    $steps += 'version'
New-Step 'doctor' @('intelli.exe doctor');                        $steps += 'doctor'
New-Step 'not-elevated' @('whoami /groups | findstr /C:"Mandatory Label\High Mandatory Level" >nul && exit /b 1', 'exit /b 0'); $steps += 'not-elevated'
New-Step 'unit-infrastructures' @('infrastructures.test.exe -test.v -test.count=1'); $steps += 'unit-infrastructures'
New-Step 'unit-cli' @('cli.test.exe -test.v -test.count=1');      $steps += 'unit-cli'
if ($Model) {
    'y', 'y' | Set-Content -Path (Join-Path $work 'yes.txt')
    New-Step 'setup' @("intelli.exe setup $Model < yes.txt"); $steps += 'setup'
    New-Step 'real-model' @("set INTELLI_REAL_MODEL=$Model", 'infrastructures.test.exe -test.v -test.count=1 -test.timeout=25m "-test.run=^(TestRealModelDryRun|TestCachedModelOffline|TestRealModelSummary)$"'); $steps += 'real-model'
}
$evidence = @()
foreach ($m in $BenchmarkModels) {
    New-Step "benchmark-$m" @("intelli.exe benchmark --model $m --repeat 2 < yes.txt")
    $steps += "benchmark-$m"; $evidence += "benchmark-$m"
}
if ($BenchmarkModels.Count -gt 0 -and -not (Test-Path (Join-Path $work 'yes.txt'))) { 'y', 'y' | Set-Content -Path (Join-Path $work 'yes.txt') }
icacls $work /grant "${user}:(OI)(CI)M" /T | Out-Null
$credential = New-Object Management.Automation.PSCredential(".\$user", $secure)
$exit = 0
try {
    foreach ($name in $steps) {
        $out = Join-Path $work "$name.out.txt"
        $err = Join-Path $work "$name.err.txt"
        Write-Output "::group::$name"
        $p = Start-Process -FilePath "$env:SystemRoot\System32\cmd.exe" -ArgumentList "/c $name.cmd" -Credential $credential -LoadUserProfile -WorkingDirectory $work -RedirectStandardOutput $out -RedirectStandardError $err -Wait -PassThru
        Get-Content $out -ErrorAction SilentlyContinue | Select-Object -Last 80
        $failed = Select-String -Path $out -Pattern '^\s*--- FAIL|^panic:|^FAIL\s' -Context 8, 2 -ErrorAction SilentlyContinue
        if ($failed) { Write-Output '--- failure details ---'; $failed | ForEach-Object { $_.ToString() } | Select-Object -First 80 }
        Get-Content $err -ErrorAction SilentlyContinue | Select-Object -Last 40
        Write-Output "exit code: $($p.ExitCode)"
        Write-Output '::endgroup::'
        if ($p.ExitCode -ne 0 -and $evidence -contains $name) { Write-Output "::warning::$name scored below 100% (evidence, not a gate)" }
        elseif ($p.ExitCode -ne 0) { $exit = 1; Write-Output "::error::step $name exited $($p.ExitCode)" }
    }
}
finally {
    Remove-LocalUser -Name $user -ErrorAction SilentlyContinue
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
exit $exit
