#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
# Build a pinned, reproducible x86_64 AppImage for OpenFlow8.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$ROOT"

if [ "$(uname -m)" != "x86_64" ]; then
    echo "scripts/build-appimage.sh currently supports x86_64 Linux builds only" >&2
    exit 1
fi

TOOLS=build/appimage-tools
APPDIR=build/OpenFlow8.AppDir
DIST=build/dist
OUTPUT=${OUTPUT:-$DIST/OpenFlow8-x86_64.AppImage}

LINUXDEPLOY_VERSION=1-alpha-20251107-1
LINUXDEPLOY_SHA256=c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d
APPIMAGETOOL_VERSION=1.9.1
APPIMAGETOOL_SHA256=ed4ce84f0d9caff66f50bcca6ff6f35aae54ce8135408b3fa33abfc3cb384eb0
TYPE2_RUNTIME_VERSION=20251108
TYPE2_RUNTIME_SHA256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d

mkdir -p "$TOOLS" "$DIST"

download_verified() {
    output=$1
    url=$2
    sha256=$3
    if [ -f "$output" ] && printf '%s  %s\n' "$sha256" "$output" | sha256sum -c --status -; then
        return
    fi
    echo "Downloading $(basename "$output")"
    tmp=$output.tmp
    rm -f "$tmp"
    if command -v curl >/dev/null 2>&1; then
        curl -fL --retry 3 -o "$tmp" "$url"
    elif command -v wget >/dev/null 2>&1; then
        wget -O "$tmp" "$url"
    else
        echo "curl or wget is required to download AppImage packaging tools" >&2
        exit 1
    fi
    printf '%s  %s\n' "$sha256" "$tmp" | sha256sum -c --status -
    chmod 755 "$tmp"
    mv "$tmp" "$output"
}

extract_appimage_tool() {
    archive=$1
    destination=$2
    marker=$3
    if [ -x "$destination/$marker" ]; then
        return
    fi
    archive_dir=$(CDPATH= cd -- "$(dirname "$archive")" && pwd)
    archive=$archive_dir/$(basename "$archive")
    mkdir -p "$(dirname "$destination")"
    destination_parent=$(CDPATH= cd -- "$(dirname "$destination")" && pwd)
    destination=$destination_parent/$(basename "$destination")
    rm -rf "$destination" "$destination.extract"
    mkdir -p "$destination.extract"
    (cd "$destination.extract" && "$archive" --appimage-extract >/dev/null)
    mv "$destination.extract/squashfs-root" "$destination"
    rm -rf "$destination.extract"
}

download_verified \
    "$TOOLS/linuxdeploy-x86_64.AppImage" \
    "https://github.com/linuxdeploy/linuxdeploy/releases/download/$LINUXDEPLOY_VERSION/linuxdeploy-x86_64.AppImage" \
    "$LINUXDEPLOY_SHA256"

download_verified \
    "$TOOLS/appimagetool-x86_64.AppImage" \
    "https://github.com/AppImage/appimagetool/releases/download/$APPIMAGETOOL_VERSION/appimagetool-x86_64.AppImage" \
    "$APPIMAGETOOL_SHA256"

download_verified \
    "$TOOLS/runtime-x86_64" \
    "https://github.com/AppImage/type2-runtime/releases/download/$TYPE2_RUNTIME_VERSION/runtime-x86_64" \
    "$TYPE2_RUNTIME_SHA256"

extract_appimage_tool "$TOOLS/linuxdeploy-x86_64.AppImage" "$TOOLS/linuxdeploy-root" usr/bin/linuxdeploy
extract_appimage_tool "$TOOLS/appimagetool-x86_64.AppImage" "$TOOLS/appimagetool-root" usr/bin/appimagetool

echo "Building OpenFlow8 binary"
mkdir -p build/bin
CGO_ENABLED=1 go build -trimpath -buildvcs=false -ldflags='-buildid=' -o build/bin/openflow8 .

rm -rf "$APPDIR"
"$TOOLS/linuxdeploy-root/usr/bin/linuxdeploy" \
    --appdir "$APPDIR" \
    --executable build/bin/openflow8 \
    --desktop-file packaging/io.github.thesle.openflow8.desktop \
    --icon-file packaging/openflow8.png \
    --icon-filename openflow8 \
    --verbosity=1

install -Dm644 packaging/openflow8.metainfo.xml \
    "$APPDIR/usr/share/metainfo/io.github.thesle.openflow8.appdata.xml"
install -Dm644 LICENSE "$APPDIR/usr/share/doc/openflow8/LICENSE"
install -Dm644 NOTICE "$APPDIR/usr/share/doc/openflow8/NOTICE"
install -Dm644 THIRD_PARTY_LICENSES.md "$APPDIR/usr/share/doc/openflow8/THIRD_PARTY_LICENSES.md"
install -Dm644 PROTOCOL.md "$APPDIR/usr/share/doc/openflow8/PROTOCOL.md"

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    SOURCE_DATE_EPOCH=$(git log -1 --format=%ct 2>/dev/null || printf '%s' 0)
else
    SOURCE_DATE_EPOCH=0
fi
export SOURCE_DATE_EPOCH
# Normalize timestamps copied from the host before invoking mksquashfs. GNU
# touch's -h handles symlinks as well as regular files.
find "$APPDIR" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} + 2>/dev/null || true

rm -f "$OUTPUT"
echo "Packaging $OUTPUT"
"$TOOLS/appimagetool-root/usr/bin/appimagetool" \
    --runtime-file "$TOOLS/runtime-x86_64" \
    "$APPDIR" \
    "$OUTPUT"

sha256sum "$OUTPUT"
echo "Built $OUTPUT"
