#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
HOST_ROOT="$(cd "$ROOT/../../" && pwd)"
HOST_JAR="$HOST_ROOT/dist/plugin-host.jar"
SRC_DIR="$ROOT/src/main/java"
RES_DIR="$ROOT/src/main/resources"
BUILD_DIR="$ROOT/build/classes"
DIST_DIR="$ROOT/dist"
JAR_PATH="$DIST_DIR/admin-route-listener.jar"

if [[ ! -f "$HOST_JAR" ]]; then
  echo "missing host jar: $HOST_JAR"
  echo "build host first: (cd $HOST_ROOT && ./build.sh)"
  exit 1
fi

rm -rf "$ROOT/build"
mkdir -p "$BUILD_DIR" "$DIST_DIR"
find "$SRC_DIR" -name '*.java' > "$ROOT/build/sources.list"

javac -encoding UTF-8 -cp "$HOST_JAR" -d "$BUILD_DIR" @"$ROOT/build/sources.list"
cp -R "$RES_DIR"/* "$BUILD_DIR"/
jar --create --file "$JAR_PATH" -C "$BUILD_DIR" .

echo "built: $JAR_PATH"
