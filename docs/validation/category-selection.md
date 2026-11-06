# Selección por categoría — 6 de noviembre de 2026

El usuario confirmó la corrección de las fuentes e indicó continuar con el paso 2, destacando el ruido de versiones de Codex/Claude. Se conservó la aplicación y el catálogo existentes; ampliar portales corresponde al paso siguiente.

## Comportamiento entregado

- Codex y Claude Code pasan a fuentes opcionales desactivadas inicialmente. Sus publicaciones ya almacenadas salen de las listas normales; una copia guardada permanece accesible. El usuario puede reactivarlos desde Personalizar y esa elección sobrevive al siguiente arranque.
- RSS/Atom/JSON conservan las etiquetas originales en `Article.Topics`. Las categorías propias siguen siendo asignaciones del usuario.
- Las reglas admiten inclusión OR por palabras, etiquetas o prefijos de rutas; las exclusiones por esos mismos campos prevalecen. Se comparan título/extracto y metadatos, sin enviar contenido a un LLM. Las palabras conservan la búsqueda por fragmento existente; las etiquetas se comparan por nombre completo; los parámetros de la URL no se interpretan como secciones.
- Personalizar permite editar los seis campos. Etiquetas y secciones están en un desplegable que permanece abierto al aplicar cambios. Aplicar un campo conserva los demás. Todo vacío incluye todas las noticias.
- El Comercio separa actualidad nacional, mundo y deportes. Plan V separa referencias nacionales e internacionales. IA prioriza productos, investigación y herramientas de modelos/agentes; Anime News Network conserva anime, manga y adaptaciones live action, reduciendo juegos y consolas. Crunchyroll excluye cuestionarios. Mundo mantiene su cobertura amplia y aparta secciones deportivas/de estilo de vida detectables.
- Las reglas se aplican a la caché. La instalación de valores por defecto es transaccional y versionada: respeta reglas personalizadas, categorías eliminadas y fuentes que el usuario quitó de su asignación inicial. Los cambios posteriores del usuario no se reinstalan en cada arranque.

## Evaluación con datos reales

Se trabajó sobre una copia aislada del perfil, enriquecida mediante el parser de producción con las respuestas de los medios descargadas durante la auditoría anterior. No se escribió en la base del usuario. La misma muestra se comparó antes y después de aplicar la selección, antes de la poda de treinta días; incluye la historia consumida de esos feeds.

| Categoría | Antes | Después |
| --- | ---: | ---: |
| Ecuador | 150 | 126 |
| Mundo y conflictos | 139 | 142 |
| LLMs y agentes | 640 | 227 |
| Deportes | 152 | 155 |
| Anime y manga | 205 | 169 |

Los cambios de cantidad combinan descartes y nuevas asignaciones: noticias internacionales y fútbol de El Comercio pasan a sus secciones correspondientes. Una noticia puede pertenecer a varias categorías y Portada conserva su deduplicación existente. El [informe de recuentos](category-selection-2026-11-06.json) conserva el detalle por medio.

Casos revisados: noticias paraguayas salen de Ecuador y entran en Mundo; Barcelona SC entra en Deportes; ventas de PlayStation/Switch salen de anime/manga; anuncios de modelos y herramientas permanecen en IA mientras se apartan casos comerciales y versiones técnicas. Una primera regla descartaba la adaptación de Wandance: se amplió a la etiqueta Live-Action para conservar ese tipo de noticias. También se conservó una noticia de ingeniería de agentes autónomos que no llevaba la etiqueta Product.

## Comprobaciones y límites

`make check test desktop-build`: exit 0 después de los últimos cambios. Incluye formato, Go vet, comprobación TypeScript, pruebas Go con detector de carreras, seis pruebas Node, instalación/desinstalación en staging y compilación nativa.

- Regresiones de selección positiva, exclusiones, tildes, etiquetas exactas, rutas independientes del query y filtros vacíos.
- Parser real con etiquetas RSS, Atom y JSON Feed.
- Reglas representativas del catálogo, incluidas noticias nacionales sobre hechos ocurridos en Nueva York, que se conservan en Ecuador por su sección de seguridad.
- SQLite: reclasificación de caché, conservación de guardada excluida de una categoría, reglas personalizadas, categorías eliminadas, asignaciones nuevas y respeto de la reactivación/limpieza posterior de filtros.
- Las reglas que requieren etiquetas limpian una sola vez los validadores HTTP de sus fuentes para que la próxima consulta solicite el feed completo; se conserva `Retry-After`/estado de reintento. Se observó el fallo con el ETag antiguo y luego el paso de la regresión. Las noticias antiguas que ya no entregue el feed pueden seguir sin etiquetas; las guardadas permanecen intactas.
- Seis pruebas Node, incluida serialización de los seis campos. El recorrido de navegador preparado también verifica la edición conservando etiquetas/rutas y el desplegable abierto, pero permanece sin ejecutar por las restricciones gráficas del entorno.
- El navegador integrado informó `No browser is available` y lista vacía. El intento con Playwright/Chromium falló al arrancar con `setsockopt: Operation not permitted`, antes de abrir la página. No se declara validación visual del formulario ni del host GTK.
- La revisión independiente no encontró problemas críticos ni importantes. Señaló la limitación de las etiquetas históricas; se añadió el restablecimiento de validadores descrito arriba y se revisó esa corrección sin hallazgos importantes.

Las reglas expresan una selección inicial aproximada y editable. No detectan todos los contextos, no garantizan todos los anuncios de funciones y no agrupan coberturas del mismo hecho. Las fuentes nuevas o una cobertura editorial más completa se abordan en el siguiente bloque.

## Instalar esta compilación

Cerrar la aplicación y ejecutar `make install-user`. La selección nueva se aplica al abrirla y las fuentes activas se consultan automáticamente. Los datos permanecen en el perfil habitual.
