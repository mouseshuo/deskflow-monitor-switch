#!/bin/bash
set -eu
umask 077
cd "$(dirname "$0")"
dest="$(mktemp -d "$PWD/staged.XXXXXX")"
app="$dest/KTC Direct.app"
mkdir -p "$app/Contents/MacOS"
cp KtcDirect-Info.plist "$app/Contents/Info.plist"
/usr/bin/plutil -lint "$app/Contents/Info.plist"
for arch in arm64 x86_64;do
 /usr/bin/clang -target "$arch-apple-macosx14.0" -fobjc-arc -O2 -framework AppKit \
  -framework IOBluetooth -framework Security -framework Network KtcDirect.m -o "$dest/KtcDirect.$arch"
done
xcrun lipo -create "$dest/KtcDirect.arm64" "$dest/KtcDirect.x86_64" -output "$app/Contents/MacOS/KtcDirect"
/usr/bin/codesign --force --sign - --identifier io.github.mouseshuo.ktc-deskflow-direct "$app"
/usr/bin/codesign --verify --strict "$app"
printf 'Built %s\nThe running Mac app and its permissions have not been changed.\n' "$app"
