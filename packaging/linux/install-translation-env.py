"""Copy only the translation key into private XDG configuration; never evaluate .env."""
import os
from pathlib import Path
import re
import sys
import tempfile
source, target = map(Path, sys.argv[1:])
if not source.exists():
    sys.exit(0)
if source.stat().st_size > 65536:
    sys.exit('El archivo de configuración de traducción es demasiado grande.')
key = ''
for line in source.read_text().splitlines():
    line = line.strip()
    if line.startswith('export '):
        line = line[7:].strip()
    name, sep, value = line.partition('=')
    if not sep or name.strip() not in ('key', 'GOOGLE_TRANSLATE_API_KEY'):
        continue
    value = value.strip()
    if value.startswith(('"', "'")):
        quote = value[0]
        end = value.find(quote, 1)
        if end < 0:
            sys.exit('Formato de clave de traducción inválido.')
        value = value[1:end]
    else:
        value = value.split(' #', 1)[0].strip()
    if value and not re.fullmatch(r'[A-Za-z0-9_-]+', value):
        sys.exit('Formato de clave de traducción inválido.')
    key = value
if not key:
    sys.exit(0)
target.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
with tempfile.NamedTemporaryFile(mode='w', dir=target.parent, delete=False) as f:
    scratch = Path(f.name)
    f.write('GOOGLE_TRANSLATE_API_KEY=' + key + '\n')
try:
    os.chmod(scratch, 0o600)
    os.replace(scratch, target)
finally:
    scratch.unlink(missing_ok=True)
