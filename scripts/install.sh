#!/bin/sh
# Installs the stable build: moa.app into ~/Applications (so Spotlight and
# Launchpad find it) and moa_daemon into ~/.moa/bin.
#
# Replacing a running daemon's file is safe here, unlike on Windows: the old
# process keeps the inode it was started from and goes on serving its
# sessions until they are all closed, and the protocol only ever grows.
set -eu

SOURCE="${1:-build/bin}"
APP="$SOURCE/moa.app"
[ -d "$APP" ] || { echo "Missing $APP; run the build first." >&2; exit 1; }

MOA_ROOT="${MOA_HOME:-$HOME/.moa}"
BIN="$MOA_ROOT/bin"
APPS="$HOME/Applications"
mkdir -p "$BIN" "$APPS"

# A plain cp over a running binary fails with ETXTBSY; removing the old
# bundle first replaces the file instead of writing into it.
rm -rf "$APPS/moa.app.old"
[ -d "$APPS/moa.app" ] && mv "$APPS/moa.app" "$APPS/moa.app.old"
cp -R "$APP" "$APPS/moa.app"
rm -rf "$APPS/moa.app.old"
echo "installed: $APPS/moa.app"

# Also on PATH-reachable disk for the CLI subcommands (hook, statusline) and
# for anyone starting the daemon by hand.
rm -f "$BIN/moa_daemon.new"
cp "$SOURCE/moa_daemon" "$BIN/moa_daemon.new"
mv -f "$BIN/moa_daemon.new" "$BIN/moa_daemon"
echo "installed: $BIN/moa_daemon"
