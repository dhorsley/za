#!/usr/bin/env bash
set -euo pipefail

readonly SOURCE_NAME="mon.za"
readonly EXPECTED_SHEBANG="#!/usr/bin/env za"
readonly TARGET_MODE="755"

prefix="${MONZA_PREFIX:-${PREFIX:-/usr/local}}"
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
source_path="${script_dir}/${SOURCE_NAME}"
syntax_source_dir="${script_dir}/../../../shared/syntax"

usage() {
    cat <<EOF
Usage: install.sh [--prefix <dir>]

Install ${SOURCE_NAME} as <prefix>/bin/monza and its stock syntax definitions
in <prefix>/share/za/syntax (default prefix: /usr/local).
Environment: MONZA_PREFIX or PREFIX may set the default prefix.
Custom prefixes other than /usr or /usr/local require ZA_SYNTAX_DIR to point
at <prefix>/share/za/syntax for runtime syntax highlighting.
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
syntax_target_dir="${prefix}/share/za/syntax"

if [[ ! -f "$source_path" ]]; then
    echo "install-monza: missing source file: $source_path" >&2
    exit 1
fi
if [[ ! -d "$syntax_source_dir" ]]; then
    echo "install-monza: missing syntax directory: $syntax_source_dir" >&2
    exit 1
fi

first_line="$(head -n 1 -- "$source_path")"
if [[ "$first_line" != "$EXPECTED_SHEBANG" ]]; then
    echo "install-monza: $source_path must start with: $EXPECTED_SHEBANG" >&2
    exit 1
fi

shopt -s nullglob
syntax_sources=("$syntax_source_dir"/*.yaml)
shopt -u nullglob
if ((${#syntax_sources[@]} == 0)); then
    echo "install-monza: no syntax definitions found in $syntax_source_dir" >&2
    exit 1
fi
if [[ -f "${syntax_source_dir}/LICENSE.micro" ]]; then
    syntax_sources+=("${syntax_source_dir}/LICENSE.micro")
fi

needs_sudo=false
if [[ "$EUID" -ne 0 ]]; then
    for destination in "$target" "$syntax_target_dir"; do
        probe="$(dirname -- "$destination")"
        while [[ ! -e "$probe" && "$probe" != "/" ]]; do
            probe="$(dirname -- "$probe")"
        done
        if [[ ! -w "$probe" ]] || [[ -e "$destination" && ! -w "$destination" ]]; then
            needs_sudo=true
            break
        fi
    done
fi
if [[ "$needs_sudo" == true ]]; then
    if ! command -v sudo >/dev/null 2>&1; then
        echo "install-monza: root privileges required; run as root or install sudo" >&2
        exit 1
    fi
    run_install() { sudo "$@"; }
else
    run_install() { "$@"; }
fi

run_install install -D -m "0755" -- "$source_path" "$target"
for syntax_source in "${syntax_sources[@]}"; do
    syntax_name="$(basename -- "$syntax_source")"
    run_install install -D -m "0644" -- "$syntax_source" "${syntax_target_dir}/${syntax_name}"
done

installed_mode="$(stat -c '%a' -- "$target")"
if [[ "$installed_mode" != "$TARGET_MODE" ]]; then
    echo "install-monza: $target mode is $installed_mode, expected $TARGET_MODE" >&2
    exit 1
fi

printf 'installed %s -> %s (mode %s)\n' "$source_path" "$target" "$installed_mode"
printf 'installed %d syntax definitions -> %s\n' "$((${#syntax_sources[@]} - $( [[ -f "${syntax_source_dir}/LICENSE.micro" ]] && echo 1 || echo 0 )))" "$syntax_target_dir"
if [[ "$prefix" != "/usr" && "$prefix" != "/usr/local" ]]; then
    printf 'note: custom prefix detected; enable syntax highlighting with: export ZA_SYNTAX_DIR=%q\n' "$syntax_target_dir"
fi
