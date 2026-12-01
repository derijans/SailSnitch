#!/bin/sh
set -eu

build_dir=${1:?usage: app-clang-tidy.sh <app build dir with compile_commands.json> <sysroot with usr/include and cxx/<gcc version>>}
sysroot=${2:?usage: app-clang-tidy.sh <app build dir with compile_commands.json> <sysroot with usr/include and cxx/<gcc version>>}
cxx_headers=$(find "$sysroot/cxx" -mindepth 1 -maxdepth 1 -type d | head -n 1)
cxx_target_headers="$cxx_headers/aarch64-meego-linux-gnu"

database_dir=$(mktemp -d)
trap 'rm -rf "$database_dir"' EXIT

move_target_include_paths_under_sysroot() {
    sed "s# /usr/include# $sysroot/usr/include#g" "$build_dir/compile_commands.json" >"$database_dir/compile_commands.json"
}

list_app_sources() {
    sed -n 's/^ *"file": "\(.*\.cpp\)",\{0,1\}$/\1/p' "$database_dir/compile_commands.json" |
        grep -v -e '_autogen/' |
        tr '\n' '\0'
}

move_target_include_paths_under_sysroot
list_app_sources |
    xargs -0 clang-tidy -p "$database_dir" --quiet \
        --extra-arg=--target=aarch64-linux-gnu \
        --extra-arg="--sysroot=$sysroot" \
        --extra-arg=-nostdinc++ \
        --extra-arg=-Wno-enum-constexpr-conversion \
        --extra-arg="-isystem$cxx_headers" \
        --extra-arg="-isystem$cxx_target_headers"
