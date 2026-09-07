#!/bin/bash
# The script builds project distribution
build_stamp=$(date +%Y-%m-%d-%H-%M)
build_dir=build/$build_stamp
public_dir=$build_dir/public

rm -r $build_dir
mkdir -p $public_dir
go mod download
go build -o $build_dir

cd front
npm install
npm run build
mv dist/* ../$public_dir

cd ../build
tar -czf apanel_$build_stamp.tar.gz apanel
