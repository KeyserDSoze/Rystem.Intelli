param([Parameter(Mandatory = $true)][string]$LauncherDirectory)
$ErrorActionPreference = 'Stop'
if (-not (Get-Command choco -ErrorAction SilentlyContinue)) { throw 'Chocolatey CLI is unavailable on this runner.' }
$LauncherDirectory = (Resolve-Path -LiteralPath $LauncherDirectory).Path
foreach ($name in @('intelli.exe', 'rystem.exe')) {
    if (-not (Test-Path -LiteralPath (Join-Path $LauncherDirectory $name) -PathType Leaf)) {
        throw "Launcher build is missing $name."
    }
}

$work = Join-Path ([IO.Path]::GetTempPath()) ("intelli-choco-smoke-" + [guid]::NewGuid().ToString('N'))
$release = Join-Path $work 'release'
$packages = Join-Path $work 'packages'
New-Item -ItemType Directory -Path $release, $packages | Out-Null
try {
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    foreach ($version in @('0.0.1', '0.0.2')) {
        $asset = "intelli-$version-windows-native-amd64.zip"
        $archive = Join-Path $release $asset
        [IO.Compression.ZipFile]::CreateFromDirectory($LauncherDirectory, $archive, [IO.Compression.CompressionLevel]::Optimal, $false)
        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        [IO.File]::AppendAllText((Join-Path $release 'SHA256SUMS'), "$hash  $asset`n", [Text.UTF8Encoding]::new($false))
        & (Join-Path $PSScriptRoot 'package-chocolatey.ps1') -Version $version -ReleaseDirectory $release -OutputDirectory $packages | Out-Null
    }

    & choco install rystem-intelli --version=0.0.1 --source=$packages --yes --no-progress --limit-output
    if ($LASTEXITCODE -ne 0) { throw "Chocolatey install failed with exit $LASTEXITCODE." }
    $installed = Join-Path $env:ChocolateyInstall 'lib\rystem-intelli\tools\intelli.exe'
    if (-not (Test-Path -LiteralPath $installed -PathType Leaf)) { throw 'Installed package does not contain intelli.exe.' }

    & choco upgrade rystem-intelli --version=0.0.2 --source=$packages --yes --no-progress --limit-output
    if ($LASTEXITCODE -ne 0) { throw "Chocolatey upgrade failed with exit $LASTEXITCODE." }
    if (-not (Test-Path -LiteralPath $installed -PathType Leaf)) { throw 'Upgraded package does not contain intelli.exe.' }

    & choco uninstall rystem-intelli --yes --no-progress --limit-output
    if ($LASTEXITCODE -ne 0) { throw "Chocolatey uninstall failed with exit $LASTEXITCODE." }
    if (Test-Path -LiteralPath (Join-Path $env:ChocolateyInstall 'lib\rystem-intelli')) {
        throw 'Chocolatey package directory remains after uninstall.'
    }
}
finally {
    if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force }
}
