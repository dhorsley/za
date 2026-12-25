#!/usr/bin/env bash
set -euo pipefail

readonly SOURCE_NAME="mon.za"
readonly TARGET="/usr/bin/monza"
readonly EXPECTED_SHEBANG="#!/usr/bin/env za"
readonly TARGET_MODE="755"

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
source_path="${script_dir}/${SOURCE_NAME}"

if [[ ! -f "$source_path" ]]; then
    echo "install-monza: missing source file: $source_path" >&2
    exit 1
fi

first_line="$(head -n 1 -- "$source_path")"
if [[ "$first_line" != "$EXPECTED_SHEBANG" ]]; then
    echo "install-monza: $source_path must start with: $EXPECTED_SHEBANG" >&2
    exit 1
fi

install_cmd=(install -m "0755" -- "$source_path" "$TARGET")
if [[ "$EUID" -eq 0 ]]; then
    "${install_cmd[@]}"
else
    if ! command -v sudo >/dev/null 2>&1; then
        echo "install-monza: root privileges required; run as root or install sudo" >&2
        exit 1
    fi
    sudo "${install_cmd[@]}"
fi

installed_mode="$(stat -c '%a' -- "$TARGET")"
if [[ "$installed_mode" != "$TARGET_MODE" ]]; then
    echo "install-monza: $TARGET mode is $installed_mode, expected $TARGET_MODE" >&2
    exit 1
fi

printf 'installed %s -> %s (mode %s)\n' "$source_path" "$TARGET" "$installed_mode"
