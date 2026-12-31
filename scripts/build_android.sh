#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# 签名凭据与 keystore 同放 signing/keystore.env（只含 ANDROID_KEYSTORE_PASSWORD），容器环境变量可覆盖
if [ -f "$ROOT/signing/keystore.env" ]; then
  . "$ROOT/signing/keystore.env"
  export ANDROID_KEYSTORE_PASSWORD
fi
# keystore 路径与 alias 容器内固定，key 密码与 store 密码生成时相同
ANDROID_KEYSTORE_FILE="${ANDROID_KEYSTORE_FILE:-/app/signing/remlink-build.keystore}"
ANDROID_KEY_ALIAS="${ANDROID_KEY_ALIAS:-remlink}"
ANDROID_KEY_PASSWORD="${ANDROID_KEY_PASSWORD:-$ANDROID_KEYSTORE_PASSWORD}"
export ANDROID_KEYSTORE_FILE ANDROID_KEY_ALIAS ANDROID_KEY_PASSWORD

# 签名漂移会导致企微登记失效与无法覆盖升级，keystore 缺失一律拒绝构建，不回退现生成 keystore
if [ ! -f "$ANDROID_KEYSTORE_FILE" ]; then
  echo "错误：缺少固定签名 keystore（signing/remlink-build.keystore），签名漂移会导致企微登记失效与无法覆盖升级，拒绝构建" >&2
  exit 1
fi
if [ -z "${ANDROID_KEYSTORE_PASSWORD:-}" ]; then
  echo "错误：缺少签名密码。恢复 keystore 时应一并恢复 signing/keystore.env（含 ANDROID_KEYSTORE_PASSWORD），或手工创建该文件" >&2
  exit 1
fi

ARCH="${ARCH:-arm64}"
VERSION="$(tr -d '[:space:]' < version)"
BUILD_TYPE="${BUILD_TYPE:-debug}"
BUILD_DIR="$ROOT/build/android"
GEN_DIR="$(mktemp -d)"
trap 'rm -rf "$GEN_DIR"' EXIT

wails3 generate build-assets -dir "$GEN_DIR" \
  -name RemLink -productname "RemLink" \
  -productidentifier "com.remlink.client" \
  -productversion "$VERSION" -silent

rm -rf "$BUILD_DIR"
cp -a "$GEN_DIR/android" "$BUILD_DIR"
rm -f "$BUILD_DIR/main_android.go"
cp -a "$ROOT/android/app/src/main/." "$BUILD_DIR/app/src/main/"
mkdir -p "$BUILD_DIR/app/libs"
cp "$ROOT/android/app/libs/lib_wwapi-3.0.0.7.aar" "$BUILD_DIR/app/libs/"
for dir in "$BUILD_DIR"/app/src/main/res/mipmap-*; do
  cp "$ROOT/build/icon.png" "$dir/ic_launcher.png"
  cp "$ROOT/build/icon.png" "$dir/ic_launcher_round.png"
done

python3 - "$BUILD_DIR/app/build.gradle" "$VERSION" <<'PY'
import re, sys
p, ver = sys.argv[1], sys.argv[2]
s = open(p).read()
s = s.replace('applicationId = "com.wails.app"', 'applicationId = "com.remlink.client"')
s = s.replace('versionCode = 1', 'versionCode = %d' % (int(ver.split('.')[1]) * 100 + int(ver.split('.')[2])))
s = s.replace('versionName = "1.0"', 'versionName = "%s"' % ver)
s = s.replace("abiFilters 'arm64-v8a', 'x86_64'", "abiFilters 'arm64-v8a'")
# debug 变体同样走 ANDROID_KEYSTORE_FILE，容器默认 debug keystore 每次构建签名都不同
s = s.replace('''        debug {
            debuggable = true
        }''', '''        debug {
            debuggable = true
            signingConfig = hasKeystore ? signingConfigs.release : signingConfigs.debug
        }''')
s = s.replace('<string name="app_name">Wails App</string>', '<string name="app_name">RemLink</string>')
s = s.replace('dependencies {\n', "dependencies {\n    implementation files('libs/lib_wwapi-3.0.0.7.aar')\n", 1)
open(p, 'w').write(s)

pp = p.replace('build.gradle', 'proguard-rules.pro')
with open(pp, 'a') as f:
    f.write('\n-keep class com.tencent.wework.api.** { *; }\n')

sp = p.replace('build.gradle', 'src/main/res/values/strings.xml')
s = open(sp).read().replace('Wails App', 'RemLink')
open(sp, 'w').write(s)
PY

NDK_ROOT="${ANDROID_NDK_HOME:-${ANDROID_HOME:-${ANDROID_SDK_ROOT}}/ndk/29.0.14206865}"
TOOLCHAIN="$NDK_ROOT/toolchains/llvm/prebuilt/linux-x86_64"
export CC="$TOOLCHAIN/bin/aarch64-linux-android21-clang"
export CXX="$TOOLCHAIN/bin/aarch64-linux-android21-clang++"
export GOOS=android
export GOARCH=arm64
export CGO_ENABLED=1

mkdir -p "$BUILD_DIR/app/src/main/jniLibs/arm64-v8a"
# release 构建不带 Wails debug tag 与 gcflags，gradle 侧 debuggable 自动关闭
if [ "$BUILD_TYPE" = "release" ]; then
  GO_TAGS="android"
  GO_GCFLAGS=""
  GRADLE_TASK="assembleRelease"
else
  GO_TAGS="android,debug"
  GO_GCFLAGS='-gcflags=all=-l'
  GRADLE_TASK="assembleDebug"
fi

go build -buildmode=c-shared -tags "$GO_TAGS" -buildvcs=false $GO_GCFLAGS \
  -ldflags="-X remlink-client/base.appVer=$VERSION" \
  -o "$BUILD_DIR/app/src/main/jniLibs/arm64-v8a/libwails.so" .

cd "$BUILD_DIR"
mkdir -p "${HOME:-/root}/.android" "${GRADLE_USER_HOME:-/tmp/.gradle}"
chmod +x ./gradlew
./gradlew "$GRADLE_TASK" --no-daemon

mkdir -p "$ROOT/artifact-dist"
cp "app/build/outputs/apk/$BUILD_TYPE/app-$BUILD_TYPE.apk" "$ROOT/artifact-dist/RemLink-android-arm64-$BUILD_TYPE.apk"
if [ -n "${HOST_UID:-}" ]; then
  chown -R "${HOST_UID}:${HOST_GID:-$HOST_UID}" "$BUILD_DIR" "$ROOT/artifact-dist" || true
fi
echo "APK: $ROOT/artifact-dist/RemLink-android-arm64-$BUILD_TYPE.apk"
