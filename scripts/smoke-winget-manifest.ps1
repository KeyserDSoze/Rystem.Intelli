# Generates WinGet manifests from fake release assets and checks their content. No network.
$ErrorActionPreference = 'Stop'
$work = Join-Path ([IO.Path]::GetTempPath()) ("intelli-winget-smoke-" + [guid]::NewGuid().ToString('N'))
$release = Join-Path $work 'release'
$payload = Join-Path $work 'payload'
New-Item -ItemType Directory -Path $release, $payload | Out-Null
try {
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    Set-Content -LiteralPath (Join-Path $payload 'intelli.exe') -Value 'x'
    Set-Content -LiteralPath (Join-Path $payload 'rystem.exe') -Value 'x'
    $version = '0.0.7'
    foreach ($name in @("intelli-$version-windows-native-amd64.zip", "intelli-$version-windows-native-arm64.zip", "intelli-$version-windows-amd64.zip", "intelli-$version-windows-arm64.zip")) {
        $archive = Join-Path $release $name
        [IO.Compression.ZipFile]::CreateFromDirectory($payload, $archive)
        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        [IO.File]::AppendAllText((Join-Path $release 'SHA256SUMS'), "$hash  $name`n")
    }
    foreach ($flavor in @('Native', 'Wsl')) {
        $out = Join-Path $work "manifest-$flavor"
        & (Join-Path $PSScriptRoot 'generate-winget-manifest.ps1') -Version $version -ReleaseDirectory $release -OutputDirectory $out -License 'TEST-ONLY' -Flavor $flavor | Out-Null
        $installer = Get-Content -Raw -LiteralPath (Join-Path $out 'Rystem.Intelli.installer.yaml')
        $marker = if ($flavor -eq 'Native') { "intelli-$version-windows-native-amd64.zip" } else { "intelli-$version-windows-amd64.zip" }
        foreach ($need in @($marker, 'InstallerType: zip', 'NestedInstallerType: portable', 'PortableCommandAlias: intelli', 'PortableCommandAlias: rystem', 'Architecture: x64', 'Architecture: arm64', 'ManifestType: installer')) {
            if (-not $installer.Contains($need)) { throw "$flavor installer manifest misses: $need" }
        }
        $expected = (Get-FileHash -LiteralPath (Join-Path $release $marker) -Algorithm SHA256).Hash.ToLowerInvariant()
        if (-not $installer.Contains("InstallerSha256: $expected")) { throw "$flavor manifest does not carry the verified hash" }
        if ($flavor -eq 'Native' -and $installer.Contains('windows-amd64.zip')) { throw 'The native manifest must not point at the WSL launcher archive.' }
        $locale = Get-Content -Raw -LiteralPath (Join-Path $out 'Rystem.Intelli.locale.en-US.yaml')
        if (-not $locale.Contains("License: 'TEST-ONLY'")) { throw 'License value was not passed through verbatim.' }
    }
    # A tampered archive must stop manifest generation.
    Add-Content -LiteralPath (Join-Path $release "intelli-$version-windows-native-amd64.zip") -Value 'tamper'
    $failed = $false
    try { & (Join-Path $PSScriptRoot 'generate-winget-manifest.ps1') -Version $version -ReleaseDirectory $release -OutputDirectory (Join-Path $work 'tampered') -License 'TEST-ONLY' | Out-Null } catch { $failed = $true }
    if (-not $failed) { throw 'A checksum mismatch must fail manifest generation.' }
    Write-Output 'winget manifest smoke OK'
}
finally { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
