#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
ADAPTER_ROOT="$(cd "$ROOT/../velocity-api-adapter" && pwd)"
ADAPTER_JAR="$ADAPTER_ROOT/dist/velocity-api-adapter.jar"
SRC_DIR="$ROOT/src/main/java"
RES_DIR="$ROOT/src/main/resources"
BUILD_DIR="$ROOT/build/classes"
DIST_DIR="$ROOT/dist"
JAR_PATH="$DIST_DIR/velocity-compat-sample-plugin.jar"

if [[ ! -f "$ADAPTER_JAR" ]]; then
  echo "missing adapter jar: $ADAPTER_JAR"
  echo "build adapter first: (cd $ADAPTER_ROOT && ./build.sh)"
  exit 1
fi

rm -rf "$ROOT/build"
mkdir -p "$BUILD_DIR" "$DIST_DIR"
find "$SRC_DIR" -name '*.java' > "$ROOT/build/sources.list"

javac -encoding UTF-8 -cp "$ADAPTER_JAR" -d "$BUILD_DIR" @"$ROOT/build/sources.list"
cp -R "$RES_DIR"/* "$BUILD_DIR"/
jar --create --file "$JAR_PATH" -C "$BUILD_DIR" .

echo "built: $JAR_PATH"
