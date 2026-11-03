#!/bin/bash
# The script builds project distribution
set -e
build_stamp=$(date +%Y-%m-%d-%H-%M)
build_dir=build/apanel
public_dir=$build_dir/public

rm -rf $build_dir
mkdir -p $public_dir

# The frontend is built first: it is embedded into the binary too, which then runs without public/
(cd front && npm install && npm run build)
find internal/webui/dist -mindepth 1 ! -name README -delete
cp -r front/dist/. internal/webui/dist/
cp -r front/dist/. $public_dir/

go mod download
# Builds from a tag report it as their version, others are development builds that can't update themselves
version=$(git describe --tags --exact-match 2>/dev/null || echo dev)
# Static (no cgo), like the releases: it runs on any distro, also when "apanel connect" uploads it to a server
CGO_ENABLED=0 go build -ldflags "-X apanel/internal/version.Version=$version" -o $build_dir

cd build
tar -czf apanel_$build_stamp.tar.gz apanel
