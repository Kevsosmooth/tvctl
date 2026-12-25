#!/bin/sh
# Cross-compiles tvlink into the app as libtvlink.so for 64- and 32-bit ARM TVs.
# Run from anywhere, before ./gradlew assembleRelease. GOOS=android turns on
# anet, which lists network interfaces on Android 11+; it needs -checklinkname=0.
# 32-bit ARM Android builds need cgo, so set ANDROID_NDK_HOME to an NDK (r27+).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
libs="$here/app/src/main/jniLibs"
ndk_bin="${ANDROID_NDK_HOME:?set ANDROID_NDK_HOME to an Android NDK}/toolchains/llvm/prebuilt/linux-x86_64/bin"
cd "$here/.."
build() {
	abi=$1 arch=$2
	shift 2
	mkdir -p "$libs/$abi"
	GOOS=android GOARCH="$arch" go build "$@" -trimpath -ldflags="-s -w -checklinkname=0" \
		-o "$libs/$abi/libtvlink.so" ./cmd/tvlink
	echo "built $libs/$abi/libtvlink.so"
}
CGO_ENABLED=0 build arm64-v8a arm64

# Go picks 64-bit time syscalls from the kernel version alone, but Android 8-10
# kills 32-bit apps that use them, even on a 5.x kernel (Fire TV Cube 3rd gen).
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
time32="$(go env GOROOT)/src/runtime/os_linux32.go"
sed 's/use64bitsTimeOn32bits = getKernelVersion().GE(5, 1)/use64bitsTimeOn32bits = false/' "$time32" >"$tmp/os_linux32.go"
if cmp -s "$time32" "$tmp/os_linux32.go"; then
	echo "Go's os_linux32.go changed: check the 32-bit time patch in $0" >&2
	exit 1
fi
printf '{"Replace":{"%s":"%s"}}\n' "$time32" "$tmp/os_linux32.go" >"$tmp/overlay.json"
CGO_ENABLED=1 GOARM=7 CC="$ndk_bin/armv7a-linux-androideabi26-clang" \
	build armeabi-v7a arm -overlay "$tmp/overlay.json"
