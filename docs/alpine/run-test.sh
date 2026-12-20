#!/bin/sh
# Build the Alpine libffi Za binary, then run the PCRE2 FFI test image.
#
# Usage:
#   docs/alpine/run-test.sh [--no-docker]
#   ZA_BINARY=/path/to/za.alpine.ffi docs/alpine/run-test.sh
#
# Environment:
#   CC              optional musl C compiler override for ./build alpineffi
#                   (auto-detected: gcc on Alpine, musl-gcc elsewhere)
#   ZA_BINARY       prebuilt Alpine FFI binary; skips ./build alpineffi
#   DOCKER          docker command (default: docker)
#   ZA_ALPINE_IMAGE image tag (default: za-alpine-ffi)

set -eu

usage() {
    cat <<'EOF'
Usage: docs/alpine/run-test.sh [--no-docker]
       ZA_BINARY=/path/to/za.alpine.ffi docs/alpine/run-test.sh

Builds za.alpine.ffi via ./build alpineffi (the build detects gcc on Alpine and
musl-gcc/x86_64-linux-musl-gcc elsewhere; set CC to override), copies it into
a temporary Docker build context with docs/alpine/Dockerfile, pcre2.mod and
test_pcre2.za, builds the runtime image and runs test_pcre2.za as the entry
point.

Options:
  --no-docker    stop after building and report the binary path
  -h, --help     show this help

Environment:
  CC              optional musl C compiler override for ./build alpineffi
  ZA_BINARY       prebuilt Alpine FFI binary (skips the build)
  DOCKER          docker command (default: docker)
  ZA_ALPINE_IMAGE image tag (default: za-alpine-ffi)
EOF
}

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd -P)
repo_root=$(CDPATH= cd -- "$script_dir/../.." && pwd -P)
docker_cmd=${DOCKER:-docker}
image=${ZA_ALPINE_IMAGE:-za-alpine-ffi}
no_docker=0

for arg in "$@"; do
    case "$arg" in
        --no-docker) no_docker=1 ;;
        -h|--help) usage; exit 0 ;;
        *)
            echo "unknown option: $arg" >&2
            usage >&2
            exit 2
            ;;
    esac
done

workdir=$(mktemp -d "${TMPDIR:-/tmp}/za-alpine-run.XXXXXX")
trap 'rm -rf "$workdir"' EXIT HUP INT TERM

if [ -n "${ZA_BINARY:-}" ]; then
    if [ ! -f "$ZA_BINARY" ]; then
        echo "ZA_BINARY not found: $ZA_BINARY" >&2
        exit 1
    fi
    za_bin=$ZA_BINARY
else
    install_dir="$workdir/install"
    mkdir -p "$install_dir"
    echo "Building za.alpine.ffi ..."
    (cd "$repo_root" && ./build alpineffi strip -path "$install_dir")
    za_bin="$repo_root/za.alpine.ffi"
    if [ ! -f "$za_bin" ]; then
        echo "build did not produce $za_bin" >&2
        exit 1
    fi
fi

if [ "$no_docker" -eq 1 ]; then
    echo "build complete: $za_bin"
    exit 0
fi

ctx="$workdir/context"
mkdir -p "$ctx"
cp "$script_dir/Dockerfile" "$script_dir/pcre2.mod" "$script_dir/test_pcre2.za" "$ctx/"
cp "$za_bin" "$ctx/za"

echo "Building runtime image $image ..."
"$docker_cmd" build -q -t "$image" "$ctx"
echo "Running PCRE2 FFI test in $image ..."
"$docker_cmd" run --rm "$image"
