#!/usr/bin/env bash
# 生成固定签名 keystore（signing/remlink-build.keystore）
# 签名是应用身份：文件丢失无法恢复原签名，只能换新重签，且企微需重新登记、用户需卸载重装。
# 密码自动生成并写入 signing/keystore.env，与 keystore 一起异地备份即可。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

KEYSTORE="signing/remlink-build.keystore"
STORE_PASS="${KEYSTORE_PASSWORD:-$(head -c 18 /dev/urandom | base64 | tr -d '\n')}"
ALIAS="${KEYSTORE_ALIAS:-remlink}"

if [ -f "$KEYSTORE" ]; then
  echo "已存在 $KEYSTORE。重签意味着：企微管理后台重新登记签名、所有用户卸载重装。"
  echo "如确要重签，先手动移走旧文件再执行。"
  exit 1
fi

mkdir -p signing
docker run --rm --user "$(id -u):$(id -g)" -v "$(pwd):/app" -w /app \
  remlink-android-builder:latest keytool -genkeypair -v \
  -keystore "$KEYSTORE" -alias "$ALIAS" \
  -keyalg RSA -keysize 2048 -validity 10950 \
  -storepass "$STORE_PASS" -keypass "$STORE_PASS" \
  -dname "CN=RemLink, OU=RemLink, O=RemLink, L=RemLink, ST=RemLink, C=CN"

umask 177
cat > signing/keystore.env <<EOF
export ANDROID_KEYSTORE_PASSWORD=$STORE_PASS
EOF

echo "已生成 $KEYSTORE（alias: $ALIAS）。签名凭据已写入 signing/keystore.env，请将 signing/ 整目录异地备份（keystore 与密码不分家）。"
