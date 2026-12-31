#!/bin/bash
# Build on a Mac with Go and the Xcode Command Line Tools. No signing identity
# is assumed. A Developer ID distribution also needs notarization.
set -euo pipefail
cd "$(dirname "$0")/.."
version="$(tr -d '\r\n' < VERSION)"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
out="${1:-$PWD/dist}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
stage="$(mktemp -d "${TMPDIR:-/tmp}/deskflow-switch.XXXXXXXX")"
cleanup() {
 case "$stage" in */deskflow-switch.????????) rm -rf -- "$stage";; esac
}
trap cleanup EXIT
app="$stage/Deskflow Monitor Switch.app"
bin="$app/Contents/MacOS"
res="$app/Contents/Resources"
mkdir -p "$bin" "$res" "$stage/Icon.iconset"
id=io.github.mouseshuo.deskflow-monitor-switch
sed "s/@VERSION@/$version/g" packaging/macos/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
for n in 16 32 128 256 512; do
  sips -z "$n" "$n" packaging/icon-1024.png --out "$stage/Icon.iconset/icon_${n}x${n}.png" >/dev/null
  sips -z "$((n*2))" "$((n*2))" packaging/icon-1024.png --out "$stage/Icon.iconset/icon_${n}x${n}@2x.png" >/dev/null
done
iconutil -c icns -o "$res/Icon.icns" "$stage/Icon.iconset"
cp LICENSE "$res/LICENSE"
cp licenses/{Go,m1ddc}.txt "$res/"
for cpu in arm64 amd64; do
  native="$cpu"
  if [ "$cpu" = amd64 ]; then native=x86_64; fi
  GOOS=darwin GOARCH="$cpu" CGO_ENABLED=0 go build -buildvcs=false -trimpath \
    -ldflags="-s -w -buildid= -X main.version=$version" -o "$stage/main.$cpu" ./cmd/deskflow-switch
  xcrun swiftc -O -target "$native-apple-macosx14.0" -framework AppKit -framework ColorSync \
    -framework CoreGraphics platform/macos/Pointer.swift -o "$stage/pointer.$cpu"
  xcrun swiftc -O -target "$native-apple-macosx14.0" -framework AppKit \
    platform/macos/Tray.swift -o "$stage/tray.$cpu"
done
xcrun lipo -create "$stage/main."{arm64,amd64} -output "$bin/deskflow-switch"
for part in pointer tray; do
  xcrun lipo -create "$stage/$part."{arm64,amd64} -output "$bin/deskflow-switch-$part"
done

# m1ddc is used only on Apple Silicon. Intel Macs use the BetterDisplay CLI.
rev=13d3c78010cf0d6e04cbfd5875cf55c2eaa2d5c7
digest=1f2740682580ff4403fa38e3140ea7fa624e9292d44eacbdaa1508a12eae589a
tarball="${M1DDC_ARCHIVE:-$stage/m1ddc.tar.gz}"
if [ ! -f "$tarball" ]; then
  curl -fsSL --proto '=https' --proto-redir '=https' --max-time 120 --retry 2 \
    "https://codeload.github.com/waydabber/m1ddc/tar.gz/$rev" -o "$tarball"
fi
test "$(shasum -a 256 "$tarball" | cut -d ' ' -f 1)" = "$digest" || { echo 'm1ddc digest mismatch' >&2; exit 1; }
tar -xzf "$tarball" -C "$stage"
src="$stage/m1ddc-$rev"
cmp "$src/LICENSE" licenses/m1ddc.txt
xcrun clang -O2 -target arm64-apple-macosx14.0 -fmodules -I "$src/headers" "$src"/sources/*.m \
   -framework CoreDisplay -o "$bin/m1ddc"
for part in m1ddc deskflow-switch-pointer deskflow-switch-tray; do
  codesign --force --sign - --timestamp=none --identifier "$id.$part" "$bin/$part"
done
codesign --force --sign - --timestamp=none --identifier "$id" "$app"
codesign --verify --deep --strict --verbose=1 "$app"
"$bin/deskflow-switch" version
artifact="$out/deskflow-switch-$version-macos-universal.zip"
ditto -c -k --norsrc --keepParent "$app" "$artifact"
printf 'Built %s\n' "$artifact"
