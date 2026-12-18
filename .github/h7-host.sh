#!/usr/bin/env bash
set -Eeuo pipefail
target=cbda36165dfccb0128705d37a13bdb8dcab5494a
tree=738cfba35c74248c28a142a053d1a6794e17e3ea
root=$PWD
tmp=$(mktemp -d)
git worktree add --detach "$tmp/src" "$target"
cd "$tmp/src"
test "$(git rev-parse HEAD^{tree})" = "$tree"
git log -1 --format='TARGET %H %T'
go version
export GOWORK=off GOFLAGS=''
if [[ $1 == linux ]]; then
    git worktree add --detach "$tmp/old" 501c8d5161686b386be58c16eacef4fbafc094d9
    (cd "$tmp/old" && go build -o "$tmp/old-cli" ./cli)
    go build -o "$tmp/new-cli" ./cli
    python3 "$root/.github/h7-review.py" "$tmp"
    SIC_RACE=1 bash tools/qualify-h7.sh
    go test -shuffle=731 -count=2 -timeout=15m ./...
    python3 "$root/.github/h7-mutations.py"
    test -z "$(git status --porcelain)"
    echo H7_LINUX_REPLAY_PASS
    exit
fi
export PATH="$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/emulator:$ANDROID_HOME/platform-tools:$PATH"
ndk=${ANDROID_NDK_LATEST_HOME:-$ANDROID_NDK_HOME}
bin=$ndk/toolchains/llvm/prebuilt/linux-x86_64/bin
cat "$ndk/source.properties"
export GOOS=android CGO_ENABLED=1
GOARCH=arm64 CC="$bin/aarch64-linux-android28-clang" go build -o "$tmp/sic-arm64" ./cli
file "$tmp/sic-arm64"
echo H7_ARM64_BUILD_ONLY
image='system-images;android-35;google_apis;x86_64'
sdkmanager --install 'emulator' "$image" > "$tmp/sdk.log" || { tail "$tmp/sdk.log"; exit 1; }
export ANDROID_AVD_HOME="$HOME/.android/avd"
mkdir -p "$ANDROID_AVD_HOME"
avdmanager create avd -f -n sic -k "$image" -d pixel_2 -p "$ANDROID_AVD_HOME/sic.avd" <<< no
test -f "$ANDROID_AVD_HOME/sic.avd/config.ini"
if [[ ! -f "$ANDROID_AVD_HOME/sic.ini" ]]; then
    printf 'avd.ini.encoding=UTF-8\npath=%s/sic.avd\ntarget=android-35\n' "$ANDROID_AVD_HOME" > "$ANDROID_AVD_HOME/sic.ini"
fi
emulator -list-avds | tee "$tmp/avds"
grep -Fx sic "$tmp/avds"
adb start-server
sudo chgrp "$(id -gn)" /dev/kvm
sudo chmod g+rw /dev/kvm
emulator -avd sic -no-window -no-audio -no-boot-anim -no-snapshot -gpu swiftshader_indirect -accel on >"$tmp/boot.log" 2>&1 &
pid=$!
trap 'tail -25 "$tmp/boot.log"; kill "$pid" 2>/dev/null || true' EXIT
export GOARCH=amd64 CC="$bin/x86_64-linux-android28-clang"
go build -o "$tmp/sic" ./cli
go list ./... > "$tmp/packages"
while read -r pkg; do
    go test -c -o "$tmp/${pkg##*/}.test" "$pkg"
done < "$tmp/packages"
kill -0 "$pid"
timeout 120 adb wait-for-device
for i in {1..100}; do
    if [[ $(adb shell getprop sys.boot_completed) == 1 ]]; then break; fi
    sleep 2
done
test "$(adb shell getprop sys.boot_completed)" = 1
adb shell getprop ro.build.fingerprint
test "$(adb shell getprop ro.product.cpu.abi)" = x86_64
d=/data/local/tmp/sic
adb shell mkdir -p "$d/src" "$d/tmp"
git archive "$target" | adb shell -T "cd $d/src && tar -xf -"
adb push "$tmp/sic" "$tmp"/*.test "$d/"
adb shell "chmod 755 $d/sic $d/*.test"
count=0
while read -r pkg; do
    rel=${pkg#github.com/RobertP-SyndicateLabs/SIC-lang/}
    echo "ANDROID_SUITE $rel"
    adb shell -n -T "cd $d/src/$rel && TMPDIR=$d/tmp HOME=$d/tmp $d/${pkg##*/}.test -test.timeout=10m -test.count=1" | tee "$tmp/result"
    grep -Fx PASS "$tmp/result"
    count=$((count+1))
done < "$tmp/packages"
test "$count" -eq 4
echo ANDROID_PACKAGE_COUNT=$count
cat > "$tmp/device" <<'PY'
#!/usr/bin/env python3
import pathlib, shlex, subprocess, sys
src = pathlib.Path(sys.argv[-1])
dest = '/data/local/tmp/sic/' + src.name
def adb(*args):
    return subprocess.run(['adb', *args], stdin=subprocess.DEVNULL, capture_output=True, check=True).stdout
adb('push', str(src), dest)
if adb('shell','-n','-T',shlex.join(['cat',dest])) != src.read_bytes():
    raise SystemExit('input transfer mismatch')
cmd = shlex.join(['/data/local/tmp/sic/sic', *sys.argv[1:-1], dest])
proc = subprocess.run(['adb','shell','-T', cmd], capture_output=True)
if adb('shell','-n','-T',shlex.join(['cat',dest])) != src.read_bytes():
    raise SystemExit('source changed')
sys.stdout.buffer.write(proc.stdout)
sys.stderr.buffer.write(proc.stderr.replace(dest.encode(), bytes(src)))
sys.exit(proc.returncode)
PY
chmod +x "$tmp/device"
python3 tools/h66_cli_conformance.py "$tmp/device"
python3 tools/h71_differential.py "$tmp/device"
test -z "$(git status --porcelain)"
echo H7_ANDROID_X86_64_EXECUTION_PASS
