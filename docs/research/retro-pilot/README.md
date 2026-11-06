# Herramientas del piloto retro

Prototipo de investigación desechable, independiente del módulo de la aplicación. No usar su HTML directamente en el lector: no ofrece la sanitización, límites de red, gestión de errores y validación necesarios para producción.

Se ejecutó con Go 1.27.0 y `codeberg.org/readeck/go-readability/v2 v2.1.3`. La auditoría usa la biblioteca estándar de Python. Pillow se usó aparte para validar las imágenes y revisar una hoja de contacto.

## Repetir extracción y auditoría sobre las capturas

Desde esta carpeta:

```sh
go run . /tmp/mi-noticiero-retro-pilot
python3 assess.py /tmp/mi-noticiero-retro-pilot
```

La carpeta de entrada debe contener `manifest.json` (array de artículos) y `{id}.html` por artículo. Campos de cada entrada: `id`, `group` (`comercio`, `bbc` o `chelsea`), `url`, `finalUrl`, `title`, `published`, `httpStatus`, `downloadSHA256`, `downloadedAt`, `feedBody`, `feedExcerpt` y `feedImages`. `feedBody` es el contenido HTML suministrado por el feed, vacío si no hay contenido completo.

El ejecutable crea `{id}.readable.html`, `{id}.readable.txt`, `{id}.adapted.html` y `readability-results.json`. La auditoría crea `assessment.json`, `{id}.selected.txt` y `{id}.missing.txt`. Esas salidas pueden contener artículos completos y deben mantenerse fuera de Git. Una ejecución nueva reemplaza las salidas; no es el mecanismo de conservación de ediciones.

Para una muestra nueva hay que capturar los tres feeds enlazados en el informe y seleccionar sus primeras diez URL distintas sin reemplazos. Descargar HTML público respetando redirecciones HTTPS, tiempos y tamaños máximos, y registrar estado HTTP, URL final, fecha y SHA-256. Las capturas originales temporales permiten repetir exactamente la extracción mientras existan; volver a pedir las URL más tarde no reproduce la misma revisión del sitio.

La auditoría compara bloques editoriales normalizados de al menos 30 caracteres. Su referencia depende de selectores por portal: **no es una prueba universal de integridad** ni una prueba independiente del adaptador. Revisar manualmente cuando cambie el sitio.

## Verificar la evidencia publicada

```sh
python3 verify_evidence.py ../../validation/retro-pilot-2026-11-06.json
```

Comprueba consistencia de las 30 mediciones, exclusiones y el digest de candidatos. No vuelve a contactar a los portales ni demuestra por sí sola integridad de las capturas.
