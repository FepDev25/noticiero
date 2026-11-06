#!/usr/bin/env bash
set -euo pipefail
task_bin=${MI_NOTICIERO_BIN_DIR:-"$HOME/.local/bin"}
task_data=${XDG_DATA_HOME:-"$HOME/.local/share"}
task_stage=${DESTDIR:-}
rm -f -- "$task_stage$task_bin/mi-noticiero" "$task_stage$task_data/applications/local.mi_noticiero.desktop" "$task_stage$task_data/icons/hicolor/scalable/apps/mi-noticiero.svg"
printf 'Aplicación desinstalada. Noticias guardadas y configuración conservadas.\n'
