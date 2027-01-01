#!/bin/sh
set -eu

out=${1:-THIRD_PARTY_LICENSES.md}

{
    cat <<'HEADER'
# Third-party licenses

OpenFlow8 is distributed under GPL-3.0-only. The licenses below apply to
third-party Go modules compiled into the Linux build. This file is generated
by `scripts/generate-licenses.sh`; regenerate it after changing dependencies.

HEADER
    go list -deps -f '{{if .Module}}{{printf "%s %s %s" .Module.Path .Module.Version .Module.Dir}}{{end}}' . \
        | sort -u \
        | grep -v '^github.com/thesle/openflow8 ' \
        | while read -r module version dir; do
            [ -n "$module" ] || continue
            printf '\n## %s %s\n\n' "$module" "$version"
            found=0
            for file in "$dir"/LICENSE* "$dir"/COPYING* "$dir"/PATENTS*; do
                if [ -f "$file" ]; then
                    found=1
                    printf '### %s\n\n' "$(basename "$file")"
                    cat "$file"
                    printf '\n'
                fi
            done
            if [ "$found" -eq 0 ]; then
                echo 'No license file was found in the module root; inspect the upstream module before redistribution.'
                echo
            fi
        done
} > "$out"
