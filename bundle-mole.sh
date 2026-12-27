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
[[ -f $receipt && ! -L $receipt && $(plutil -extract source.tap raw "$receipt") == tw93/tap &&
   $(plutil -extract source.spec raw "$receipt") == stable &&
   $(plutil -extract source.versions.stable raw "$receipt") == "${version%_*}" ]] || fail 'Mole 安装凭据与稳定版不符'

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

# 只复制发布清单中的普通文件，拒绝子目录或文件链接，排除本地缓存、备份和额外脚本。
copy_group() {
    local dir=$1 name
    shift
    [[ $(cd -P "$keg/$dir" && pwd -P) == "$keg/$dir" ]] || fail "异常来源目录 $dir"
    mkdir -p "$stage/$dir"
    for name in "$@"; do
        [[ -f $keg/$dir/$name && ! -L $keg/$dir/$name ]] || fail "异常发布文件 $dir/$name"
        cp -pX "$keg/$dir/$name" "$stage/$dir/"
    done
}

[[ -f $keg/LICENSE && ! -L $keg/LICENSE ]] || fail '缺少有效的 LICENSE'
cp -pX "$keg/LICENSE" "$stage/"
copy_group libexec/bin analyze-go status-go {analyze,check,clean,completion,installer,optimize,purge,status,touchid,uninstall}.sh
copy_group libexec/lib/check {all,dev_environment,health_json}.sh
copy_group libexec/lib/clean {app_caches,apps,brew,caches,dev,hints,maven,project,purge_shared,system,user}.sh
copy_group libexec/lib/core {app_protection,base,commands,common,file_ops,help,log,sudo,timeout,ui}.sh
copy_group libexec/lib/manage {autofix,purge_paths,update,whitelist}.sh
copy_group libexec/lib/optimize {maintenance,tasks}.sh
copy_group libexec/lib/ui {app_selector,menu_paginated,menu_simple}.sh
copy_group libexec/lib/uninstall {batch,brew}.sh
for binary in "$stage"/libexec/bin/{analyze,status}-go; do
    [[ -x $binary ]] && lipo "$binary" -verify_arch "$cpu" || fail "不可执行或架构不符 $binary"
done

# 从只读入口生成新文件。Homebrew 的赋值格式变化时中止，避免打包绝对路径。
entry=$keg/bin/mole
[[ ! -L $keg/bin && -f $entry && ! -L $entry && -x $entry ]] || fail '无效的 Mole 入口'
relative='SCRIPT_DIR="$(CDPATH= cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)/libexec"'
awk -v expected="SCRIPT_DIR=\"$keg/libexec\"" -v replacement="$relative" '
    /^SCRIPT_DIR=/ { if ($0 != expected) exit 1; $0 = replacement; count++ }
    { print }
    END { if (count != 1) exit 1 }
' "$entry" > "$stage/mole" || fail '无法唯一定位 Homebrew SCRIPT_DIR'
chmod "$(stat -f '%Lp' "$entry")" "$stage/mole"

# 完整准备后才替换旧目录，新旧版本的文件不会混用。
if [[ -d $target ]]; then
    mv "$target" "$work/previous"
fi
mv "$stage" "$platform/"
printf '已准备 Mole %s → %s\n' "$version" "$target"
