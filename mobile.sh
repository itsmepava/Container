#!/usr/bin/env bash
# Run the forwarder mobile app in your browser for local testing (Linux or macOS).
# No sudo: if your Node.js is older than 22.13 it downloads Node 22 into .tools/
# for this project only. Start the server first with ./start.sh in another terminal.
#
#   ./mobile.sh              open the app in your browser
#   ./mobile.sh --phone      run it on your phone with Expo Go (same Wi-Fi as this computer)
#   ./mobile.sh --port 9000  if you started the server with ./start.sh --port 9000
set -euo pipefail
cd "$(dirname "$0")"

PORT=8080
MODE=web
while [ $# -gt 0 ]; do
  case "$1" in
    --phone) MODE=phone ;;
    --port) PORT=${2:?--port needs a number}; shift ;;
    *) echo "Unknown option: $1 (use --phone or --port N)"; exit 1 ;;
  esac
  shift
done

NODE_VERSION=22.14.0
node_ok() {
  command -v node >/dev/null 2>&1 || return 1
  local v major minor; v=$(node -v 2>/dev/null | sed 's/^v//')
  major=${v%%.*}; minor=$(echo "$v" | cut -d. -f2)
  [ "${major:-0}" -gt 22 ] || { [ "${major:-0}" -eq 22 ] && [ "${minor:-0}" -ge 13 ]; }
}

if ! node_ok; then
  if [ ! -x ".tools/node/bin/node" ]; then
    case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "Unsupported system: $(uname -s)"; exit 1 ;; esac
    case "$(uname -m)" in x86_64|amd64) arch=x64 ;; aarch64|arm64) arch=arm64 ;; *) echo "Unsupported CPU: $(uname -m)"; exit 1 ;; esac
    echo "Your Node.js is older than 22.13. Downloading Node $NODE_VERSION for this project (one time, about 30 MB)…"
    mkdir -p .tools
    rm -rf .tools/node ".tools/node-v${NODE_VERSION}-${os}-${arch}"
    curl -fsSL "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-${os}-${arch}.tar.gz" | tar -xz -C .tools
    mv ".tools/node-v${NODE_VERSION}-${os}-${arch}" .tools/node
  fi
  export PATH="$PWD/.tools/node/bin:$PATH"
fi
echo "Using Node $(node -v)"

if ! curl -fsS "http://localhost:${PORT}/healthz" >/dev/null 2>&1; then
  echo
  echo "The Eimsky server isn't running on port ${PORT}."
  echo "Start it in another terminal with ./start.sh, then run ./mobile.sh again."
  exit 1
fi

cd mobile
# Reinstall when the lockfile or the Node version changed since the last install.
stamp="$(node -v) $(cksum < package-lock.json)"
if [ ! -d node_modules ] || [ "$(cat node_modules/.eimsky-stamp 2>/dev/null)" != "$stamp" ]; then
  echo "Installing the mobile app's packages (first run takes a minute)…"
  rm -rf node_modules
  npm ci --no-audit --no-fund --loglevel=error
  echo "$stamp" > node_modules/.eimsky-stamp
fi

if [ "$MODE" = "phone" ]; then
  # The phone reaches this computer over Wi-Fi, so use its network address.
  IP=""
  if command -v ipconfig >/dev/null 2>&1 && [ "$(uname -s)" = "Darwin" ]; then IP=$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || true); fi
  if [ -z "$IP" ] && command -v hostname >/dev/null 2>&1; then IP=$(hostname -I 2>/dev/null | awk '{print $1}'); fi
  if [ -z "$IP" ] && command -v ip >/dev/null 2>&1; then IP=$(ip route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src"){print $(i+1); exit}}'); fi
  if [ -z "$IP" ]; then echo "Couldn't find this computer's Wi-Fi address. Run: ./mobile.sh --phone after connecting to Wi-Fi."; exit 1; fi
  if ! curl -fsS "http://${IP}:${PORT}/healthz" >/dev/null 2>&1; then
    echo "The server isn't reachable at http://${IP}:${PORT}. Check that ./start.sh is running and your firewall allows port ${PORT}."
    exit 1
  fi
  echo
  echo "1. Install \"Expo Go\" on your phone (App Store or Google Play)."
  echo "2. Make sure the phone is on the same Wi-Fi as this computer."
  echo "3. Scan the QR code below: iPhone with the Camera app, Android from inside Expo Go."
  echo "Sign in with 0770000001 or 0770000002; the code shows on screen. Press Ctrl+C to stop."
  echo "(Push notifications need a full app build; everything else works in Expo Go.)"
  echo
  export EXPO_PUBLIC_API_URL="http://${IP}:${PORT}"
  exec npx expo start --go --lan
fi

echo
echo "Opening the forwarder app. Sign in with 0770000001 or 0770000002; the code shows on screen."
echo "Press Ctrl+C to stop."
echo
export EXPO_PUBLIC_API_URL="http://localhost:${PORT}"
exec npx expo start --web --port 8081
