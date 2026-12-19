param(
    [Parameter(Mandatory = $true)][string]$Version,
    [Parameter(Mandatory = $true)][string]$ReleaseDirectory,
    [Parameter(Mandatory = $true)][string]$OutputDirectory,
    [ValidateSet('Native', 'Wsl')][string]$Flavor = 'Native'
)
$ErrorActionPreference = 'Stop'

if ($Version -notmatch '^0\.0\.(0|[1-9][0-9]{0,8})$') {
    throw 'Version must match 0.0.N.'
}
$ReleaseDirectory = (Resolve-Path -LiteralPath $ReleaseDirectory).Path
if (-not (Test-Path -LiteralPath (Join-Path $ReleaseDirectory 'SHA256SUMS') -PathType Leaf)) {
    throw 'Release SHA256SUMS is missing.'
}
$asset = if ($Flavor -eq 'Native') { "intelli-$Version-windows-native-amd64.zip" } else { "intelli-$Version-windows-amd64.zip" }
$archive = Join-Path $ReleaseDirectory $asset
if (-not (Test-Path -LiteralPath $archive -PathType Leaf)) {
    throw "Release asset is missing: $asset"
}
$matching = @(
    Get-Content -LiteralPath (Join-Path $ReleaseDirectory 'SHA256SUMS') |
        ForEach-Object {
            $parts = $_ -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[0] -match '^[A-Fa-f0-9]{64}$' -and $parts[1].TrimStart('*') -ceq $asset) {
                $parts[0].ToLowerInvariant()
            }
        }
)
if ($matching.Count -ne 1) { throw 'Release must contain exactly one checksum for the Windows x64 archive.' }
$actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -cne $matching[0]) { throw 'Windows archive SHA-256 does not match SHA256SUMS.' }

$template = Join-Path $PSScriptRoot '..\packaging\windows\chocolatey\rystem-intelli.nuspec'
$template = (Resolve-Path -LiteralPath $template).Path
$work = Join-Path ([IO.Path]::GetTempPath()) ("rystem-intelli-choco-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $work | Out-Null
try {
    $tools = Join-Path $work 'tools'
    New-Item -ItemType Directory -Path $tools | Out-Null
    Expand-Archive -LiteralPath $archive -DestinationPath $tools
    foreach ($name in @('intelli.exe', 'rystem.exe')) {
        if (-not (Test-Path -LiteralPath (Join-Path $tools $name) -PathType Leaf)) {
            throw "Windows archive is missing $name."
        }
    }
    $intelliHash = (Get-FileHash -LiteralPath (Join-Path $tools 'intelli.exe') -Algorithm SHA256).Hash
    $rystemHash = (Get-FileHash -LiteralPath (Join-Path $tools 'rystem.exe') -Algorithm SHA256).Hash
    if ($intelliHash -cne $rystemHash) { throw 'intelli.exe and rystem.exe must be identical launcher builds.' }

    if ($Flavor -eq 'Native') {
        $title = 'Rystem Intelli'
        $summary = 'Local-first administration agent: intelli and rystem commands for Windows, macOS and Linux.'
        $description = 'Native Windows build of Rystem Intelli (intelli and rystem commands). It runs as a normal user, refuses to run elevated, and writes PowerShell or cmd scripts for review. The local AI runtime and model are downloaded later by running intelli setup; this package does not bundle them. Experimental.'
    }
    else {
        $title = 'Rystem Intelli - WSL 2 launcher'
        $summary = 'Launches the Linux Intelli CLI from Windows using WSL 2.'
        $description = 'Windows command launchers for Rystem Intelli running inside an explicitly installed Ubuntu distribution on WSL 2. This package does not install WSL, Ubuntu, the Linux CLI, its AI runtime, or model weights. This is not native Windows administration support.'
    }
    $nuspec = (Get-Content -LiteralPath $template -Raw).Replace('__VERSION__', $Version).Replace('__TITLE__', $title).Replace('__SUMMARY__', $summary).Replace('__DESCRIPTION__', $description)
    $nuspecPath = Join-Path $work 'rystem-intelli.nuspec'
    [IO.File]::WriteAllText($nuspecPath, $nuspec, [Text.UTF8Encoding]::new($false))
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
    New-Item -ItemType Directory -Force -Path $OutputDirectory | Out-Null
    $package = Join-Path $OutputDirectory "rystem-intelli.$Version.nupkg"
    if (Test-Path -LiteralPath $package) { throw "Refusing to overwrite existing package: $package" }
    # choco pack writes the complete OPC package (content types, relationships, core properties) that the
    # community repository requires; a plain zip of the files is rejected with 'Package does not contain a manifest'.
    if (-not (Get-Command choco -ErrorAction SilentlyContinue)) { throw 'Chocolatey (choco) is required to build the package.' }
    Push-Location $work
    try { choco pack $nuspecPath --out $OutputDirectory --limit-output | Out-Null; if ($LASTEXITCODE -ne 0) { throw "choco pack failed with exit $LASTEXITCODE." } }
    finally { Pop-Location }
    if (-not (Test-Path -LiteralPath $package -PathType Leaf)) { throw "choco pack did not create $package." }
    $check = [IO.Compression.ZipFile]::OpenRead($package)
    try {
        $entries = @($check.Entries | ForEach-Object FullName)
        foreach ($required in @('rystem-intelli.nuspec', 'tools/intelli.exe', 'tools/rystem.exe', '_rels/.rels', '[Content_Types].xml')) {
            if ($entries -cnotcontains $required) { throw "Chocolatey package is missing $required." }
        }
    }
    finally { $check.Dispose() }
    Write-Output $package
}
finally {
    Remove-Item -LiteralPath $work -Recurse -Force
}
