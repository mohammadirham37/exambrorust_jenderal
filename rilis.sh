#!/bin/bash
# Menerbitkan rilis dari hasil GitHub Actions: ./rilis.sh <run-id> <catatan.md>
# Menandatangani APK dan paket pembaruan dengan kunci lokal (tidak pernah di-commit),
# lalu membuat latest.json yang dibaca aplikasi untuk mengetahui versi baru.
set -euo pipefail
RUN=$1 NOTES=$(realpath "$2")
cd "$(dirname "$0")"; ROOT=$PWD
REPO=mohammadirham37/exambrorust_jenderal
BT=$(ls -d ~/Library/Android/sdk/build-tools/* | sort -V | tail -1)
[ "$(gh run view "$RUN" -R $REPO --json conclusion -q .conclusion)" = success ] || { echo "CI $RUN belum sukses"; exit 1; }
SHA=$(gh run view "$RUN" -R $REPO --json headSha -q .headSha)
V=$(git show "$SHA:desktop/src-tauri/tauri.conf.json" | sed -nE 's/^  "version": "(.*)",/\1/p')
W=$(mktemp -d); mkdir "$W/out"; echo "Rilis $V di $W/out"
for a in android desktop-Linux desktop-Windows desktop-macOS; do gh run download "$RUN" -R $REPO -n $a -D "$W/$a"; done
cd "$W"
cp desktop-Windows/release/bundle/nsis/*_"$V"_*.exe out/ExamBro-Windows.exe
cp desktop-macOS/universal*/release/bundle/dmg/*_"$V"_*.dmg out/ExamBro-macOS.dmg
cp desktop-Linux/release/bundle/deb/*.deb out/ExamBro-Linux.deb
cp desktop-Linux/release/bundle/rpm/*.rpm out/ExamBro-Linux.rpm
cp desktop-Linux/release/bundle/appimage/*_"$V"_*.AppImage out/ExamBro-Linux.AppImage

# APK
prop() { sed -n "s/^$1=//p" "$ROOT/mobile/keystore.properties"; }
"$BT/zipalign" -f -P 16 4 android/release/app-release-unsigned.apk a.apk
KP=$(prop storePassword) PP=$(prop keyPassword) "$BT/apksigner" sign --v4-signing-enabled false \
  --ks "$ROOT/mobile/$(prop storeFile)" --ks-key-alias "$(prop keyAlias)" \
  --ks-pass env:KP --key-pass env:PP --out out/ExamBro-Android.apk a.apk 2>/dev/null
BADGING=$("$BT/aapt2" dump badging out/ExamBro-Android.apk)
[[ $BADGING == *"versionName='$V'"* ]] || { echo "Versi APK tidak sama dengan desktop ($V)"; exit 1; }

# Pembaruan macOS memakai arsip .app, bukan .dmg
mkdir dmg; hdiutil attach -nobrowse -readonly -mountpoint dmg out/ExamBro-macOS.dmg >/dev/null
COPYFILE_DISABLE=1 tar -C dmg -czf out/ExamBro-macOS.app.tar.gz "ExamBro Jenderal.app"
hdiutil detach dmg >/dev/null

export TAURI_SIGNING_PRIVATE_KEY_PATH=$ROOT/desktop/exambro-updater.key
TAURI_SIGNING_PRIVATE_KEY_PASSWORD=$(cat "$ROOT/desktop/exambro-updater.password"); export TAURI_SIGNING_PRIVATE_KEY_PASSWORD
for f in Windows.exe macOS.app.tar.gz Linux.deb Linux.rpm Linux.AppImage; do
  npx --yes @tauri-apps/cli@2 signer sign --app-version "$V" "$W/out/ExamBro-$f" >/dev/null
done
V=$V REPO=$REPO python3 - <<'PY'
import json, os
v, repo = os.environ['V'], os.environ['REPO']
def item(f):
    return {'url': f'https://github.com/{repo}/releases/download/v{v}/{f}', 'signature': open(f'out/{f}.sig').read().strip()}
mac, app = item('ExamBro-macOS.app.tar.gz'), item('ExamBro-Linux.AppImage')
json.dump({'version': v, 'platforms': {
    'windows-x86_64': item('ExamBro-Windows.exe'), 'darwin-aarch64': mac, 'darwin-x86_64': mac,
    'linux-x86_64': app, 'linux-x86_64-deb': item('ExamBro-Linux.deb'), 'linux-x86_64-rpm': item('ExamBro-Linux.rpm'),
}}, open('out/latest.json', 'w'), indent=2)
PY
rm out/*.sig
[ -z "${COBA:-}" ] || { echo "COBA: tidak diterbitkan"; exit 0; }
gh release create "v$V" -R $REPO --target "$SHA" --title "ExamBro Jenderal $V" --notes-file "$NOTES" --latest out/*
