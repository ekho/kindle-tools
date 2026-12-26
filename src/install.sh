#!/bin/sh
set -eu
(
    docs=/mnt/us/documents
    card=$docs/KindleTools.sh
    [ -d "$docs" ] && [ ! -L "$docs" ] && [ ! -L "$card" ] || exit 1
    if [ -e "$card" ]; then
        [ -f "$card" ] || exit 1
        cmp -s KindleTools.sh "$card" && exit 0
        # Only replace the exact unillustrated scriptlet shipped in 0.6.0–0.7.2.
        legacy=b6ba54be53c0492a71a4ffcb7cba7c4c04f5d3b5d97231c237039c95afc4173d
        [ "${1-}" = upgrade ] || exit 1
        digest=$(sha256sum "$card")
        [ "${digest%% *}" = "$legacy" ] || exit 1
        tmp=$(mktemp "$docs/.KindleTools.XXXXXX")
        trap 'rm "$tmp"' EXIT
        cat KindleTools.sh > "$tmp"
        cmp -s KindleTools.sh "$tmp"
        mv "$tmp" "$card"
        trap - EXIT
        exit 0
    fi
    # Exclusive creation avoids replacing an existing scriptlet.
    (set -C; cat KindleTools.sh > "$card")
    cmp -s KindleTools.sh "$card"
)
mkdir -p installed
