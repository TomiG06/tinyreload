#!/bin/bash
set -e

LINK_PATH="/usr/local/bin/tinyreload"
BUILD_DIR="build"
BINARY="$BUILD_DIR/tinyreload"

echo "Building binary..."

mkdir -p "$BUILD_DIR"

go build -ldflags="-s -w" -o "$BINARY" .

echo "Creating symlink.."
if [ -L "$LINK_PATH" ] || [ -e "$LINK_PATH" ]; then
    sudo rm -f "$LINK_PATH"
fi

sudo ln -s "$(pwd)/$BINARY" "$LINK_PATH"

echo "Done!"
