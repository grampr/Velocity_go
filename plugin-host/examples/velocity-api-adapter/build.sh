#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
HOST_ROOT="$(cd "$ROOT/../../" && pwd)"
HOST_JAR="$HOST_ROOT/dist/plugin-host.jar"
SHARED_LIB_DIR="$(cd "$ROOT/../../../" && pwd)/plugins-libs"
SRC_DIR="$ROOT/src/main/java"
RES_DIR="$ROOT/src/main/resources"
BUILD_DIR="$ROOT/build/classes"
DIST_DIR="$ROOT/dist"
JAR_PATH="$DIST_DIR/velocity-api-adapter.jar"
JAVA_RELEASE="${JAVA_RELEASE:-21}"

if [[ ! -f "$HOST_JAR" ]]; then
  echo "missing host jar: $HOST_JAR"
  echo "build host first: (cd $HOST_ROOT && ./build.sh)"
  exit 1
fi

rm -rf "$ROOT/build"
mkdir -p "$BUILD_DIR" "$DIST_DIR"
find "$SRC_DIR" -name '*.java' > "$ROOT/build/sources.list"

JAVAC_CP="$HOST_JAR"
if [[ -d "$SHARED_LIB_DIR" ]]; then
  JAVAC_CP="$JAVAC_CP:$SHARED_LIB_DIR/*"
fi

javac --release "$JAVA_RELEASE" -encoding UTF-8 -cp "$JAVAC_CP" -d "$BUILD_DIR" @"$ROOT/build/sources.list"
cp -R "$RES_DIR"/* "$BUILD_DIR"/
jar --create --file "$JAR_PATH" -C "$BUILD_DIR" .

echo "built: $JAR_PATH"
