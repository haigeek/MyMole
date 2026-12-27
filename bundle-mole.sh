#!/bin/bash
# MyGo 在收集平台资源前调用一次。默认准备本机架构，也可显式指定 GOARCH。
set -euo pipefail
export PATH=/usr/bin:/bin:/usr/sbin:/sbin
unset CDPATH
umask 022
cd -P "$(dirname "${BASH_SOURCE[0]}")"

fail() {
    printf 'bundle-mole: %s\n' "$*" >&2
    exit 1
}

[[ $(uname -s) == Darwin ]] || fail '需要 macOS 上的 Homebrew Mole'
case ${GOARCH:-$(uname -m)} in
    arm64)        arch=arm64; cpu=arm64;  prefix=/opt/homebrew ;;
    amd64|x86_64) arch=amd64; cpu=x86_64; prefix=/usr/local ;;
    *) fail '仅支持 darwin-arm64 和 darwin-amd64' ;;
esac

# 只信任当前 opt 链接指向的稳定版 Cellar 目录，不从 PATH 或用户配置查找 Mole。
keg=$(cd -P "$prefix/opt/mole" && pwd -P) || fail "找不到 $prefix/opt/mole"
version=${keg##*/}
[[ $keg == "$prefix/Cellar/mole/$version" && $version =~ ^[0-9]+(\.[0-9]+)+(_[0-9]+)?$ ]] || fail "异常安装路径 $keg"
receipt=$keg/INSTALL_RECEIPT.json
[[ -f $receipt && ! -L $receipt ]] || fail '缺少有效的 Mole 安装凭据'
tap=$(plutil -extract source.tap raw "$receipt") || fail '无法读取 Mole 安装来源'
spec=$(plutil -extract source.spec raw "$receipt") || fail '无法读取 Mole 安装规格'
stable=$(plutil -extract source.versions.stable raw "$receipt") || fail '无法读取 Mole 稳定版版本号'
[[ ( $tap == homebrew/core || $tap == tw93/tap ) &&
   $spec == stable &&
   $stable == "${version%_*}" ]] || fail 'Mole 安装凭据与稳定版不符'

platform=resources/darwin-$arch
target=$platform/mole-runtime
for dir in resources "$platform" "$target"; do
    [[ ! -L $dir && ( ! -e $dir || -d $dir ) ]] || fail "拒绝写入 $dir"
done
mkdir -p "$platform"
work=$(mktemp -d resources/.bundle-mole.XXXXXXXX)
stage=$work/mole-runtime
cleanup() {
    if [[ -d $work/previous && ! -e $target ]]; then
        mv "$work/previous" "$target" || return 1
    fi
    rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
mkdir "$stage"

# 仅允许真实的 libexec、libexec/bin 与 libexec/lib 目录，拒绝符号链接重定向。
for sub in libexec libexec/bin libexec/lib; do
    [[ -d $keg/$sub && ! -L $keg/$sub && $(cd -P "$keg/$sub" && pwd -P) == "$keg/$sub" ]] || fail "异常来源目录 $sub"
done

[[ -f $keg/LICENSE && ! -L $keg/LICENSE ]] || fail '缺少有效的 LICENSE'
cp -pX "$keg/LICENSE" "$stage/"

# 只复制 libexec/bin 下的 .sh 脚本与已知 Go 二进制，拒绝符号链接、子目录与隐藏文件。
mkdir -p "$stage/libexec/bin"
while IFS= read -r -d '' src; do
    rel=${src#"$keg/libexec/bin/"}
    [[ $rel != .* && $rel != */* && -f $src && ! -L $src ]] || fail "异常发布文件 libexec/bin/$rel"
    case $rel in
        analyze-go | status-go | *.sh)
            cp -pX "$src" "$stage/libexec/bin/$rel"
            ;;
        *)
            fail "未授权文件 libexec/bin/$rel"
            ;;
    esac
done < <(find "$keg/libexec/bin" -mindepth 1 -print0)

# 只复制 libexec/lib 下的子目录与 .sh 脚本，拒绝符号链接、隐藏文件与非脚本文件。
mkdir -p "$stage/libexec/lib"
while IFS= read -r -d '' src; do
    rel=${src#"$keg/libexec/lib/"}
    [[ $rel != .* && $rel != */.* && ! -L $src ]] || fail "异常发布路径 libexec/lib/$rel"
    if [[ -d $src ]]; then
        mkdir -p "$stage/libexec/lib/$rel"
    elif [[ -f $src ]]; then
        [[ $rel == *.sh ]] || fail "未授权文件 libexec/lib/$rel"
        mkdir -p "$stage/libexec/lib/$(dirname "$rel")"
        cp -pX "$src" "$stage/libexec/lib/$rel"
    else
        fail "异常文件类型 libexec/lib/$rel"
    fi
done < <(find "$keg/libexec/lib" -mindepth 1 -print0)

for required in libexec/bin/analyze.sh libexec/bin/status.sh libexec/bin/clean.sh libexec/bin/uninstall.sh libexec/lib/core/common.sh; do
    [[ -f $stage/$required ]] || fail "缺少必需组件 $required"
done
for exec_script in libexec/bin/analyze.sh libexec/bin/status.sh; do
    [[ -x $stage/$exec_script ]] || fail "必需脚本不可执行 $exec_script"
done
for binary in "$stage"/libexec/bin/analyze-go "$stage"/libexec/bin/status-go; do
    [[ -f $binary && -x $binary ]] && lipo "$binary" -verify_arch "$cpu" || fail "不可执行或架构不符 $binary"
done

# 兼容 homebrew/core（libexec/mole）与旧版 tw93/tap（bin/mole）两种入口布局。
if [[ -f $keg/libexec/mole && ! -L $keg/libexec/mole && -x $keg/libexec/mole ]]; then
    entry=$keg/libexec/mole
elif [[ ! -L $keg/bin && -f $keg/bin/mole && ! -L $keg/bin/mole && -x $keg/bin/mole ]]; then
    entry=$keg/bin/mole
else
    fail '无效的 Mole 入口'
fi

# 从只读入口生成新文件，确保打包后的 mole-runtime/mole 指向同级 libexec。
relative='SCRIPT_DIR="$(CDPATH= cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)/libexec"'
awk -v expected_tap="SCRIPT_DIR=\"$keg/libexec\"" \
    -v expected_core='SCRIPT_DIR="$(dirname "$SCRIPT_PATH")"' \
    -v replacement="$relative" '
    /^SCRIPT_DIR=/ {
        if ($0 != expected_tap && $0 != expected_core) exit 1
        $0 = replacement
        count++
    }
    { print }
    END { if (count != 1) exit 1 }
' "$entry" > "$stage/mole" || fail '无法唯一定位 Mole SCRIPT_DIR'
chmod "$(stat -f '%Lp' "$entry")" "$stage/mole"

# 完整准备后才替换旧目录，新旧版本的文件不会混用。
if [[ -d $target ]]; then
    mv "$target" "$work/previous"
fi
mv "$stage" "$platform/"
printf '已准备 Mole %s → %s\n' "$version" "$target"
