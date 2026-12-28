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

# 优先使用 Homebrew 稳定版 Cellar；未通过 Homebrew 安装时回退官方 install.sh 布局（~/.config/mole）。
manual_script_dir_line=''
keg=''
if [[ -e $prefix/opt/mole ]]; then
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
    bin_src=$keg/libexec/bin
    lib_src=$keg/libexec/lib
    src_dirs=("$keg/libexec" "$bin_src" "$lib_src")
else
    raw_mole_home=${MOLE_HOME:-$HOME/.config/mole}
    [[ ! -L $raw_mole_home ]] || fail "拒绝符号链接手动安装目录 $raw_mole_home"
    mole_home=$(cd -P "$raw_mole_home" 2>/dev/null && pwd -P) || fail "找不到 Homebrew Mole 或手动安装目录 $raw_mole_home"
    [[ -d $mole_home/bin && -d $mole_home/lib ]] || fail "异常手动安装目录 $mole_home"
    [[ -f $mole_home/LICENSE && ! -L $mole_home/LICENSE ]] || fail '缺少有效的 LICENSE'
    entry=''
    for cand in "$prefix/bin/mole" /usr/local/bin/mole /opt/homebrew/bin/mole "$HOME/.local/bin/mole"; do
        if [[ -f $cand && ! -L $cand && -x $cand ]]; then
            entry=$cand
            break
        fi
    done
    [[ -n $entry ]] || fail '找不到手动安装的 Mole 入口脚本'
    version=$(sed -n 's/^VERSION="\([^"]*\)"/\1/p' "$entry" | head -n 1)
    [[ $version =~ ^[0-9]+(\.[0-9]+)+(_[0-9]+)?$ ]] || fail "无法从 $entry 解析版本号"
    manual_script_dir_line=$(grep -m 1 '^SCRIPT_DIR=' "$entry" || true)
    [[ -n $manual_script_dir_line ]] || fail "入口脚本缺少 SCRIPT_DIR 定义"
    script_raw=${manual_script_dir_line#SCRIPT_DIR=}
    if [[ $script_raw == \"*\" && ${#script_raw} -ge 2 ]]; then
        script_raw=${script_raw#\"}
        script_raw=${script_raw%\"}
    elif [[ $script_raw == \'*\' && ${#script_raw} -ge 2 ]]; then
        script_raw=${script_raw#\'}
        script_raw=${script_raw%\'}
    fi
    case $script_raw in
        '$HOME')        script_raw=$HOME ;;
        '${HOME}')      script_raw=$HOME ;;
        '$HOME'/*)      script_raw="$HOME/${script_raw#*/}" ;;
        '${HOME}'/*)    script_raw="$HOME/${script_raw#*/}" ;;
    esac
    [[ $script_raw != *'$'* && $script_raw != *'`'* ]] || fail "入口 SCRIPT_DIR 包含不支持的表达式: $manual_script_dir_line"
    script_home=$(cd -P "$script_raw" 2>/dev/null && pwd -P) || fail "入口 SCRIPT_DIR 无效: $script_raw"
    [[ $script_home == "$mole_home" ]] || fail "入口 SCRIPT_DIR ($script_home) 与 $mole_home 不一致"
    bin_src=$mole_home/bin
    lib_src=$mole_home/lib
    src_dirs=("$mole_home" "$bin_src" "$lib_src")
fi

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

# 仅允许真实的来源 bin、lib 目录，拒绝符号链接重定向。
for dir in "${src_dirs[@]}"; do
    [[ -d $dir && ! -L $dir ]] || fail "异常来源目录 $dir"
done

if [[ -n $manual_script_dir_line ]]; then
    cp -pX "$mole_home/LICENSE" "$stage/"
else
    cp -pX "$keg/LICENSE" "$stage/"
fi

# 只复制来源 bin 下的 .sh 脚本与已知 Go 二进制，拒绝符号链接、子目录与隐藏文件。
mkdir -p "$stage/libexec/bin"
while IFS= read -r -d '' src; do
    rel=${src#"$bin_src/"}
    [[ $rel != .* && $rel != */* && -f $src && ! -L $src ]] || fail "异常发布文件 $rel"
    case $rel in
        analyze-go | status-go | *.sh)
            cp -pX "$src" "$stage/libexec/bin/$rel"
            ;;
        *)
            fail "未授权文件 $rel"
            ;;
    esac
done < <(find "$bin_src" -mindepth 1 -print0)

# 只复制来源 lib 下的子目录与 .sh 脚本，拒绝符号链接、隐藏文件与非脚本文件。
mkdir -p "$stage/libexec/lib"
while IFS= read -r -d '' src; do
    rel=${src#"$lib_src/"}
    [[ $rel != .* && $rel != */.* && ! -L $src ]] || fail "异常发布路径 $rel"
    if [[ -d $src ]]; then
        mkdir -p "$stage/libexec/lib/$rel"
    elif [[ -f $src ]]; then
        [[ $rel == *.sh ]] || fail "未授权文件 $rel"
        mkdir -p "$stage/libexec/lib/$(dirname "$rel")"
        cp -pX "$src" "$stage/libexec/lib/$rel"
    else
        fail "异常文件类型 $rel"
    fi
done < <(find "$lib_src" -mindepth 1 -print0)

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
if [[ -z $manual_script_dir_line ]]; then
    if [[ -f $keg/libexec/mole && ! -L $keg/libexec/mole && -x $keg/libexec/mole ]]; then
        entry=$keg/libexec/mole
    elif [[ ! -L $keg/bin && -f $keg/bin/mole && ! -L $keg/bin/mole && -x $keg/bin/mole ]]; then
        entry=$keg/bin/mole
    else
        fail '无效的 Mole 入口'
    fi
fi

# 从只读入口生成新文件，确保打包后的 mole-runtime/mole 指向同级 libexec。
relative='SCRIPT_DIR="$(CDPATH= cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)/libexec"'
EXPECTED_TAP="SCRIPT_DIR=\"$keg/libexec\"" \
EXPECTED_CORE='SCRIPT_DIR="$(dirname "$SCRIPT_PATH")"' \
EXPECTED_MANUAL="$manual_script_dir_line" \
REPLACEMENT="$relative" \
awk '
    /^SCRIPT_DIR=/ {
        if (ENVIRON["EXPECTED_MANUAL"] != "") {
            if ($0 != ENVIRON["EXPECTED_MANUAL"]) exit 1
        } else {
            if ($0 != ENVIRON["EXPECTED_TAP"] && $0 != ENVIRON["EXPECTED_CORE"]) exit 1
        }
        $0 = ENVIRON["REPLACEMENT"]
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
