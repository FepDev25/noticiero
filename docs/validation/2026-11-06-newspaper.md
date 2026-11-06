# Integración del periódico retro

## Alcance

Modal interno GTK/WebKit con selección combinada de temas y fuentes, portada automática, seis artículos por página, lectura dentro del periódico, fotografías en tinta/color, tamaño de texto, traducción de la revisión congelada, guardado individual y hemeroteca de ediciones. La fuente de cabecera está incrustada, sin CDN. No se publica un servidor web de producción.

## Comprobaciones ejecutadas

- `make check test desktop-build`: correcto. Go fmt/vet, suite Go con detector de carreras, comprobación TypeScript, 14 pruebas de estado existentes y 3 de composición editorial, pruebas del instalador y compilación nativa.
- Pruebas nuevas de SQLite: unión/deduplicación, presupuesto equilibrado de candidatos entre secciones, snapshots que sobreviven a actualización/poda/borrado de categoría/reinicio, tres recientes y conservación explícita, fotos compartidas, eliminación de imágenes huérfanas, pertenencia de fotos a una edición, prohibición de sobrescribir y guardado de revisión congelada.
- Pruebas de extracción: RSS completo, rechazo de enlaces explícitos de continuación, párrafos/subtítulos de BBC, cuerpo de Guardian sin módulos relacionados, directos, restricciones, texto insuficiente, sanitización y ausencia de cuerpo verificable.
- Pruebas de red/fotos: destinos HTTPS acotados, redirección a destino no admitido, raster frente a SVG, dimensiones y rechazo de PNG/WebP truncados aun con cabecera válida. La imagen se decodifica completamente después de comprobar el límite dimensional. Las descargas tienen límites de bytes y tiempo.
- Prueba de integración de la fachada: crear mediante RPC, conservar, listar sin cuerpos/credenciales y traducir el texto de la edición aunque cambie el caché. Traducción con proveedor simulado, sin usar la clave real de Google.
- `dist/mi-noticiero --profile-dir /tmp/mi-noticiero-newspaper-self-check --self-check`: almacenamiento correcto, 42 fuentes, 10 categorías y 12 seguimientos. Perfil aislado.
- Instalación en staging bajo `/tmp/mi-noticiero-newspaper-stage`: correcta; no reemplaza la instalación personal.

## Repetición del piloto con el código de producción

Se reprodujeron las treinta capturas de [la investigación](../research/2026-11-06-periodico-retro-piloto.md) mediante un transporte HTTP en memoria. Se usaron las páginas y fotos originales del piloto, con URL normalizada como en la ingesta real. No se contactó a los portales ni a Google.

Resultado: **28/30 candidatos**, **dos seguimientos en directo excluidos**, **28 imágenes locales**. Los 56 pedidos de recursos se resolvieron desde las capturas. Al comparar con los mismos bloques editoriales estáticos de referencia se recuperaron **812/812**, sin omisiones. Se guardó la edición, se podó el caché y se releyeron todos los artículos e imágenes sin nuevos pedidos de recursos.

Esto verifica la integración con las revisiones capturadas el 6 de noviembre, no una segunda auditoría en vivo ni una garantía universal de integridad. Los datos temporales de la prueba están en `/tmp/mi-noticiero-newspaper-integration`, fuera de Git. No se versionan artículos completos ni fotografías.

## Comprobaciones gráficas bloqueadas

La herramienta Browser no encontró navegadores conectados. Se intentaron las suites Playwright existente y nueva con Chromium local; ambas fallaron antes de abrir una página: `setsockopt: Operation not permitted`, seguido de `SIGTRAP` al arrancar Chromium/Crashpad. La apertura nativa con un perfil aislado tampoco pudo inicializar GTK en esta sesión.

Por tanto, **no se da por comprobado el renderizado, las capturas, el teclado o la interacción gráfica**. No son pruebas fallidas de una pantalla concreta: el entorno impidió iniciar los motores gráficos. El aspecto deriva de la maqueta que el usuario aprobó, pero esa referencia no sustituye ejecutar la integración.

La regresión preparada en `frontend/tests/newspaper-browser.cjs` cubre selección, creación, paginación, lectura, color, tamaño, traducción, guardado, conservación/reapertura, Escape, cancelación y respuestas tardías, anchos 1440/1024/760/390 y ausencia de peticiones externas. Para ejecutarla en una sesión gráfica o entorno con Chromium habilitado:

```sh
PLAYWRIGHT_MODULE=/ruta/al/modulo/playwright CHROMIUM_EXECUTABLE=/usr/bin/chromium make test-e2e
```

Las pruebas de navegador usan un puente simulado y no sustituyen comprobar el host GTK/WebKit real en GNOME.

## Límites iniciales

- 12 artículos por defecto, opciones de interfaz hasta 24; máximo nativo de 36 y 180 candidatos, con reparto entre secciones.
- Tres trabajadores de descarga, 50 segundos de preparación y 12 segundos por recurso. Una foto fallida no elimina un artículo completo. Si vence el plazo con artículos aptos, se conserva ese subconjunto.
- RSS con cuerpo suficiente y sin marcadores explícitos de truncamiento; HTML solo de los tres portales del piloto, sin automatizar sesiones ni resolver restricciones de acceso. El criterio de cuerpo suficiente es conservador, no una prueba universal de completitud.
- Imágenes de `media.elcomercio.com`, `ichef.bbci.co.uk` e `i.guim.co.uk`, hasta 3 MiB por recurso y 16 megapíxeles antes de decodificar. Otros RSS pueden aportar texto sin foto. No se conservan imágenes interiores ni videos.
- Créditos y pies disponibles se mantienen por artículo; si no se encuentran, se atribuye la imagen a la publicación original sin inventar autoría.
- No hay maquetación asistida por LLM ni textos generados. La vista previa usa el extracto original de la fuente o el comienzo del artículo, recortado para la portada.

## Revisión independiente y correcciones

Un revisor independiente examinó la rama completa. Señaló cuatro casos corregidos antes de integrar:

1. Cancelación nativa de traducción al cerrar o abandonar el artículo. La petición lleva un token; cancelarlo interrumpe el HTTP y evita lotes posteriores. También se recuerda brevemente una cancelación que llegue antes de registrar la petición. La regresión nativa se observó fallar y después pasar con `-race`.
2. Rechazo de archivos con cabecera de imagen válida pero sin píxeles completos. Se añadió `golang.org/x/image/webp v0.47.0` para decodificar WebP, además de los decodificadores estándar. `x/text` pasa a `v0.43.0`, requerido por esa versión. Los hashes se contrastaron con los registros oficiales de `sum.golang.org`; `go mod verify` pasó. Los PNG truncados pasaban antes del cambio y se rechazan después; las 28 fotos reales del piloto siguen entrando.
3. Marcas de guardado de la interfaz que persistían tras quitar un artículo en Guardadas. Se invalidan al reabrir el modal, permitiendo guardarlo otra vez; se amplió la regresión de navegador para ese ciclo. Su ejecución gráfica sigue bloqueada en este entorno.
4. La retención se aplicaba al crear ediciones, pero no al quitar conservación. Ahora ambas operaciones mantienen tres recientes y limpian imágenes huérfanas. Una edición antigua que salga de la retención al desmarcarse vuelve al selector con una explicación. La regresión pasó de seis copias indebidas a tres.

El cuarto caso se trató como un defecto funcional de retención y consumo de disco, aunque el revisor lo clasificó como menor. La revisión visual y el host GTK/WebKit fueron expresamente dejados sin juzgar por la limitación gráfica descrita arriba; no se presentan como aprobados.
