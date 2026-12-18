#!/usr/bin/env bash
# Generates a Homebrew formula from a release directory holding the darwin archives and SHA256SUMS.
# Usage: generate-homebrew-formula.sh VERSION RELEASE_DIR OUTPUT_FILE LICENSE_SPDX
set -euo pipefail
version=${1:?version}; dir=${2:?release directory}; out=${3:?output file}; license=${4:?approved SPDX license}
[[ $version =~ ^0\.0\.(0|[1-9][0-9]{0,8})$ ]] || { echo "Version must match 0.0.N." >&2; exit 1; }
[[ $license =~ ^[A-Za-z0-9.+-]+$ ]] || { echo "License must be a single SPDX identifier." >&2; exit 1; }
sum() {
  local asset=$1 expected actual
  [[ -f $dir/$asset ]] || { echo "Release asset is missing: $asset" >&2; exit 1; }
  expected=$(awk -v a="$asset" '{n=$2; sub(/^\*/,"",n)} n==a {print $1}' "$dir/SHA256SUMS")
  [[ $(printf '%s\n' "$expected" | grep -c .) -eq 1 ]] || { echo "Need exactly one checksum for $asset" >&2; exit 1; }
  actual=$(sha256sum "$dir/$asset" | cut -d' ' -f1)
  [[ $actual == "$expected" ]] || { echo "SHA-256 mismatch for $asset" >&2; exit 1; }
  printf '%s' "$actual"
}
arm=$(sum "intelli-$version-darwin-arm64.tar.gz")
amd=$(sum "intelli-$version-darwin-amd64.tar.gz")
base="https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/v$version"
cat > "$out" <<RUBY
class Intelli < Formula
  desc "Local-first administration agent (Rystem.Intelli)"
  homepage "https://github.com/KeyserDSoze/Rystem.Intelli"
  version "$version"
  license "$license"

  on_macos do
    on_arm do
      url "$base/intelli-$version-darwin-arm64.tar.gz"
      sha256 "$arm"
    end
    on_intel do
      url "$base/intelli-$version-darwin-amd64.tar.gz"
      sha256 "$amd"
    end
  end

  def install
    bin.install "intelli"
    bin.install_symlink "intelli" => "rystem"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/intelli --version")
  end
end
RUBY
