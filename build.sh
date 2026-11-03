#!/bin/bash
# The script builds project distribution
build_stamp=$(date +%Y-%m-%d-%H-%M)
build_dir=build/apanel
public_dir=$build_dir/public

rm -r $build_dir
mkdir -p $public_dir
go mod download
# Builds from a tag report it as their version, others are development builds that can't update themselves
version=$(git describe --tags --exact-match 2>/dev/null || echo dev)
go build -ldflags "-X apanel/internal/version.Version=$version" -o $build_dir

cd front
npm install
npm run build
mv dist/* ../$public_dir

cd ../build
tar -czf apanel_$build_stamp.tar.gz apanel
