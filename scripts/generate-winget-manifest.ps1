param(
    [Parameter(Mandatory = $true)][string]$Version,
    [Parameter(Mandatory = $true)][string]$ReleaseDirectory,
    [Parameter(Mandatory = $true)][string]$OutputDirectory,
    [Parameter(Mandatory = $true)][string]$License,
    [ValidateSet('Native', 'Wsl')][string]$Flavor = 'Native'
)
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^0\.0\.(0|[1-9][0-9]{0,8})$') { throw 'Version must match 0.0.N.' }
if ([string]::IsNullOrWhiteSpace($License) -or $License.Contains("`n") -or $License.Contains("`r")) {
    throw 'Provide the exact single-line license value approved for the project.'
}
$ReleaseDirectory = (Resolve-Path -LiteralPath $ReleaseDirectory).Path
$sumsPath = Join-Path $ReleaseDirectory 'SHA256SUMS'
if (-not (Test-Path -LiteralPath $sumsPath -PathType Leaf)) { throw 'Release SHA256SUMS is missing.' }

function Quote-Yaml([string]$Value) { return "'" + $Value.Replace("'", "''") + "'" }
function Get-VerifiedAsset([string]$Architecture, [string]$AssetArchitecture) {
    $asset = if ($Flavor -eq 'Native') { "intelli-$Version-windows-native-$AssetArchitecture.zip" } else { "intelli-$Version-windows-$AssetArchitecture.zip" }
    $archive = Join-Path $ReleaseDirectory $asset
    if (-not (Test-Path -LiteralPath $archive -PathType Leaf)) { throw "Release asset is missing: $asset" }
    $matching = @(
        Get-Content -LiteralPath $sumsPath | ForEach-Object {
            $parts = $_ -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[0] -match '^[A-Fa-f0-9]{64}$' -and $parts[1].TrimStart('*') -ceq $asset) { $parts[0].ToLowerInvariant() }
        }
    )
    if ($matching.Count -ne 1) { throw "Release must contain exactly one checksum for $asset." }
    $actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -cne $matching[0]) { throw "SHA-256 mismatch for $asset." }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [IO.Compression.ZipFile]::OpenRead($archive)
    try {
        foreach ($name in @('intelli.exe', 'rystem.exe')) {
            if (@($zip.Entries | ForEach-Object FullName) -cnotcontains $name) { throw "$asset is missing $name." }
        }
    }
    finally { $zip.Dispose() }
    $url = "https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/v$Version/$asset"
    return [pscustomobject]@{ Architecture = $Architecture; Url = $url; Hash = $actual }
}

$assets = @(
    Get-VerifiedAsset 'x64' 'amd64'
    Get-VerifiedAsset 'arm64' 'arm64'
)
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
New-Item -ItemType Directory -Force -Path $OutputDirectory | Out-Null
$manifestVersion = '1.6.0'
$identifier = 'Rystem.Intelli'
$base = @"
PackageIdentifier: $identifier
PackageVersion: $Version
"@
$installerLines = @($base.TrimEnd(), 'Installers:')
foreach ($asset in $assets) {
    $installerLines += @(
        "- Architecture: $($asset.Architecture)",
        '  InstallerType: zip',
        '  NestedInstallerType: portable',
        '  NestedInstallerFiles:',
        '  - RelativeFilePath: intelli.exe',
        '    PortableCommandAlias: intelli',
        '  - RelativeFilePath: rystem.exe',
        '    PortableCommandAlias: rystem',
        "  InstallerUrl: $($asset.Url)",
        "  InstallerSha256: $($asset.Hash)"
    )
}
$installerLines += @('ManifestType: installer', "ManifestVersion: $manifestVersion")
$localeLines = @(
    $base.TrimEnd(),
    'PackageLocale: en-US',
    'Publisher: Rystem.Intelli',
    $(if ($Flavor -eq 'Native') { 'PackageName: Rystem Intelli' } else { 'PackageName: Rystem Intelli (WSL 2 launcher)' }),
    "License: $(Quote-Yaml $License)",
    $(if ($Flavor -eq 'Native') { 'ShortDescription: Local-first administration agent with intelli and rystem commands.' } else { 'ShortDescription: Windows launcher for the Linux CLI in WSL 2.' }),
    $(if ($Flavor -eq 'Native') { 'Description: Native Windows build. Runs as a normal user, refuses to run elevated, and writes PowerShell or cmd scripts for review. The local AI runtime and model are downloaded by running intelli setup. Experimental.' } else { 'Description: Requires WSL 2, an installed Ubuntu distribution, and the Linux Intelli CLI installed inside that distribution. Does not provide native Windows administration support or install WSL, Ubuntu, runtime, or AI models.' }),
    'Tags:',
    '- administration',
    '- linux',
    '- wsl',
    '- wsl2',
    'ManifestType: defaultLocale',
    "ManifestVersion: $manifestVersion"
)
$versionLines = @(
    "PackageIdentifier: $identifier",
    "PackageVersion: $Version",
    'DefaultLocale: en-US',
    'ManifestType: version',
    "ManifestVersion: $manifestVersion"
)
$files = @{
    "$identifier.yaml" = $versionLines
    "$identifier.installer.yaml" = $installerLines
    "$identifier.locale.en-US.yaml" = $localeLines
}
foreach ($file in $files.Keys) {
    $path = Join-Path $OutputDirectory $file
    if (Test-Path -LiteralPath $path) { throw "Refusing to overwrite existing manifest: $path" }
    [IO.File]::WriteAllLines($path, [string[]]$files[$file], [Text.UTF8Encoding]::new($false))
}
Write-Output $OutputDirectory
