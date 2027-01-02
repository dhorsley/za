# Stock Micro syntax definitions

These files are syntax definitions from the Micro editor
(https://github.com/zyedidia/micro, MIT license; see LICENSE.micro).
`json.yaml` has its malformed quoted-key `statement` rule corrected locally so
JSON object keys are highlighted as keys.

They are installed system-wide in `/usr/local/share/za/syntax/` or
`/usr/share/za/syntax/` (or the platform's standard system data directory; the
Mon `install.sh` installs them under its prefix) and loaded by RTUI widgets and
applications using the syntax filetype name, for example `.syntax "yaml"` or
`.syntax "dockerfile"`. `ZA_SYNTAX_DIR` can specify additional system syntax
directories (path-list separated) for custom installation prefixes.

User-defined inline `.syntax` maps/YAML definitions remain supported by the
RTUI widget API.
