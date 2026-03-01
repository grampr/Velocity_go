#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT_ROOT="$ROOT/dist/windows"
APP_DIR="$OUT_ROOT/velocity-go-windows"
ZIP_PATH="$OUT_ROOT/velocity-go-windows.zip"

echo "[1/6] build plugin-host"
(cd "$ROOT/plugin-host" && ./build.sh)

echo "[2/6] build velocity-api-adapter and install to host plugins"
(cd "$ROOT/plugin-host/examples/velocity-api-adapter" && ./build.sh)
cp "$ROOT/plugin-host/examples/velocity-api-adapter/dist/velocity-api-adapter.jar" \
  "$ROOT/plugin-host/plugins/velocity-api-adapter.jar"

echo "[3/6] build govelocity.exe"
mkdir -p "$APP_DIR"
(
  cd "$ROOT"
  GOCACHE=/tmp/go-build-cache CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
    go build -o "$APP_DIR/govelocity.exe" ./cmd/govelocity
)

echo "[4/6] assemble runtime files"
rm -rf "$APP_DIR/plugin-host" "$APP_DIR/plugins" "$APP_DIR/plugins-libs" "$APP_DIR/plugins-data"
mkdir -p "$APP_DIR/plugin-host/dist" "$APP_DIR/plugin-host/plugins" "$APP_DIR/plugins-data"
mkdir -p "$APP_DIR/backend"

cp "$ROOT/examples/velocity-go.json" "$APP_DIR/velocity-go.json"
cp "$ROOT/plugin-host/dist/plugin-host.jar" "$APP_DIR/plugin-host/dist/plugin-host.jar"
cp "$ROOT/plugin-host/plugins/velocity-api-adapter.jar" "$APP_DIR/plugin-host/plugins/velocity-api-adapter.jar"

mkdir -p "$APP_DIR/plugins"
cp "$ROOT/plugins/Geyser-Velocity.jar" "$APP_DIR/plugins/Geyser-Velocity.jar"
cp "$ROOT/plugins/floodgate-velocity.jar" "$APP_DIR/plugins/floodgate-velocity.jar"
if [[ -f "$ROOT/plugins/Geyser-Velocity/config.yml" ]]; then
  mkdir -p "$APP_DIR/plugins/Geyser-Velocity"
  cp "$ROOT/plugins/Geyser-Velocity/config.yml" "$APP_DIR/plugins/Geyser-Velocity/config.yml"
fi
if [[ -f "$ROOT/plugins/Geyser-Velocity/key.pem" ]]; then
  mkdir -p "$APP_DIR/plugins/Geyser-Velocity"
  cp "$ROOT/plugins/Geyser-Velocity/key.pem" "$APP_DIR/plugins/Geyser-Velocity/key.pem"
fi
if [[ -f "$ROOT/plugins/floodgate/key.pem" ]]; then
  mkdir -p "$APP_DIR/plugins/floodgate"
  cp "$ROOT/plugins/floodgate/key.pem" "$APP_DIR/plugins/floodgate/key.pem"
fi

cp -R "$ROOT/plugins-libs" "$APP_DIR/plugins-libs"

cat > "$APP_DIR/run.bat" <<'EOF'
@echo off
setlocal
cd /d %~dp0

where java >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Java runtime not found. Install Java 21+ and retry.
  pause
  exit /b 1
)

govelocity.exe .\velocity-go.json
endlocal
EOF

cat > "$APP_DIR/start-all.bat" <<'EOF'
@echo off
setlocal
cd /d %~dp0

where java >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Java runtime not found. Install Java 21+ and retry.
  pause
  exit /b 1
)

powershell -NoProfile -ExecutionPolicy Bypass -File ".\backend\start-backend.ps1"
echo [INFO] Waiting backend startup...
timeout /t 6 /nobreak >nul
govelocity.exe .\velocity-go.json
endlocal
EOF

cat > "$APP_DIR/stop-all.bat" <<'EOF'
@echo off
setlocal
cd /d %~dp0
powershell -NoProfile -ExecutionPolicy Bypass -File ".\backend\stop-backend.ps1"
endlocal
EOF

cat > "$APP_DIR/backend/start-backend.ps1" <<'EOF'
param(
  [string]$Version = "1.21.1",
  [string]$BackendType = "paper"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$serverDir = Join-Path $root "backend\$BackendType"
$jarPath = Join-Path $serverDir "server.jar"
$eulaPath = Join-Path $serverDir "eula.txt"
$propPath = Join-Path $serverDir "server.properties"
$pidPath = Join-Path $serverDir "server.pid"
$pluginsDir = Join-Path $serverDir "plugins"

New-Item -ItemType Directory -Force -Path $serverDir | Out-Null

if (Test-Path $pidPath) {
  $oldPid = Get-Content $pidPath -ErrorAction SilentlyContinue
  if ($oldPid) {
    try {
      Get-Process -Id ([int]$oldPid) -ErrorAction Stop | Out-Null
      Write-Host "[backend] already running pid=$oldPid"
      exit 0
    } catch {}
  }
}

if (-not (Test-Path $jarPath)) {
  if ($BackendType -eq "paper") {
    Write-Host "[backend] downloading Paper server jar version=$Version"
    $verInfo = Invoke-RestMethod -Uri "https://api.papermc.io/v2/projects/paper/versions/$Version"
    if (-not $verInfo.builds -or $verInfo.builds.Count -eq 0) {
      throw "Paper version $Version has no builds."
    }
    $build = $verInfo.builds[-1]
    $buildInfo = Invoke-RestMethod -Uri "https://api.papermc.io/v2/projects/paper/versions/$Version/builds/$build"
    $name = $buildInfo.downloads.application.name
    if (-not $name) {
      throw "Paper download artifact name not found."
    }
    $url = "https://api.papermc.io/v2/projects/paper/versions/$Version/builds/$build/downloads/$name"
    Invoke-WebRequest -Uri $url -OutFile $jarPath
  } else {
    Write-Host "[backend] downloading Minecraft server jar version=$Version"
    $manifest = Invoke-RestMethod -Uri "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
    $entry = $manifest.versions | Where-Object { $_.id -eq $Version } | Select-Object -First 1
    if (-not $entry) {
      throw "Version $Version not found in Mojang manifest."
    }
    $ver = Invoke-RestMethod -Uri $entry.url
    $url = $ver.downloads.server.url
    if (-not $url) {
      throw "Server download URL not found for version $Version."
    }
    Invoke-WebRequest -Uri $url -OutFile $jarPath
  }
}

Set-Content -Path $eulaPath -Value "eula=true" -Encoding ascii
@(
  "server-port=25565"
  "online-mode=false"
  "enforce-secure-profile=false"
  "velocity-support=false"
  "motd=velocity-go backend"
  "enable-command-block=false"
  "spawn-animals=false"
  "spawn-npcs=false"
  "spawn-monsters=false"
  "max-players=20"
) | Set-Content -Path $propPath -Encoding ascii

if ($BackendType -eq "paper") {
  New-Item -ItemType Directory -Force -Path $pluginsDir | Out-Null
  $fgJar = Join-Path $pluginsDir "floodgate-spigot.jar"
  if (-not (Test-Path $fgJar)) {
    try {
      Write-Host "[backend] downloading floodgate-spigot latest"
      $fgUrl = "https://download.geysermc.org/v2/projects/floodgate/versions/latest/builds/latest/downloads/spigot"
      Invoke-WebRequest -Uri $fgUrl -OutFile $fgJar
    } catch {
      Write-Host "[backend] WARN floodgate-spigot download failed. skin features may be limited."
    }
  }
  $proxyKey = Join-Path $root "plugins\floodgate\key.pem"
  if (Test-Path $proxyKey) {
    $fgDir = Join-Path $pluginsDir "floodgate"
    New-Item -ItemType Directory -Force -Path $fgDir | Out-Null
    Copy-Item -Force $proxyKey (Join-Path $fgDir "key.pem")
  }
}

$proc = Start-Process -FilePath "java" -ArgumentList "-Xms512M -Xmx1G -jar server.jar nogui" -WorkingDirectory $serverDir -PassThru
Set-Content -Path $pidPath -Value $proc.Id -Encoding ascii
Write-Host "[backend] started pid=$($proc.Id) dir=$serverDir"
EOF

cat > "$APP_DIR/backend/stop-backend.ps1" <<'EOF'
$ErrorActionPreference = "SilentlyContinue"
$root = Split-Path -Parent $PSScriptRoot
$serverDir = Join-Path $root "backend\paper"
$pidPath = Join-Path $serverDir "server.pid"

if (-not (Test-Path $pidPath)) {
  Write-Host "[backend] no pid file"
  exit 0
}

$pid = Get-Content $pidPath
if (-not $pid) {
  Remove-Item $pidPath -Force
  exit 0
}

try {
  Stop-Process -Id ([int]$pid) -Force
  Write-Host "[backend] stopped pid=$pid"
} catch {
  Write-Host "[backend] pid not running: $pid"
}
Remove-Item $pidPath -Force -ErrorAction SilentlyContinue
EOF

cat > "$APP_DIR/README-WINDOWS.txt" <<'EOF'
velocity-go Windows package

1) Install Java 21+
2) Run start-all.bat (auto-downloads and starts Paper backend on first run)
3) To stop backend, run stop-all.bat

Default ports:
- Java clients -> 25577/TCP
- Bedrock clients (Geyser) -> 19132/UDP
- Backend server (Paper) -> 25565/TCP
EOF

echo "[5/6] create zip"
mkdir -p "$OUT_ROOT"
rm -f "$ZIP_PATH"
(
  cd "$OUT_ROOT"
  zip -qr "$(basename "$ZIP_PATH")" "$(basename "$APP_DIR")"
)

echo "[6/6] done"
echo "zip: $ZIP_PATH"
