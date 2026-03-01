#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
SRC_DIR="$ROOT/src/main/java"
BUILD_DIR="$ROOT/build/classes"
DIST_DIR="$ROOT/dist"
JAR_PATH="$DIST_DIR/plugin-host.jar"
JAVA_RELEASE="${JAVA_RELEASE:-21}"

rm -rf "$ROOT/build"
mkdir -p "$BUILD_DIR" "$DIST_DIR"

find "$SRC_DIR" -name '*.java' > "$ROOT/build/sources.list"
javac --release "$JAVA_RELEASE" -encoding UTF-8 -d "$BUILD_DIR" @"$ROOT/build/sources.list"
jar --create --file "$JAR_PATH" --main-class dev.mesuke.govelocityhost.PluginHostMain -C "$BUILD_DIR" .

echo "built: $JAR_PATH"
