# Guía para agentes — Mi Noticiero

Esta guía aplica a todo el repositorio. Las instrucciones de la sesión y las preferencias explícitas del usuario prevalecen. Comunícate en español y conserva los identificadores y patrones existentes del código.

## Producto y decisiones que debes preservar

Mi Noticiero es una app personal de escritorio para Arch Linux/GNOME. Reúne actualidad de Ecuador y del mundo, LLMs/agentes, deportes, anime/manga, juegos y MMOs, en español e inglés.

- Abrir muestra el caché inmediatamente y busca novedades en segundo plano. También se actualiza al recuperar foco y mientras sigue abierta. No añadir un botón de actualizar ni limitar la búsqueda a la mañana.
- Vista habitual de categorías, lista y lector; lectura híbrida con texto disponible o enlace al original.
- Modo claro por defecto; el usuario puede alternar al oscuro.
- Categorías y subsecciones editables, con un nivel de anidación. Juegos contiene MMOs; Deportes incluye Chelsea FC, Denver Nuggets y Novak Djokovic como valores iniciales.
- RSS primero, APIs puntuales y conectores específicos cuando aporten cobertura. No asumir extracción completa de cualquier URL ni acceso a contenido restringido.
- Periódico retro dentro de un modal de la app. Mantener la identidad visual aprobada: papel marfil, cabecera clásica, columnas, jerarquía editorial y fotos en tinta/color.
- Las ediciones conservan contenido y orden. Las novedades alimentan otras ediciones; nunca sustituyen silenciosamente la lectura abierta.
- Traducción al español bajo demanda con Google Cloud NMT. No introducir resúmenes ni redacción con LLMs como sustituto del texto de las fuentes.

El usuario prefiere ejecución directa de lo autorizado y commits atómicos por responsabilidad. No repitas preguntas ya resueltas ni agregues trámites de aprobación a cambios rutinarios.

## Arquitectura real

El producto actual **no usa Wails, React, Vite ni un servidor HTTP de producción**. Los documentos iniciales pueden mencionar alternativas descartadas; consulta el código y `docs/decisions/desktop.md` antes de seguirlos.

| Ruta | Responsabilidad |
| --- | --- |
| `main.go` | Entrada, perfiles de prueba, recursos embebidos y conexión del host con Go |
| `internal/desktop/host.{go,c,h}` | GTK4/WebKitGTK 6.0, mensajes y entregas en el hilo gráfico |
| `internal/app/` | Fachada, RPC, eventos, seguimientos y acciones de traducción/periódico |
| `internal/domain/` | Modelos, identidad, URLs, fechas, reglas y hashes de contenido |
| `internal/store/` | SQLite, consultas, clasificación, snapshots, retención y migraciones |
| `internal/sqlite/` | Adaptador CGO sobre SQLite del sistema |
| `internal/sources/` | RSS/Atom/JSON Feed, APIs, recetas HTML y transporte |
| `internal/syncer/` | Actualización automática, concurrencia, reintentos y cancelación |
| `internal/reader/` | Lectura y saneamiento del HTML |
| `internal/newspaper/` | Candidatos, cuerpos completos, imágenes locales y ediciones |
| `internal/translation/`, `internal/config/` | Google NMT, caché/cuota local y configuración privada |
| `internal/catalog/`, `catalog/` | Valores iniciales y actualizaciones idempotentes |
| `frontend/src/` | TypeScript con namespaces y CSS, sin framework de ejecución |
| `frontend/index.html` | Estructura, símbolos SVG y CSP |
| `packaging/linux/` | Instalación, lanzador, icono y copia privada de la clave de traducción |
| `docs/research/`, `docs/validation/` | Investigación, evidencia y limitaciones de las comprobaciones |

## Comandos de trabajo

Requisitos: Go 1.27, C/CGO, `pkg-config`, GTK4, WebKitGTK 6.0, SQLite, Node/npm, `tsc` y Python 3. No hace falta introducir otro gestor de paquetes o bundler para trabajar en el frontend.

```sh
make check                 # Go fmt/vet y comprobación TypeScript
make test                  # Go con -race, estado frontend e instalador en staging
make desktop-build         # Compila frontend y dist/mi-noticiero
make desktop-dev           # Compila y abre la ventana
```

`Makefile` configura los cachés Go dentro de `.superpowers/`. Para una prueba Go directa, usa esos cachés cuando el entorno restrinja escrituras fuera del proyecto:

```sh
GOCACHE="$PWD/.superpowers/go-cache" GOMODCACHE="$PWD/.superpowers/go-mod" \
  go test ./internal/newspaper ./internal/store ./internal/app
```

Pruebas aisladas:

```sh
./dist/mi-noticiero --self-check --profile-dir /tmp/mi-noticiero-check
./dist/mi-noticiero --profile-dir /tmp/mi-noticiero-manual
DESTDIR=/tmp/mi-noticiero-stage make install-user
```

El self-check **solo** comprueba almacenamiento y catálogo. No acredita que GTK abra, que las fuentes respondan o que el periódico se vea bien.

`make test-e2e` ejecuta las dos suites de navegador; necesita Playwright/Chromium y admite `PLAYWRIGHT_MODULE` y `CHROMIUM_EXECUTABLE`. `make probe-sources` consulta portales en vivo y escribe un informe: no es una prueba sin red.

`make install-user` reemplaza la instalación del usuario y puede actualizar su copia privada de configuración. Para pruebas de empaquetado usa staging; para una entrega sigue el alcance autorizado en la sesión. Tras actualizar el binario hay que cerrar y volver a abrir la app.

## Cambios coordinados

- El puente usa solicitudes `{id, method, args}` y respuestas `{id, result, error}`. Un cambio de contrato implica revisar `internal/app/dispatch.go`, `frontend/src/api.ts`, consumidores y fixtures de navegador.
- El frontend se compila con `tsc` y `frontend/build.mjs`. Los módulos se concatenan en orden; al añadir uno, actualiza `tsconfig.json`, `build.mjs` y las dependencias de `Makefile`.
- Los recursos se incrustan en `main.go`. Al añadir CSS o assets, revisa ese punto, el documento de pruebas y la CSP. No dependas del servidor de la maqueta.
- La red pertenece al núcleo Go. WebKit muestra recursos locales y HTML saneado; los enlaces externos pasan por la plataforma. No cargues una página remota como documento privilegiado ni relajes la CSP para resolver una foto rota.
- Las migraciones SQL deben incrustarse y aplicarse en `internal/store/db.go`. Verifica apertura de perfiles anteriores, no solo de una base vacía.
- Catálogo y extensiones se instalan de forma idempotente. Respeta categorías eliminadas, fuentes desactivadas, URLs editadas y filtros personalizados; no reemplaces preferencias con el catálogo completo.

## Invariantes de contenido y datos

### Fuentes y selección

- `Source.Verified` habilita recetas de conectores `site`. Un feed antiguo puede funcionar con `verified=false`: **no uses esa marca como veto general al periódico o a los RSS**.
- Un cuerpo completo RSS puede ser HTML o texto plano. La ausencia de `<p>` no demuestra que sea un extracto. Mantén la distinción `body`/`excerpt`/`link` y el saneamiento; no conviertas un extracto largo en artículo completo.
- Preserva identidad estable, deduplicación, reglas de inclusión/exclusión y precisión de fechas. Detección no equivale a publicación.
- HTTP 200 o un texto largo no prueban integridad. Para HTML usa contenedores editoriales verificables y excluye directos, restricciones y módulos ajenos.
- HTTP 429 es un límite del proveedor. Respeta `Retry-After` y `NextAttemptAt`; no desactives medios ni eludas límites para ocultar un aviso. El contenido almacenado puede seguir siendo útil.

### Periódico y guardadas

- Seleccionar fuentes y categorías es una **unión**, con deduplicación y reparto de candidatos entre secciones.
- Los límites actuales están en el código: 12 artículos por defecto, máximo nativo 36, opciones de interfaz hasta 24, páginas de seis, hasta 180 candidatos, tres trabajadores y 50 segundos de preparación.
- Las revisiones y metadatos de cada edición son independientes del caché. Una poda, cambio de fuente o borrado de categoría no debe destruir una edición conservada.
- Se mantienen tres ediciones recientes sin conservar; las conservadas no caducan automáticamente. Aplica retención tanto al crear como al quitar conservación; limpia imágenes solo cuando ninguna edición las referencia.
- Las imágenes tienen pertenencia a una edición, límites de destino/tamaño/dimensiones y decodificación completa, incluido WebP. Una cabecera válida no basta; SVG y HTML no son fotografías.
- La ausencia de foto no impide incluir un texto completo. Mantén créditos disponibles y no inventes autoría. El guardado individual preserva el texto; las fotos pertenecen a la edición.

### Traducción y concurrencia

- La traducción del periódico usa su revisión congelada, no el artículo mutable. Preserva el original y la caché por contenido.
- El límite local de traducción es de 500.000 caracteres por mes UTC e incluye reservas/intentos. No representa saldo o facturación de Google.
- Cerrar, cambiar de artículo o cancelar debe invalidar respuestas obsoletas **y cancelar el trabajo nativo** cuando corresponda. Ocultar la respuesta no detiene los lotes al proveedor.
- Mantén tokens/generaciones para creación, lectura y traducción, incluida una cancelación que llegue antes de registrar la petición. Un refresco de fondo no debe sustituir la selección ni la edición abierta.

## Datos privados y pruebas

- No inspecciones ni imprimas `.env`, valores de credenciales o archivos privados para orientarte. Usa `.env.example` y comprobaciones de presencia/origen sin mostrar valores. No incluyas claves en el puente, logs, fixtures o commits.
- La traducción admite `GOOGLE_TRANSLATE_API_KEY` y `key=…` en configuración. El instalador copia solo la clave requerida a `translation.env` con permisos `0600`. La precedencia exacta está en `internal/config/translation.go`.
- Prefiere proveedores simulados para traducción y reserva llamadas facturables para validaciones solicitadas. Una clave de Google Translation no sirve para Guardian.
- Usa perfiles aislados. Para diagnosticar un perfil existente, léelo sin escritura o crea una copia consistente de SQLite y su WAL en `/tmp`. No pruebes migraciones o correcciones sobre los datos personales para hacer pasar una prueba.
- No versiones bases, WAL/SHM, cachés, binarios, credenciales ni cuerpos completos/fotografías descargados en investigación. Las capturas de producto elegidas para el README son assets documentales distintos de esos corpus.

## Validación y entrega

1. Reproduce el fallo y añade una regresión que falle por la causa observada. Incluye perfiles antiguos cuando afecte persistencia o valores iniciales.
2. Para cambios de producto, la referencia es `make check test desktop-build`; amplía las comprobaciones cuando lo justifique el cambio. Para documentación, verifica enlaces y exactitud de comandos sin ejecutar consultas de red o pruebas ajenas al cambio.
3. Distingue pruebas unitarias, reproducción de capturas, peticiones en vivo, fixtures de navegador y ejecución GTK/WebKit real. Una no sustituye a las otras.
4. Si el entorno no permite iniciar navegador o GTK, informa esa limitación. Compilar no acredita renderizado. Las capturas del usuario acreditan lo que muestran, no todos los recorridos.
5. Deja commits por responsabilidad y revisa `git diff --check`. Informa cambios, comprobaciones y límites materiales. No publiques ni hagas push salvo que forme parte del encargo.

## Referencias

- Presentación, instalación y uso: `README.md`.
- Host actual frente al plan inicial: `docs/decisions/desktop.md`.
- Diseño del periódico: `docs/superpowers/specs/2026-11-06-newspaper-design.md`.
- Piloto e integridad: `docs/research/2026-11-06-periodico-retro-piloto.md`.
- Integración y revisión: `docs/validation/2026-11-06-newspaper.md`.
- Perfiles antiguos y RSS plano: `docs/validation/2026-11-06-newspaper-legacy-fix.md`.
- Fuentes y filtros: `docs/validation/source-matrix.md`, `docs/validation/category-selection.md`.
- Juegos y subsecciones: `docs/validation/games-sources.md`, `docs/validation/subsections-acceptance.md`.
- Traducción: `docs/validation/2026-11-06-translation.md`.

Los informes son evidencia fechada. Contrasta el comportamiento actual con el código y no supongas que un portal sigue respondiendo como en una auditoría anterior.
