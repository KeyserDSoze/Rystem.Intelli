<#
.SYNOPSIS
  Installs Rystem Intelli (native Windows build) for the current user. No administrator rights.
.DESCRIPTION
  Downloads the native Windows archive from a GitHub release, verifies its SHA-256 against the
  release SHA256SUMS, and installs intelli.exe and rystem.exe into %LOCALAPPDATA%\Intelli\bin.
  An existing installation is never overwritten (use `intelli update`). PATH is changed only with
  -AddToPath. The AI runtime and model are installed later by `intelli setup`.
#>
[CmdletBinding()]
param(
    [string]$Version = '',
    [switch]$AddToPath,
    [switch]$Setup,
    [string]$FromDirectory = ''
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
if ((New-Object Security.Principal.WindowsPrincipal $identity).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Run this installer from a normal (non-elevated) PowerShell. Intelli refuses to run as Administrator.'
}
switch ($env:PROCESSOR_ARCHITECTURE) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "Unsupported CPU architecture: $env:PROCESSOR_ARCHITECTURE" }
}
$destination = Join-Path $env:LOCALAPPDATA 'Intelli\bin'
if (Test-Path -LiteralPath (Join-Path $destination 'intelli.exe')) {
    throw "Intelli is already installed in $destination; run 'intelli update' instead."
}

$work = Join-Path ([IO.Path]::GetTempPath()) ('intelli-install-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $work | Out-Null
try {
    $tagPattern = '^v0\.0\.(0|[1-9][0-9]{0,8})$'
    if ($FromDirectory) {
        # Offline/testing source: a directory holding the archive and SHA256SUMS.
        if ($Version -notmatch '^0\.0\.(0|[1-9][0-9]{0,8})$') { throw '-FromDirectory requires -Version 0.0.N' }
        $source = (Resolve-Path -LiteralPath $FromDirectory).Path
        $asset = "intelli-$Version-windows-native-$arch.zip"
        Copy-Item -LiteralPath (Join-Path $source $asset) -Destination $work
        Copy-Item -LiteralPath (Join-Path $source 'SHA256SUMS') -Destination $work
    }
    else {
        $headers = @{ Accept = 'application/vnd.github+json'; 'User-Agent' = 'Rystem.Intelli installer' }
        if ($env:INTELLI_GITHUB_TOKEN) { $headers.Authorization = "Bearer $env:INTELLI_GITHUB_TOKEN" }
        if ($Version) {
            if ($Version -notmatch '^0\.0\.(0|[1-9][0-9]{0,8})$') { throw 'Version must look like 0.0.N' }
            $tag = "v$Version"
        }
        else {
            # Highest numeric published release that ships a native Windows archive for this CPU.
            $candidates = @()
            foreach ($page in 1..10) {
                $rows = Invoke-RestMethod -Headers $headers -Uri "https://api.github.com/repos/KeyserDSoze/Rystem.Intelli/releases?per_page=100&page=$page"
                foreach ($row in $rows) {
                    if ($row.draft -or -not $row.published_at -or $row.tag_name -notmatch $tagPattern) { continue }
                    if (@($row.assets | Where-Object { $_.name -ceq "intelli-$($row.tag_name.Substring(1))-windows-native-$arch.zip" }).Count -eq 1) { $candidates += $row.tag_name }
                }
                if (@($rows).Count -lt 100) { break }
            }
            if ($candidates.Count -eq 0) { throw 'No published release contains a native Windows archive yet. Use the WSL launcher or pass -Version.' }
            $tag = ($candidates | Sort-Object { [int]($_ -split '\.')[2] } -Descending | Select-Object -First 1)
        }
        $Version = $tag.Substring(1)
        $asset = "intelli-$Version-windows-native-$arch.zip"
        $base = "https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/$tag"
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -OutFile (Join-Path $work $asset)
        Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS" -OutFile (Join-Path $work 'SHA256SUMS')
    }

    $expected = @(
        Get-Content -LiteralPath (Join-Path $work 'SHA256SUMS') | ForEach-Object {
            $parts = $_ -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[0] -match '^[A-Fa-f0-9]{64}$' -and $parts[1].TrimStart('*') -ceq $asset) { $parts[0].ToLowerInvariant() }
        }
    )
    if ($expected.Count -ne 1) { throw "SHA256SUMS must contain exactly one checksum for $asset" }
    # .NET hashing: Get-FileHash is not guaranteed to be loaded in every PowerShell session.
    $sha = [Security.Cryptography.SHA256]::Create()
    try { $actual = [BitConverter]::ToString($sha.ComputeHash([IO.File]::ReadAllBytes((Join-Path $work $asset)))).Replace('-', '').ToLowerInvariant() } finally { $sha.Dispose() }
    if ($actual -cne $expected[0]) { throw 'SHA-256 mismatch; nothing was installed.' }

    $extract = Join-Path $work 'files'
    # Windows PowerShell 5.1 needs the compression assembly loaded before ZipFile is used.
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory((Join-Path $work $asset), $extract)
    foreach ($name in 'intelli.exe', 'rystem.exe') {
        if (-not (Test-Path -LiteralPath (Join-Path $extract $name) -PathType Leaf)) { throw "The archive is missing $name" }
    }
    New-Item -ItemType Directory -Force -Path $destination | Out-Null
    Copy-Item -LiteralPath (Join-Path $extract 'intelli.exe') -Destination (Join-Path $destination 'intelli.exe')
    $alias = Join-Path $destination 'rystem.exe'
    if (Test-Path -LiteralPath $alias) { Write-Warning "$alias exists and was left unchanged." }
    else { Copy-Item -LiteralPath (Join-Path $extract 'rystem.exe') -Destination $alias }

    $installed = & (Join-Path $destination 'intelli.exe') --version
    if ($installed -ne $Version) { throw "Installed version '$installed' does not match $Version" }
    Write-Output "Installed Intelli $installed in $destination"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $parts = @(if ($userPath) { $userPath -split ';' | Where-Object { $_ } })
    if ($parts -notcontains $destination) {
        if ($AddToPath) {
            [Environment]::SetEnvironmentVariable('Path', (($parts + $destination) -join ';'), 'User')
            Write-Output 'Added the install directory to your user PATH. Open a new terminal to use intelli and rystem.'
        }
        else { Write-Output "Add $destination to your PATH (or rerun with -AddToPath) to use intelli and rystem." }
    }
    if ($Setup) { & (Join-Path $destination 'intelli.exe') setup } else { Write-Output 'Next: intelli setup' }
}
finally { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
