#!/bin/sh

build() {
    os=$1
    arch=$2
    echo "Building binary for OS $os and ARCH $arch ..."
    mkdir -p dist/$os.$arch
    GOOS=$os GOARCH=$arch go build -o dist/$os.$arch/ 
}

build linux amd64
build windows amd64
