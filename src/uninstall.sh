#!/bin/sh
set -eu
[ "${1-}" = upgrade ] && exit 0
docs=/mnt/us/documents
card=$docs/KindleTools.sh
[ ! -L "$docs" ] && [ ! -L "$card" ] || exit 1
# KPM also calls this without arguments when install.sh fails.
[ -d installed ] || exit 0
sh ./cards.sh restore-all
[ -f "$card" ] && cmp -s KindleTools.sh "$card" || exit 0
rm "$card"
