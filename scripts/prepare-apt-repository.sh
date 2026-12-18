#!/usr/bin/env bash
# Build the Pages tree from published, checksum-verified release assets only.
set -euo pipefail
export LC_ALL=C
repo=KeyserDSoze/Rystem.Intelli
site="$(realpath -m "$1")"
[[ $# == 1 && ! -e "$site" ]] || { echo 'Usage: prepare-apt-repository.sh NEW_SITE_DIRECTORY' >&2; exit 2; }
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$site/apt/pool/main/r/rystem-intelli" "$site/apt/dists/experimental/main"
gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft == false) | .tag_name' > "$work/tags"
grep -E '^v0\.0\.(0|[1-9][0-9]{0,8})$' "$work/tags" | sort -Vu > "$work/numeric"
latest=
count=0
while IFS= read -r tag; do
  version="${tag#v}"
  (( 10#${version##*.} >= 13 )) || continue
  mkdir "$work/$tag"
  gh release download "$tag" --repo "$repo" --dir "$work/$tag" \
    --pattern 'SHA256SUMS.packages' \
    --pattern "rystem-intelli_${version}-1_amd64.deb" \
    --pattern "rystem-intelli_${version}-1_arm64.deb"
  for arch in amd64 arm64; do
    name="rystem-intelli_${version}-1_${arch}.deb"
    # Accept only exactly one SHA256 manifest entry for this exact filename.
    hash="$(awk -v name="$name" '$2 == name {print $1}' "$work/$tag/SHA256SUMS.packages")"
    [[ "$hash" =~ ^[0-9a-f]{64}$ ]]
    (cd "$work/$tag" && printf '%s  %s\n' "$hash" "$name" | sha256sum --strict -c -)
    deb="$work/$tag/$name"
    [[ "$(dpkg-deb -f "$deb" Package)" == rystem-intelli ]]
    [[ "$(dpkg-deb -f "$deb" Version)" == "$version-1" ]]
    [[ "$(dpkg-deb -f "$deb" Architecture)" == "$arch" ]]
    install -m 0644 "$deb" "$site/apt/pool/main/r/rystem-intelli/$name"
  done
  latest="$version"
  count=$((count+1))
  rm -rf "$work/$tag"
done < "$work/numeric"
[[ -n "$latest" && "$count" -gt 0 ]]
cd "$site/apt"
# Refuse to exceed the Pages size budget rather than silently pruning history.
(( $(du -sb . | cut -f1) < 850000000 ))
for arch in amd64 arm64; do
  dir="dists/experimental/main/binary-$arch"
  mkdir -p "$dir"
  dpkg-scanpackages --arch "$arch" --multiversion pool /dev/null > "$dir/Packages"
  [[ "$(grep -c '^Package: rystem-intelli$' "$dir/Packages")" == "$count" ]]
  [[ "$(grep -c "^Architecture: $arch$" "$dir/Packages")" == "$count" ]]
  grep -Fxq "Version: $latest-1" "$dir/Packages"
  gzip -n -9 -c "$dir/Packages" > "$dir/Packages.gz"
done
(
  cd dists/experimental
  {
    printf 'Origin: Rystem.Intelli\nLabel: Rystem.Intelli\nSuite: experimental\nCodename: experimental\nArchitectures: amd64 arm64\nComponents: main\nDescription: Experimental Rystem.Intelli Linux CLI packages\n'
    printf 'Date: %s\n' "$(date -Ru)"
    printf 'Valid-Until: %s\n' "$(date -Ru -d '+30 days')"
    printf 'SHA256:\n'
    for arch in amd64 arm64; do
      for index in Packages Packages.gz; do
        file="main/binary-$arch/$index"
        hash="$(sha256sum "$file" | cut -d' ' -f1)"
        printf ' %s %16s %s\n' "$hash" "$(stat -c %s "$file")" "$file"
      done
    done
  } > Release
)
printf '%s\n' "$latest" > latest-version.txt
printf 'Prepared %s releases, latest %s, both architectures.\n' "$count" "$latest"
