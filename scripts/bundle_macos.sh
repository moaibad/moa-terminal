#!/bin/sh
# Assembles build/bin/moa.app from the two binaries the build produced.
#
# moa_daemon goes inside Contents/MacOS next to moa, because that is where
# the window looks for it (app.Service.daemonPath uses its own folder).
#
# The signature is ad-hoc ("-"): enough for macOS to run a locally built app
# and to keep its identity stable across rebuilds, without a developer
# certificate. A build meant for anyone else needs real signing and
# notarisation.
set -eu

SOURCE="${1:-build/bin}"
VERSION="${2:-0.1.0}"
APP="$SOURCE/moa.app"
CONTENTS="$APP/Contents"

for f in moa moa_daemon; do
	[ -f "$SOURCE/$f" ] || { echo "Missing $SOURCE/$f; run the build first." >&2; exit 1; }
done

rm -rf "$APP"
mkdir -p "$CONTENTS/MacOS" "$CONTENTS/Resources"
cp "$SOURCE/moa" "$CONTENTS/MacOS/moa"
cp "$SOURCE/moa_daemon" "$CONTENTS/MacOS/moa_daemon"
chmod +x "$CONTENTS/MacOS/moa" "$CONTENTS/MacOS/moa_daemon"

sed "s/__VERSION__/$VERSION/g" build/darwin/Info.plist > "$CONTENTS/Info.plist"
printf 'APPL????' > "$CONTENTS/PkgInfo"

# The icon is generated from the one 1024px source, so there is no second
# copy of the artwork to keep in step.
ICONSET="$(mktemp -d)/icon.iconset"
mkdir -p "$ICONSET"
for size in 16 32 64 128 256 512; do
	sips -z $size $size build/appicon.png --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
	double=$((size * 2))
	sips -z $double $double build/appicon.png --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$CONTENTS/Resources/icon.icns"
rm -rf "$(dirname "$ICONSET")"

codesign --force --sign - "$CONTENTS/MacOS/moa_daemon" >/dev/null 2>&1 || true
codesign --force --sign - "$APP" >/dev/null 2>&1 || true

echo "bundled: $APP"
