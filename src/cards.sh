#!/bin/sh
# Standalone restore: sh cards.sh restore-all
set -eu
umask 077
root=/mnt/us
state=$root/.kindle-tools-cards
db=$root/kmc/kpm/kpm.db

select_card() {
    id=$1
    package=kindle-hid-passthrough
    case "$id" in
        bt)
            name=BTManager.sh
            alt=$root/kindle_hid_passthrough/illusion/BTManager.sh
            ;;
        mapper)
            name=MapperManager.sh
            hash=02c5296dbecfd04075d15a60421407dafcc23450da59239c771ac9b747e97649
            alt=$root/kindle-button-mapper/illusion/MapperManager.sh
            alt_hash=$hash
            ;;
        ko)
            name=KOReader.sh
            hash=e2129bfdada7cc17e9a1ad9afc609a5104a866a6a881772aaaf06473c9cf0928
            package=koreader
            version=2026.7.2
            alt=$root/kmc/kpm/packages/koreader/launch.sh
            alt_hash=442a0436b78e66a5ce0dc0cd81713a0acc0f4a95c81db777e56eefd2802ada72
            ;;
        jobman)
            name=jobman.sh
            hash=329047881ef74446f977ef141faf830ac16b94f26e4dfd17a671a7f2412692e2
            package=jobman
            version=1.3.1
            alt=$root/jobman/jobman
            alt_hash=85c86811f116d9fbe78726f7a5b280a7504dc3db1b5fe63558083a2ffa36cd5b
            ;;
        *) exit 2 ;;
    esac
    card=$root/documents/$name
    saved=$state/$name.original
    journal=$state/$name.log
}

# Check every component of the fixed path, including dangling links.
safe() {
    path=$1
    while [ "$path" != / ]; do
        [ ! -L "$path" ] || return 1
        path=${path%/*}
        [ -n "$path" ] || break
    done
}

matches() {
    safe "$1" && [ -f "$1" ] && sum=$(sha256sum "$1") && [ "${sum%% *}" = "$2" ]
}

jobman_ready() {
    marker=$root/jobman/JOBMAN_INSTALLED
    safe "$marker" && [ -f "$marker" ] && [ -x "$alt" ] && command -v setsid >/dev/null
}

inspect() {
    safe "$card" && safe "$saved" && safe "$journal" && safe "$db" || return 1
    [ -d "$root/documents" ] && { [ ! -e "$state" ] || [ -d "$state" ]; } || return 1
    for f in "$card" "$saved" "$journal"; do
        [ ! -e "$f" ] || { [ -f "$f" ] && [ "$(stat -c %h "$f")" = 1 ]; } || return 1
    done
    installed=$(sqlite3 -readonly "$db" "SELECT version_major||'.'||version_minor||'.'||version_patch FROM installed_packages WHERE id='$package'") || return 1
    if [ -z "$installed" ]; then result=removed; return; fi
    if [ "$package" = kindle-hid-passthrough ]; then
        version=$installed
        case "$version" in
            3.21.1)
                bt_hash=ab7ea9cf9d874bfd69ed2f4919393e8c907e6f63cef507673f1613ae09049cd4
                mapper_hash=01e792ab6e203cd0b25ba351da5b832f10c043ed7cb38acf1941f2ea48f95646 ;;
            3.22.0)
                bt_hash=e26973564e951410d2044856002836a9e1a7649929c02b613ab8eab501502f79
                mapper_hash=0f91086a4702a6f07bf24c3683780fc882c320d23473e2c6892624b6b5f27c49 ;;
            *) result=unknown; return ;;
        esac
        if [ "$id" = bt ]; then hash=$bt_hash; alt_hash=$bt_hash; fi
    fi
    if [ "$installed" != "$version" ]; then result=unknown; return; fi
    if [ -e "$card" ] && ! matches "$card" "$hash"; then result=unknown; return; fi
    if [ -e "$saved" ] && ! matches "$saved" "$hash"; then result=corrupt; return; fi
    if [ ! -e "$card" ] && [ ! -e "$saved" ]; then result=missing; return; fi
    matches "$alt" "$alt_hash" || { result=unknown; return; }
    case "$id" in
        jobman)
            if [ -e "$card" ] && ! jobman_ready; then result=unknown; return; fi ;;
        bt) safe "$root/kindle_hid_passthrough/kindle-hid-passthrough" && [ -f "$root/kindle_hid_passthrough/kindle-hid-passthrough" ] || return 1 ;;
        mapper) matches "$root/kindle-button-mapper/kindle-button-mapper" "$mapper_hash" || { result=unknown; return; } ;;
        ko) matches "$root/koreader/koreader.sh" 99135d6711d96ac6c0c13aabb9c80b59292bd370ff527a9920de9aa37770bb51 || { result=unknown; return; } ;;
    esac
    if [ -e "$card" ]; then result=visible; else result=hidden; fi
}

log() {
    printf '%s %s %s %s %s\n' "$(date +%s)" "$name" "$version" "$hash" "$1" >> "$journal"
}

change() {
    case "$1" in
        hide) expected=visible ;;
        show) expected=hidden ;;
        *) exit 2 ;;
    esac
    inspect && [ "$result" = "$expected" ] || exit 1
    [ -d "$state" ] || mkdir "$state"
    log "$1-start"
    initial_version=$version
    inspect && [ "$result" = "$expected" ] && [ "$version" = "$initial_version" ] || exit 1
    if [ "$1" = hide ]; then
        # The old and new copies must both match the pinned digest.
        mv "$card" "$saved"
        matches "$saved" "$hash" || exit 1
    else
        # Exclusive creation protects a new card even if KPM just recreated it.
        (umask 022; set -C; cat "$saved" > "$card")
        matches "$card" "$hash" || exit 1
        sync
        rm "$saved"
    fi
    log "$1-done"
    sync
}

case "${1-}" in
    restore-all)
        failed=0
        for key in jobman bt mapper ko; do
            select_card "$key"
            if ! safe "$saved" || ! safe "$card"; then failed=1; continue; fi
            [ -e "$saved" ] && [ ! -e "$card" ] || continue
            inspect || { failed=1; continue; }
            case "$result" in
                hidden) change show ;;
                removed|unknown) echo "$name: $result, keeping backup" >&2 ;;
                *) failed=1 ;;
            esac
        done
        exit "$failed" ;;
    available|launch)
        [ "${2-}" = jobman ] || exit 2
        select_card jobman
        inspect && [ "$result" = hidden ] && jobman_ready || exit 1
        if [ "$1" = launch ]; then
            # The normal entry point tries to reopen the missing documents path.
            setsid sh "$saved" --detached </dev/null >/dev/null 2>&1 &
        fi ;;
    status|hide|show)
        select_card "${2-}"
        if [ "$1" = status ]; then inspect; echo "$result"; else change "$1"; fi ;;
    *) exit 2 ;;
esac
