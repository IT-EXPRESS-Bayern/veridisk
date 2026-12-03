#!/bin/sh
# Builds a .deb and an AppImage from dist/veridisk.
# Usage: packaging/linux/package.sh <version>   (needs dpkg-deb and ./appimagetool)
set -eu
version=$1

deb=dist/deb
rm -rf "$deb" dist/VeriDisk.AppDir
install -Dm755 dist/veridisk "$deb/usr/bin/veridisk"
install -Dm644 packaging/linux/io.github.it_express_bayern.veridisk.desktop "$deb/usr/share/applications/io.github.it_express_bayern.veridisk.desktop"
install -Dm644 packaging/linux/io.github.it_express_bayern.veridisk.metainfo.xml "$deb/usr/share/metainfo/io.github.it_express_bayern.veridisk.metainfo.xml"
install -Dm644 assets/icon.png "$deb/usr/share/pixmaps/veridisk.png"
install -Dm644 LICENSE "$deb/usr/share/doc/veridisk/copyright"
mkdir -p "$deb/DEBIAN"
sed "s/@VERSION@/$version/g" packaging/linux/control > "$deb/DEBIAN/control"
dpkg-deb --build --root-owner-group "$deb" "dist/veridisk_${version}_amd64.deb"

appdir=dist/VeriDisk.AppDir
install -Dm755 dist/veridisk "$appdir/usr/bin/veridisk"
install -Dm644 packaging/linux/io.github.it_express_bayern.veridisk.desktop "$appdir/io.github.it_express_bayern.veridisk.desktop"
install -Dm644 packaging/linux/io.github.it_express_bayern.veridisk.desktop "$appdir/usr/share/applications/io.github.it_express_bayern.veridisk.desktop"
install -Dm644 assets/icon.png "$appdir/usr/share/pixmaps/veridisk.png"
install -Dm644 packaging/linux/io.github.it_express_bayern.veridisk.metainfo.xml "$appdir/usr/share/metainfo/io.github.it_express_bayern.veridisk.appdata.xml"
install -Dm644 assets/icon.png "$appdir/veridisk.png"
install -Dm644 LICENSE packaging/THIRD_PARTY.md -t "$appdir/usr/share/doc/veridisk/"
ln -s usr/bin/veridisk "$appdir/AppRun"

# Bundle smartctl with its libraries; glibc and friends come from the host.
install -Dm755 "$(command -v smartctl)" "$appdir/usr/bin/smartctl"
mkdir -p "$appdir/usr/lib"
ldd "$appdir/usr/bin/smartctl" | awk '/=> \// {print $3}' |
	grep -Ev '/(libc|libm|libdl|librt|libpthread|ld-linux[^/]*)\.so' |
	xargs -r -I{} cp -L {} "$appdir/usr/lib/"
patchelf --set-rpath '$ORIGIN/../lib' "$appdir/usr/bin/smartctl"
ldd "$appdir/usr/bin/smartctl"
ARCH=x86_64 ./appimagetool --appimage-extract-and-run "$appdir" "dist/VeriDisk-$version-linux-x86_64.AppImage"
