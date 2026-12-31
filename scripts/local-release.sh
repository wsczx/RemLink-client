#!/bin/bash
# 本机一键发布：构建各平台客户端 + 发 GitHub Release + 同步 Gitee 镜像
#
# 依赖：docker、gh（已登录或 GH_TOKEN）、jq
# 可选：GITEE_TOKEN 或 git config gitee.token（不配则跳过 Gitee 同步）
#
# 用法：
#   ./scripts/local-release.sh
#   TARGETS="windows/amd64" ./scripts/local-release.sh

set -euo pipefail

REPO_PUBLIC="wsczx/RemLink-client"
GITEE_REMOTE="${GITEE_REMOTE:-gitee}"
TARGETS="${TARGETS:-windows/amd64 windows/arm64 linux/amd64 linux/arm64 macos/universal android/arm64}"

c_red()    { printf '\033[31m%s\033[0m\n' "$*"; }
c_green()  { printf '\033[32m%s\033[0m\n' "$*"; }
c_yellow() { printf '\033[33m%s\033[0m\n' "$*"; }
c_blue()   { printf '\033[34m==> %s\033[0m\n' "$*"; }

log()  { printf '    %s\n' "$*"; }
die()  { c_red "错误：$*" >&2; exit 1; }
warn() { c_yellow "警告：$*"; }

curl_api() {
  curl -sS --connect-timeout 10 --max-time 60 --retry 3 "$@"
}

extract_changelog() {
  awk -v ver="$1" '
    $0 == "## " ver { f=1; next }
    /^## / && f     { exit }
    f               { print }
  ' CHANGELOG.md
}

for _arg in "$@"; do
  case "$_arg" in
    -h|--help)
      awk '!/^#!/ && /^#/ { sub(/^# ?/, ""); print; next } !/^#/ && NR>1 { exit }' "$0"
      exit 0
      ;;
    *) die "未知参数：$_arg（用 -h 查看用法）" ;;
  esac
done

VER="$(tr -d '[:space:]' < version)"
[ -n "$VER" ] || die "version 文件为空"
COMMIT="$(git rev-parse HEAD)"
BRANCH="$(git rev-parse --abbrev-ref HEAD)"

c_blue "发布 v${VER} (${BRANCH}@${COMMIT:0:8})  目标: ${TARGETS}"

command -v gh     >/dev/null || die "未安装 gh（apt install gh）"
command -v docker >/dev/null || die "未安装 docker"
command -v jq     >/dev/null || die "未安装 jq（apt install jq）"

gh auth token >/dev/null 2>&1 || die "gh 未登录，请先 'gh auth login' 或设置 GH_TOKEN"
docker info >/dev/null 2>&1   || die "docker daemon 未运行"

if [ -n "$(git status --porcelain)" ]; then
  warn "工作区存在未提交改动，构建内容可能与版本号不一致"
  if [ -t 0 ]; then
    _ans=""
    read -r -p "继续？[y/N] " _ans || die "已取消"
    [ "$_ans" = "y" ] || [ "$_ans" = "Y" ] || die "已取消"
  else
    die "非交互环境，请先提交改动再发布"
  fi
fi

body=$(extract_changelog "v${VER#v}")
[ -z "$body" ] && body=$(extract_changelog "${VER#v}")
body=$(printf '%s\n' "$body" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' | sed '/./,$!d')
[ -z "$body" ] && body="RemLink-Client v${VER} 发布"

c_blue "构建各平台产物"
rm -rf artifact-dist
mkdir -p artifact-dist
for target in $TARGETS; do
  os="${target%/*}"
  arch="${target#*/}"
  if [ "$os" = "android" ]; then
    # 只发布 release APK，debug 版不进 Release
    make build-android-release || die "构建 ${os}/${arch} 失败"
    target="artifact-dist/RemLink-android-arm64-release.apk"
  else
    bash scripts/build_docker.sh "$os" "$arch" || die "构建 ${os}/${arch} 失败"
    if [ "$os" = "darwin" ] || [ "$os" = "macos" ]; then
      target="artifact-dist/remlink-client-${os}-${arch}.app.zip"
    elif [ "$os" = "linux" ]; then
      target="artifact-dist/remlink-client-linux-${arch}.tar.gz"
    else
      target="artifact-dist/remlink-client-${os}-${arch}.exe"
    fi
  fi
  [ -f "$target" ] || die "未找到构建产物: $target"
  log "产物: $target"
done
ls artifact-dist/* >/dev/null 2>&1 || die "artifact-dist 为空，无产物可发布"

c_blue "发布到 GitHub Release"
if gh release view "v${VER}" -R "$REPO_PUBLIC" >/dev/null 2>&1; then
  gh release delete "v${VER}" -R "$REPO_PUBLIC" -y --cleanup-tag \
    || die "删除已存在的 GitHub Release 失败（网络问题），请稍后重试"
fi

git tag "v${VER}" "${COMMIT}" 2>/dev/null || git tag -f "v${VER}" "${COMMIT}" 2>/dev/null || true
gh release create "v${VER}" -R "$REPO_PUBLIC" \
  --target "$COMMIT" \
  -t "RemLink-Client v${VER}" -n "$body" artifact-dist/* \
  || die "GitHub Release 创建失败"
log "GitHub: https://github.com/${REPO_PUBLIC}/releases/tag/v${VER}"

GITEE_TOKEN="${GITEE_TOKEN:-$(git config --get gitee.token 2>/dev/null || true)}"
gitee_api="https://gitee.com/api/v5/repos/${REPO_PUBLIC}"

sync_gitee() {
  git push "$GITEE_REMOTE" "refs/tags/v${VER}" 2>/dev/null \
    || git push -f "$GITEE_REMOTE" "${COMMIT}:refs/tags/v${VER}" 2>/dev/null \
    || warn "Gitee tag 推送失败，继续尝试创建 Release"

  old_id=$(curl_api "${gitee_api}/releases/tags/v${VER}?access_token=${GITEE_TOKEN}" \
    | jq -r '.id // empty' 2>/dev/null || true)
  if [ -n "$old_id" ]; then
    curl_api -X DELETE \
      "${gitee_api}/releases/${old_id}?access_token=${GITEE_TOKEN}" >/dev/null \
      || warn "Gitee 旧 release 删除失败"
  fi

  resp=$(curl_api -X POST "${gitee_api}/releases" \
    -d "access_token=${GITEE_TOKEN}" \
    -d "target_commitish=${COMMIT}" \
    --data-urlencode "tag_name=v${VER}" \
    --data-urlencode "name=RemLink-Client v${VER}" \
    --data-urlencode "body=${body}")

  release_id=$(echo "$resp" | jq -r '.id // empty' 2>/dev/null || true)
  if [ -z "$release_id" ]; then
    warn "Gitee release 创建失败，跳过。响应: $resp"
    return 0
  fi

  shopt -s nullglob
  for f in artifact-dist/*; do
    curl_api -sf -X POST \
      "${gitee_api}/releases/${release_id}/attach_files?access_token=${GITEE_TOKEN}" \
      -F "file=@${f}" >/dev/null \
      || warn "$(basename "$f") 上传 Gitee 失败"
  done
  log "Gitee: https://gitee.com/${REPO_PUBLIC}/releases/tag/v${VER}"
}

if [ -z "${GITEE_TOKEN:-}" ]; then
  c_yellow "提示：未配置 Gitee token，跳过 Gitee 同步"
elif ! git remote get-url "$GITEE_REMOTE" >/dev/null 2>&1; then
  c_yellow "提示：无 ${GITEE_REMOTE} remote，跳过 Gitee 同步"
else
  c_blue "同步 Gitee 镜像"
  sync_gitee
fi

c_green "==> 发布完成 v${VER}"
