#!/usr/bin/env bash
set -euo pipefail

readonly SOURCE_NAME="mon.za"
readonly EXPECTED_SHEBANG="#!/usr/bin/env za"
readonly TARGET_MODE="755"

prefix="${MONZA_PREFIX:-${PREFIX:-/usr/local}}"
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
source_path="${script_dir}/${SOURCE_NAME}"

usage() {
    cat <<EOF
Usage: install.sh [--prefix <dir>]

Install ${SOURCE_NAME} as <prefix>/bin/monza (default prefix: /usr/local).
Environment: MONZA_PREFIX or PREFIX may set the default prefix.
EOF
}

while (($# > 0)); do
    case "$1" in
        --prefix)
            if (($# < 2)); then
                echo "install-monza: --prefix requires a directory" >&2
                exit 2
            fi
            prefix="$2"
            shift 2
            ;;
        --prefix=*)
            prefix="${1#--prefix=}"
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "install-monza: unknown argument: $1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if [[ -z "$prefix" || "$prefix" != /* ]]; then
    echo "install-monza: prefix must be an absolute path: $prefix" >&2
    exit 2
fi
prefix="${prefix%/}"
[[ -n "$prefix" ]] || prefix="/"
target="${prefix}/bin/monza"

if [[ ! -f "$source_path" ]]; then
    echo "install-monza: missing source file: $source_path" >&2
    exit 1
fi

first_line="$(head -n 1 -- "$source_path")"
if [[ "$first_line" != "$EXPECTED_SHEBANG" ]]; then
    echo "install-monza: $source_path must start with: $EXPECTED_SHEBANG" >&2
    exit 1
fi

install_cmd=(install -D -m "0755" -- "$source_path" "$target")
needs_sudo=false
if [[ "$EUID" -ne 0 ]]; then
    probe="$(dirname -- "$target")"
    while [[ ! -e "$probe" && "$probe" != "/" ]]; do
        probe="$(dirname -- "$probe")"
    done
    if [[ ! -w "$probe" ]] || [[ -e "$target" && ! -w "$target" ]]; then
        needs_sudo=true
    fi
fi
if [[ "$needs_sudo" == true ]]; then
    if ! command -v sudo >/dev/null 2>&1; then
        echo "install-monza: root privileges required; run as root or install sudo" >&2
        exit 1
    fi
    sudo "${install_cmd[@]}"
else
    "${install_cmd[@]}"
fi

installed_mode="$(stat -c '%a' -- "$target")"
if [[ "$installed_mode" != "$TARGET_MODE" ]]; then
    echo "install-monza: $target mode is $installed_mode, expected $TARGET_MODE" >&2
    exit 1
fi

printf 'installed %s -> %s (mode %s)\n' "$source_path" "$target" "$installed_mode"
