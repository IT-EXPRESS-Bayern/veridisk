#!/bin/sh
# Builds a .deb and an AppImage from dist/veridisk.
# Usage: packaging/linux/package.sh <version>   (needs dpkg-deb and ./appimagetool)
set -eu
version=$1

deb=dist/deb
rm -rf "$deb" dist/VeriDisk.AppDir
install -Dm755 dist/veridisk "$deb/usr/bin/veridisk"
install -Dm644 packaging/linux/veridisk.desktop "$deb/usr/share/applications/veridisk.desktop"
install -Dm644 assets/icon.png "$deb/usr/share/pixmaps/veridisk.png"
install -Dm644 LICENSE "$deb/usr/share/doc/veridisk/copyright"
mkdir -p "$deb/DEBIAN"
sed "s/@VERSION@/$version/g" packaging/linux/control > "$deb/DEBIAN/control"
dpkg-deb --build --root-owner-group "$deb" "dist/veridisk_${version}_amd64.deb"

appdir=dist/VeriDisk.AppDir
install -Dm755 dist/veridisk "$appdir/usr/bin/veridisk"
install -Dm644 packaging/linux/veridisk.desktop "$appdir/veridisk.desktop"
install -Dm644 assets/icon.png "$appdir/veridisk.png"
ln -s usr/bin/veridisk "$appdir/AppRun"
ARCH=x86_64 ./appimagetool --appimage-extract-and-run "$appdir" "dist/VeriDisk-$version-linux-x86_64.AppImage"
