#!/usr/bin/env bash
set -euo pipefail
task_root=$(cd "$(dirname "$0")/../.." && pwd)
task_binary=${MI_NOTICIERO_BINARY:-"$task_root/dist/mi-noticiero"}
task_bin=${MI_NOTICIERO_BIN_DIR:-"$HOME/.local/bin"}
task_data=${XDG_DATA_HOME:-"$HOME/.local/share"}
task_stage=${DESTDIR:-}
task_config=${XDG_CONFIG_HOME:-"$HOME/.config"}
task_env=${MI_NOTICIERO_ENV_FILE:-"$task_root/.env"}
case "$task_config" in /*) ;; *) echo 'La ruta de configuración debe ser absoluta.' >&2; exit 1;; esac
case "$task_bin:$task_data" in /*:/*) ;; *) echo 'Las rutas de instalación deben ser absolutas.' >&2; exit 1;; esac
test -f "$task_binary" || { echo 'Primero ejecuta make desktop-build.' >&2; exit 1; }
install -d "$task_stage$task_bin" "$task_stage$task_data/applications" "$task_stage$task_data/icons/hicolor/scalable/apps"
install -m 755 "$task_binary" "$task_stage$task_bin/mi-noticiero"
install -m 644 "$task_root/packaging/linux/mi-noticiero.svg" "$task_stage$task_data/icons/hicolor/scalable/apps/mi-noticiero.svg"
python3 - "$task_root/packaging/linux/mi-noticiero.desktop.in" "$task_stage$task_data/applications/local.mi_noticiero.desktop" "$task_bin/mi-noticiero" <<'PY'
from pathlib import Path
import sys
path=sys.argv[3]
for char,replacement in [('\\','\\\\'),('"','\\"'),('`','\\`'),('$','\\$'),('%','%%')]:
    path=path.replace(char,replacement)
Path(sys.argv[2]).write_text(Path(sys.argv[1]).read_text().replace('@EXEC@','"'+path+'"'))
PY
chmod 644 "$task_stage$task_data/applications/local.mi_noticiero.desktop"
python3 "$task_root/packaging/linux/install-translation-env.py" "$task_env" "$task_stage$task_config/mi-noticiero/translation.env"
if [ -z "$task_stage" ] && command -v update-desktop-database >/dev/null; then
    update-desktop-database "$task_data/applications" >/dev/null 2>&1 || true
fi
printf 'Instalado Mi Noticiero. Entrada del lanzador: %s\n' "$task_stage$task_data/applications/local.mi_noticiero.desktop"
