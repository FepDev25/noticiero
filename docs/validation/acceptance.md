# Verificación de la entrega local

Esta es evidencia de implementación, no una declaración de que la validación completa del producto haya terminado.

## Ejecutado en esta sesión

- Compilación del ejecutable Go/CGO con GTK4, WebKitGTK 6.0 y SQLite: exit 0.
- Autocomprobación con perfil en `/tmp`: almacenamiento OK, cinco categorías y 21 fuentes; ventana y fuentes en vivo explícitamente `not-tested`.
- Pruebas Go con detector de carreras: pasan las pruebas existentes de persistencia, parser, lectura, configuración, planificador y casos de uso. El informe final registra el comando y recuento actualizado.
- TypeScript: compilación y comprobación de tipos.
- Pruebas de estado de interfaz: respuesta tardía descartada, error de una selección anterior descartado y desplazamiento calculado para conservar el ancla.
- Revisión independiente final completada. Se corrigieron los hallazgos importantes con regresiones previas; cinco pruebas Node cubren selección, navegación concurrente, foco lógico y ancla de desplazamiento. Véase [revisión](code-review.md).
- Instalación/desinstalación en perfil temporal con espacios en la ruta: ejecutable funciona y `news.db` se conserva.
- Consulta de 19 fuentes activas: falló por red del entorno. Se conservaron sus resultados en `sources.json`, sin marcar consultas exitosas.
- Intento de abrir GTK: `gtk_init_check()` no pudo acceder a la sesión gráfica. No se considera prueba nativa aprobada.
- Intento de e2e Chromium: el proceso se cerró al fallar `setsockopt` con `Operation not permitted`. No se consideran aprobados recorridos o capturas que no llegaron a ejecutarse.

## Escenarios del diseño

| Escenario | Evidencia actual | Pendiente |
| --- | --- | --- |
| 1. Lanzador y tres paneles | Binario y host compilan | Apertura desde GNOME real |
| 2. Primera carga automática | Parser, planificador, siembra y fachada probados | Primera carga con portales accesibles |
| 3. Regreso durante el día | Umbral de foco y conservación de estado cubiertos por pruebas | Recorrido gráfico real |
| 4. Fallos parciales sin bloqueo | Cancelación y aislamiento del planificador | Comportamiento en portales reales |
| 5. Prioridad y categorías | Consultas locales y clasificación | Revisión visual |
| 6. Lectura híbrida | Saneado y estados internos; validación de URL | Apertura del navegador desde GTK y artículo real |
| 7. Guardada tras reinicio sin red | SQLite en disco y copia independiente probados | Recorrido visual |
| 8. Eliminar sin perder guardadas | Prueba con edición, eliminación y reapertura | Ninguno en el núcleo |
| 9. Deduplicación | Identidad por medio, GUID y URL; paginación estable | Muestra de fuentes reales |
| 10. Personalización | Fachada y formularios implementados | E2e visual de todos los controles |
| 11. Teclado y redimensionado | Controles semánticos, foco y estilos adaptables | Revisión en GTK/WebKit real |
| 12. Instalación y datos | Instalador probado en staging | Instalar en el usuario y abrir desde GNOME |

## Diferencias respecto al plan técnico

Se usó GTK4/WebKitGTK directamente con un host CGO pequeño, SQLite del sistema y las herramientas de interfaz disponibles; Wails, modernc/sqlite, gofeed, bluemonday, Vite y Vitest no podían descargarse. El diseño funcional y los contratos de aplicación se conservan. Las superficies que ahora mantiene el proyecto son el host, el transporte JSON, el parser RSS/Atom y la política de saneado HTML; deben valorarse en la revisión independiente.

El catálogo se distribuye como candidatos para validación automática al conectar, no como selección editorial ya aprobada en vivo. Ningún conector de sitio desconocido se activó. La API de Guardian se probó con respuesta controlada; no se realizó una consulta autenticada real.

## Última verificación

`make check test desktop-build`: exit 0. Incluye `go vet`, comprobación TypeScript, Go con detector de carreras, cinco pruebas Node, prueba del instalador y construcción del ejecutable final.

`dist/mi-noticiero --self-check --profile-dir /tmp/mi-noticiero-final-check`: exit 0; `storage: ok`, `categories: 5`, `sources: 21`, `desktop: not-tested`, `liveSources: not-tested`.

El lanzador generado para una ruta temporal con espacios también pasó `desktop-file-validate`. No se instaló en las carpetas personales reales: el espacio de ejecución solo permite escribir en el proyecto y `/tmp`. El usuario puede instalar el binario ya construido con `bash packaging/linux/install.sh` desde su terminal.

## Verificación manual posterior del usuario

El usuario abrió la aplicación en su escritorio GNOME y confirmó que la primera versión funciona, aportando cinco capturas del 6 de noviembre de 2026. Las imágenes muestran navegación por Ecuador, mundo, LLMs/agentes, deportes y anime/manga; noticias recibidas de medios reales; un artículo de El Comercio y contenido de Crunchyroll dentro del lector; y extractos con acceso al sitio original.

Esto confirma la apertura de la ventana y una parte importante del recorrido de lectura con datos reales. No equivale a comprobar todos los controles, la persistencia sin conexión o la frescura de los 21 candidatos. Las capturas también muestran una fuente con error y contenido de antigüedad variable: su diagnóstico y la calidad de selección quedan para una siguiente etapa, como pidió el usuario.

Las capturas permanecen en la ubicación personal del usuario; no se incluyen en Git ni se copian al proyecto. El informe `sources.json` conserva la evidencia histórica de la sesión automatizada restringida y no reemplaza esta verificación manual.

Git fue inicializado por el usuario después de esta entrega; la ausencia de historial mencionada en los registros de construcción describe el estado anterior a esa inicialización.

## Auditoría de fuentes posterior — 6 de noviembre de 2026

La [matriz actual](source-matrix.md) y el [informe de respuestas reales](sources-live-2026-11-06.json) sustituyen el estado provisional del catálogo: 19 fuentes activas con HTTP 200 y contenido interpretable; 17 con publicaciones recientes y dos con actualizaciones Atom recientes. Se verificó la causa del único error observado en el perfil del usuario, se corrigió el parser de canales RSS vacíos con `atom:link`, y se reemplazaron dos rutas heredadas de El Universo por rutas actuales del directorio oficial.

Se probaron las regresiones antes de las correcciones y luego con resultado satisfactorio: RSS vacío con enlaces en ambos órdenes, migración de URL conservando preferencias y filtros, respeto de URL personalizada e invalidación transaccional del estado HTTP únicamente si cambia la URL. El perfil personal no se modificó ni se instaló el nuevo binario. La siguiente apertura de la nueva compilación aplica las correcciones de catálogo.

Esta auditoría no cierra la revisión editorial, la exhaustividad histórica, la lectura de todos los artículos ni las pruebas gráficas pendientes. La consulta HTTP Go directa sigue restringida en el sandbox; la reproducción del adaptador se identifica expresamente como tal.

Las comprobaciones `make check test desktop-build` pasaron después de estas correcciones. Una revisión independiente no encontró problemas críticos ni importantes. La migración también se ejecutó en una copia de la base real, verificando la conservación de las categorías, asignaciones y 896 noticias; el perfil personal permanece intacto.

## Afinado de selección posterior — 6 de noviembre de 2026

El usuario confirmó la instalación de la corrección anterior y el funcionamiento sin error, con noticias nuevas. Se completó el paso 2 con etiquetas de los medios, reglas editables de inclusión/exclusión, valores iniciales por categoría y feeds de versiones opcionales. Véase [evaluación de selección](category-selection.md). Las comprobaciones `make check test desktop-build` pasan, incluidas seis pruebas Node; el recorrido gráfico nuevo sigue bloqueado por el entorno y no se declara aprobado. La actualización de reglas se prueba con SQLite y sobre una copia aislada del perfil, conservando las guardadas y las personalizaciones.
