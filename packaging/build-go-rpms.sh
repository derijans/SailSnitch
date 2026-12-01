#!/bin/sh
set -eu

usage="usage: build-go-rpms.sh <repository dir> <rpmbuild top dir>"
repository=$(cd "${1:?$usage}" && pwd)
topdir=${2:?$usage}
version=$(sed -n 's/^Version:[[:space:]]*//p' "$repository/packaging/rpm/sailsnitch-daemon.spec")
source_name=sailsnitch-$version

make_source_tarball() {
    mkdir -p "$topdir/SOURCES"
    tar -C "$repository" --transform "s,^,$source_name/," -czf "$topdir/SOURCES/$source_name.tar.gz" \
        LICENSE daemon agent packaging
    chmod 0644 "$topdir/SOURCES/$source_name.tar.gz"
}

build_rpm() {
    rpmbuild -ba --target aarch64-linux --nodeps \
        --define "_topdir $topdir" \
        --define "__strip aarch64-linux-gnu-strip" \
        --define "_binary_payload w9.xzdio" \
        "$repository/packaging/rpm/$1.spec"
}

make_source_tarball
build_rpm sailsnitch-daemon
build_rpm sailsnitch-agent
