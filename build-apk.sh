#!/usr/bin/env bash
# Build an installable Android APK of the forwarder app (Linux or macOS).
# No sudo: downloads Node 22 and the Android SDK into .tools/ if needed.
# Needs Java 17 or newer (e.g. "sudo apt install openjdk-21-jdk-headless").
#
#   ./build-apk.sh           build mobile/eimsky-forwarder.apk (64-bit ARM phones)
#   ./build-apk.sh --all     also include older 32-bit ARM phones (slower build)
#
# Install the APK on an Android phone, open it and set the server address on
# the sign-in screen to the one ./start.sh prints for phones.
set -euo pipefail
cd "$(dirname "$0")"
ROOT=$PWD

ABIS=arm64-v8a
[ "${1:-}" = "--all" ] && ABIS=arm64-v8a,armeabi-v7a

command -v java >/dev/null 2>&1 || { echo "Java 17 or newer is needed: sudo apt install openjdk-21-jdk-headless"; exit 1; }

# Node 22 (same rule as mobile.sh).
NODE_VERSION=22.14.0
node_ok() {
  command -v node >/dev/null 2>&1 || return 1
  local v major minor; v=$(node -v 2>/dev/null | sed 's/^v//')
  major=${v%%.*}; minor=$(echo "$v" | cut -d. -f2)
  [ "${major:-0}" -gt 22 ] || { [ "${major:-0}" -eq 22 ] && [ "${minor:-0}" -ge 13 ]; }
}
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "Unsupported system"; exit 1 ;; esac
if ! node_ok; then
  if [ ! -x .tools/node/bin/node ]; then
    case "$(uname -m)" in x86_64|amd64) arch=x64 ;; aarch64|arm64) arch=arm64 ;; *) echo "Unsupported CPU"; exit 1 ;; esac
    echo "Downloading Node $NODE_VERSION…"
    mkdir -p .tools && rm -rf .tools/node
    curl -fsSL "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-${os}-${arch}.tar.gz" | tar -xz -C .tools
    mv ".tools/node-v${NODE_VERSION}-${os}-${arch}" .tools/node
  fi
  export PATH="$ROOT/.tools/node/bin:$PATH"
fi

# Android SDK command-line tools; Gradle fetches the rest on first build.
export ANDROID_HOME="${ANDROID_HOME:-$ROOT/.tools/android-sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
if [ ! -x "$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager" ]; then
  echo "Downloading the Android SDK tools (one time)…"
  mkdir -p "$ANDROID_HOME/cmdline-tools"
  tool=commandlinetools-linux-11076708_latest.zip
  [ "$os" = darwin ] && tool=commandlinetools-mac-11076708_latest.zip
  curl -fsSL -o /tmp/eimsky-clt.zip "https://dl.google.com/android/repository/$tool"
  rm -rf "$ANDROID_HOME/cmdline-tools/latest" "$ANDROID_HOME/cmdline-tools/cmdline-tools"
  unzip -q /tmp/eimsky-clt.zip -d "$ANDROID_HOME/cmdline-tools" && rm /tmp/eimsky-clt.zip
  mv "$ANDROID_HOME/cmdline-tools/cmdline-tools" "$ANDROID_HOME/cmdline-tools/latest"
fi
yes | "$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager" --licenses >/dev/null 2>&1 || true

cd mobile
stamp="$(node -v) $(cksum < package-lock.json)"
if [ ! -d node_modules ] || [ "$(cat node_modules/.eimsky-stamp 2>/dev/null)" != "$stamp" ]; then
  echo "Installing the app's packages…"
  rm -rf node_modules
  npm ci --no-audit --no-fund --loglevel=error
  echo "$stamp" > node_modules/.eimsky-stamp
fi

echo "Generating the Android project…"
CI=1 npx expo prebuild -p android --clean >/dev/null
echo "sdk.dir=$ANDROID_HOME" > android/local.properties

echo "Building the APK (the first build takes 10–20 minutes)…"
(cd android && NODE_ENV=production ./gradlew assembleRelease -PreactNativeArchitectures="$ABIS" --console=plain -q)
cp android/app/build/outputs/apk/release/app-release.apk eimsky-forwarder.apk
echo
echo "Done: $ROOT/mobile/eimsky-forwarder.apk ($(du -h eimsky-forwarder.apk | cut -f1))"
echo "Copy it to an Android phone and open it to install (allow installing from this source when asked)."
