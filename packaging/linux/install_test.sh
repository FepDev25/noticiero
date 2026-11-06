#!/usr/bin/env bash
set -euo pipefail
task_root=$(cd "$(dirname "$0")/../.." && pwd)
task_tmp=$(mktemp -d)
trap 'rm -rf "$task_tmp"' EXIT
mkdir -p "$task_tmp/data/mi-noticiero"
printf 'keep-saved-data' > "$task_tmp/data/mi-noticiero/news.db"
printf '#!/bin/sh\nprintf "fixture executable\\n"\n' > "$task_tmp/fixture"
export XDG_DATA_HOME="$task_tmp/data"
export MI_NOTICIERO_BIN_DIR="$task_tmp/bin with spaces"
export MI_NOTICIERO_BINARY="$task_tmp/fixture"
bash "$task_root/packaging/linux/install.sh"
test -x "$MI_NOTICIERO_BIN_DIR/mi-noticiero"
test -f "$XDG_DATA_HOME/applications/local.mi_noticiero.desktop"
test "$("$MI_NOTICIERO_BIN_DIR/mi-noticiero")" = 'fixture executable'
bash "$task_root/packaging/linux/uninstall.sh"
test ! -e "$MI_NOTICIERO_BIN_DIR/mi-noticiero"
test ! -e "$XDG_DATA_HOME/applications/local.mi_noticiero.desktop"
test "$(cat "$XDG_DATA_HOME/mi-noticiero/news.db")" = 'keep-saved-data'
printf 'PASS: instalación en ruta con espacios y desinstalación conservan los datos\n'
