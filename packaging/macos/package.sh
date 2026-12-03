#!/bin/sh
# Builds VeriDisk.app and a .dmg from dist/veridisk.
# Usage: packaging/macos/package.sh <version> <arch>
set -eu
version=$1
arch=$2

app=dist/VeriDisk.app
rm -rf "$app" dist/dmg dist/VeriDisk.iconset
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" dist/VeriDisk.iconset dist/dmg

cp dist/veridisk "$app/Contents/MacOS/VeriDisk"
smartctl=$(find "$(brew --prefix smartmontools)/" -name smartctl -type f | head -n 1)
cp "$smartctl" "$app/Contents/MacOS/smartctl"
otool -L "$app/Contents/MacOS/smartctl" # must list system libraries only
sed "s/@VERSION@/$version/g" packaging/macos/Info.plist > "$app/Contents/Info.plist"
cp LICENSE packaging/THIRD_PARTY.md "$app/Contents/Resources/"

for size in 16 32 128 256 512; do
	sips -z $size $size assets/icon.png --out "dist/VeriDisk.iconset/icon_${size}x${size}.png" >/dev/null
	sips -z $((size * 2)) $((size * 2)) assets/icon.png --out "dist/VeriDisk.iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns dist/VeriDisk.iconset -o "$app/Contents/Resources/VeriDisk.icns"

# Ad-hoc signature; Apple Silicon refuses to run unsigned code.
codesign --force --deep --sign - "$app"

cp -R "$app" dist/dmg/
ln -s /Applications dist/dmg/Applications
hdiutil create -volname VeriDisk -srcfolder dist/dmg -ov -format UDZO "dist/VeriDisk-$version-macos-$arch.dmg"
