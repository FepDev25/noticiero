# Mi Noticiero Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Entregar una aplicación de escritorio para Arch/GNOME que reúna noticias personalizadas, se actualice automáticamente y permita lectura híbrida y guardadas sin conexión.

**Architecture:** Go gestiona fuentes, actualización, contenido y SQLite; Wails v3 conecta esos servicios con una interfaz TypeScript de categorías, lista y lector. Los adaptadores producen el mismo modelo de artículo y las actualizaciones se persisten antes de notificarse a la interfaz. Una prueba inicial de escritorio y otra de fuentes preceden al desarrollo completo.

**Tech Stack:** Go 1.26.10 o 1.27.3 como mínimo de rama, Wails v3.0.0, GTK4/WebKitGTK 6.0, TypeScript/Vite sin framework de componentes, SQLite mediante `modernc.org/sqlite`, `mmcdole/gofeed`, `microcosm-cc/bluemonday`, `golang.org/x/net/html` y `github.com/PuerkitoBio/goquery`. Vitest y Playwright para los comportamientos de interfaz. Fijar versiones exactas y archivos de bloqueo al incorporar cada dependencia.

**Spec:** [Diseño aprobado](../specs/2026-11-06-mi-noticiero-design.md). Contexto: [investigación de fuentes](../../research/2026-11-06-fuentes-noticias.md).

**Estado de ejecución:** existe una implementación compilada, con host GTK4/WebKitGTK directo y dependencias locales en lugar de Wails y los paquetes que la sesión no pudo descargar. Este documento conserva el plan aprobado; para continuar, leer primero [las decisiones de ejecución](../../decisions/desktop.md), [la revisión y correcciones](../../validation/code-review.md) y [la aceptación pendiente](../../validation/acceptance.md). No volver a ejecutar el scaffolding Wails sobre el código existente. La ventana nativa, los recorridos visuales y la cobertura en vivo aún no están aceptados.

## Global Constraints

Requisitos copiados del diseño; se aplican a todas las tareas:

- Aplicación de escritorio con Go para su equipo Arch Linux con GNOME.
- Español e inglés, sin necesidad de traducción automática.
- Fuentes mediante RSS/Atom, APIs puntuales y conectores de sitios relevantes.
- Actualización automática en segundo plano, sin un botón de actualizar como paso necesario.
- Distribución B del boceto: categorías, lista de noticias y lector al costado, por comodidad de navegación y rapidez de lectura.
- Primera versión sin costos recurrentes obligatorios y sin LLM. Las claves de APIs opcionales se configuran solo cuando sean necesarias; no habrá claves compartidas incrustadas en el binario.
- Actualizar al iniciar, al recuperar foco si pasaron al menos dos minutos desde la consulta anterior, y cada diez minutos mientras la ventana permanezca abierta. Evitar trabajos concurrentes duplicados.
- Al cerrar la última ventana, la aplicación termina. No hay proceso permanente ni notificaciones del sistema en esta versión. Al volver, consulta novedades; no recupera necesariamente todo lo publicado mientras estuvo cerrada.
- Guardadas sin fecha de caducidad; caché de noticias no guardadas con retención inicial de treinta días. Eliminar una categoría o desactivar una fuente no borra las guardadas.
- Las novedades se incorporan automáticamente, conservando el artículo seleccionado y la posición de lectura y de la lista.
- La copia guardada no se sobrescribe automáticamente por ediciones remotas.
- Búsqueda local por título, fuente y extracto; no se presenta como buscador universal de Internet.

## Review Focus

Cinco condiciones que requieren comprobaciones explícitas además del recorrido normal:

1. HTTP 200 con HTML, XML roto o feed antiguo: no tratarlo como una fuente sana de noticias recientes. Tareas 2 y 4.
2. Peticiones solapadas, 429 y cierre con trabajo pendiente: evitar duplicados, respetar espera y cancelar sin perder datos confirmados. Tarea 5.
3. Cambio de categoría/artículo mientras llegan respuestas: no mostrar el cuerpo anterior ni mover la lectura actual. Tareas 9 y 10.
4. Artículo editado o categoría eliminada después de guardar: conservar la copia y sus datos originales, incluso tras reiniciar. Tareas 3 y 7.
5. HTML activo, enlaces relativos o esquemas ajenos a HTTP(S): producir lectura segura y nunca ejecutar contenido recibido. Tareas 2 y 6.

## Estado real y decisión técnica

Este documento es un plan, no un registro de funcionalidades construidas. Solo existen investigación, diseño y bocetos. No se han descargado dependencias ni creado código de aplicación en esta fase.

Lecturas del entorno: Go `1.27.3-X:nodwarf5`, Node `22.23.4`, npm `12.2.1`, GTK4 `4.24.1`, WebKitGTK 6.0 `2.54.2`; sesión Wayland. `wails3` no está instalado. Hay bibliotecas disponibles, pero esto no demuestra que una ventana Wails pueda iniciarse bajo las restricciones de esta sesión.

La documentación y [publicación oficial de Wails v3.0.0](https://github.com/wailsapp/wails/releases/tag/v3.0.0) confirman la versión estable y los requisitos Go. Su [guía Linux](https://wails.io/guides/build/linux/) describe GTK4/WebKitGTK 6.0 como combinación predeterminada. Se elige Wails para tener Go y un lector con buen soporte de texto y enlaces en la distribución B; Node interviene en desarrollo/compilación, no como servidor obligatorio del producto instalado.

GTK4 con bindings Go se consideró por integración con GNOME, pero requeriría resolver aparte el lector enriquecido. Wails v2 con GTK3 se considera solo alternativa si la prueba inicial descubre un problema material de v3; no mezclar APIs de v2 con v3. Si el toolkit debe cambiar, actualizar esta decisión y las tareas de interfaz antes de seguir, sin reabrir requisitos del usuario que no hayan cambiado.

Otras referencias: [gofeed](https://pkg.go.dev/github.com/mmcdole/gofeed), [SQLite para Go](https://pkg.go.dev/modernc.org/sqlite), [bluemonday](https://github.com/microcosm-cc/bluemonday), [goquery](https://pkg.go.dev/github.com/PuerkitoBio/goquery), [XDG](https://specifications.freedesktop.org/basedir/latest/). No incorporar `go-shiori/go-readability`: su [repositorio](https://github.com/go-shiori/go-readability) figura archivado; los extractores iniciales serán específicos de fuentes validadas.

El directorio `.git` actual no constituye un repositorio utilizable y es de solo lectura. Durante ejecución se necesita un checkout válido y escribible para aislamiento y commits; no reemplazar ni borrar ese directorio. Los pasos de commit de abajo se ejecutan solamente cuando exista ese checkout. No marcar una tarea como confirmada en Git si no se pudo hacer su commit.

## Entregas y orden

Un único plan porque almacenamiento, actualización y lector comparten los mismos contratos; dividirlos en productos independientes no produciría el noticiero acordado.

| Entrega | Tareas | Resultado comprobable |
| --- | --- | --- |
| Viabilidad | 1–2 | Ventana en Wayland y herramienta que distingue feeds reales de rutas fallidas |
| Núcleo útil | 3–5 | Datos persistentes, catálogo validado y actualización automática aislada por fuente |
| Lectura y conservación | 6–8 | Lectura interna/externa, guardadas estables y adaptadores adicionales |
| Producto navegable | 9–11 | Interfaz B conectada a datos reales y personalización sin editar archivos |
| Entrega local | 12 | Compilación, lanzador, documentación y aceptación en el escritorio objetivo |

No se dan plazos cerrados antes de comprobar las tareas 1–2. Una limitación del entorno no equivale a un fallo del producto: registrar la comprobación pendiente sin declarar éxito.

## Mapa de archivos

Todos los archivos siguientes son nuevos, salvo los documentos ya existentes. Cada tarea enumera su subconjunto y pruebas. No reutilizar el HTML exploratorio como aplicación monolítica.

```text
main.go                           composición Wails, assets y ventana
go.mod, go.sum                    módulo local mi-noticiero y versiones fijadas
Makefile, Taskfile.yml            comandos reproducibles y compilación Wails
build/config.yml                 configuración generada por Wails
internal/domain/                 contratos de artículo, fuente, categoría y consulta
internal/platform/               directorios XDG y apertura del navegador
internal/sources/                HTTP, feeds, descubrimiento, API Guardian y sitios
internal/store/                  SQLite, migraciones, consultas, categorías, guardadas
internal/catalog/                catálogo incorporado, validación y siembra inicial
internal/syncer/                 reloj, planificación y ejecución por fuente
internal/reader/                 sanitización y extracción por receta validada
internal/config/                 credenciales locales separadas de la interfaz
internal/app/                    casos de uso, DTO y puente de escritorio
cmd/sourcecheck/main.go          diagnóstico explícito de fuentes sin interfaz
catalog/sources.json             candidatos verificados y sus capacidades
frontend/src/                    estado, puente, lista, lector y preferencias
frontend/tests/                  comportamientos de UI con puente de prueba
testdata/                        feeds, HTML y respuestas sintéticas de prueba
packaging/linux/                 archivo .desktop, ícono SVG e instalación local
docs/validation/                 evidencia del entorno, fuentes y aceptación
docs/decisions/                  decisión del toolkit y reglas de contenido
```

## Contratos compartidos

Definirlos en la tarea 2 y reutilizarlos; las tareas siguientes no inventan modelos paralelos. Los nombres de archivos citados abajo son literales.

En `internal/domain/models.go`:

```go
type ID string
type SourceKind string // "feed", "guardian", "site"
type ContentKind string // "body", "excerpt", "link"
type Category struct { ID ID; Name string; Rank int }
type Rule struct { Terms []string } // OR entre términos; vacío acepta todo
type Assignment struct { SourceID, CategoryID ID; Rule Rule }
type Source struct {
    ID, PublisherID ID
    Name, URL, Language string
    Kind SourceKind
    Enabled bool
    MinInterval time.Duration
    RecipeID, CredentialRef string
}
type Article struct {
    ID, PublisherID ID
    Title, URL, Excerpt, BodyHTML, Language string
    PublishedAt, ModifiedAt *time.Time
    FirstSeenAt time.Time
    ContentKind ContentKind
}
type Entry struct { ExternalID string; Article Article }
type Validators struct { ETag, LastModified string }
type FetchResult struct {
    Entries []Entry
    Validators Validators
    NotModified bool
    CheckedAt time.Time
}
type SourceStatus struct {
    SourceID ID
    LastAttemptAt, LastSuccessAt, LatestPublishedAt, NextAttemptAt *time.Time
    ErrorCode string
}
type ListQuery struct { CategoryID ID; SavedOnly bool; Search, Cursor string; Limit int }
type ArticleRow struct {
    ID ID
    Title, URL, Excerpt, Language, SourceName string
    PublishedAt *time.Time
    FirstSeenAt time.Time
    CategoryIDs []ID
    ContentKind ContentKind
    Saved bool
}
type ArticlePage struct { Items []ArticleRow; NextCursor string }
```

Campos exportados llevarán etiquetas JSON camelCase; fechas se serializan RFC3339 UTC o `null`, y la UI las presenta en zona local. `time.Duration` no se expone en edición web: el DTO de fuente usa segundos enteros. `ID` se genera con `crypto/rand`, sin depender del título.

Identidad: alias único `(source_id, external_id)` si existe; apoyo por `(publisher_id, canonical_url)` para feeds distintos del mismo medio. Mantener alias de URL anteriores cuando cambia un artículo conocido. Diferentes medios conservan artículos diferentes. No suprimir parámetros de URL que identifiquen noticias.

## Task 1: Ventana real y base reproducible

**Files:** crear `main.go`, `go.mod`, `go.sum`, `Makefile`, `Taskfile.yml`, `build/config.yml`, `internal/platform/browser.go`, `frontend/package.json`, `frontend/package-lock.json`, `frontend/index.html`, `frontend/tsconfig.json`, `frontend/src/main.ts`, `frontend/src/styles.css`, `docs/decisions/desktop.md`, `docs/validation/desktop.md`; prueba `internal/platform/browser_test.go`. Adaptar la configuración auxiliar que genere la plantilla y registrarla en el manifiesto de esta tarea.

**Interfaces:** produce `platform.OpenOriginal(rawURL string) error`; acepta exclusivamente HTTP(S) absoluto y abre mediante el gestor de navegador de Wails v3. La ventana emitirá señales de foco/cierre que conectará la tarea 9.

- [ ] Comprobar checkout, `go version`, `node --version`, `pkg-config --modversion gtk4 webkitgtk-6.0` y restricciones de ejecución; registrar evidencia sin instalar paquetes del sistema ni alterar `.git` protegido.
- [ ] Instalar CLI v3.0.0 en herramientas del proyecto o `/tmp`, generar plantilla vanilla TypeScript en directorio temporal y trasladar solo los archivos de aplicación necesarios. Fijar Wails v3.0.0 en el módulo y preservar `docs/`. Definir `make desktop-dev`, `make desktop-build`, `make check` y `make test`.
- [ ] Escribir `TestOpenOriginalRejectsNonHTTP`: `file:///tmp/x`, `javascript:...`, URL relativa y URL inválida deben fallar sin invocar el navegador. Aserción: `err != nil && openCalls == 0`. Ejecutar `go test ./internal/platform -run TestOpenOriginalRejectsNonHTTP -v`, esperando FAIL por función ausente.
- [ ] Implementar `OpenOriginal` con función de apertura inyectable en pruebas. Componer ventana vacía de tres paneles, sin red ni noticias ficticias en producción; tamaño inicial 1280×820 y mínimo 760×600, con lista/lector alternables al estrechar.
- [ ] Ejecutar la prueba anterior y `make desktop-build`; después abrir la ventana en GNOME/Wayland, comprobar renderizado, redimensionado, foco, enlace externo y cierre sin proceso restante. Guardar resultado y versiones. Si esta sesión lo bloquea, dejar pendiente la prueba gráfica y continuar solo tareas de núcleo independientes; no afirmar compatibilidad verificada ni cerrar esta tarea.
- [ ] Con evidencia satisfactoria, registrar decisión Wails v3/GTK4 y commit `chore: establish desktop runtime and build`. No adoptar v2 como arreglo silencioso.

## Task 2: Contrato de fuentes, HTTP y feeds comprobables

**Files:** crear `internal/domain/models.go`, `internal/domain/normalize.go`, `internal/sources/adapter.go`, `registry.go`, `http.go`, `feed.go`, `discover.go`, `probe.go`, `cmd/sourcecheck/main.go`; pruebas `normalize_test.go`, `feed_test.go`, `discover_test.go`; fixtures `testdata/feeds/{rss,atom,malformed}.xml`, `testdata/html/feed-links.html`; modificar `go.mod`, `go.sum`, `Makefile`.

**Interfaces:** produce `sources.Adapter.Fetch(context.Context, domain.Source, domain.Validators) (domain.FetchResult,error)`, `sources.Discover(context.Context,*http.Client,string) ([]sources.DiscoveredFeed,error)`, `sources.Probe(context.Context,sources.Adapter,domain.Source) (sources.ProbeReport,error)`, `domain.CanonicalURL(string)(string,error)`. `DiscoveredFeed` tiene `URL, Title, Format string`; `ProbeReport` tiene `SourceID`, fecha, URL final, formato, conteo, publicación más reciente, fracción con cuerpo, error y resultado técnico/editorial separados. Crear también `sources.Registry` con `Register(domain.SourceKind,sources.Adapter)` y `Get(domain.SourceKind)(sources.Adapter,bool)`, y `sources.NewHTTPClient() *http.Client`, `sources.NewFeedAdapter(*http.Client) sources.Adapter`. `FetchError` implementa `error` y expone `Code string`, `RetryAfter time.Duration`, `Err error`.

- [ ] Escribir pruebas con `httptest`: `TestFeedRejectsHTML200`, `TestFeedParsesRSSAndAtom`, `TestFeed304PreservesValidators`, `TestDiscoveryResolvesRelativeFeedURL`, `TestCanonicalURLKeepsArticleParameters`. Afirmar respectivamente error de formato, campos normalizados, `NotModified`, URL absoluta válida y diferencia entre `?id=1`/`?id=2`. Aserciones mínimas: `htmlErr != nil`, `result.NotModified && result.Validators.ETag == prior.ETag`, `canonicalID1 != canonicalID2`.
- [ ] Ejecutar `go test ./internal/domain ./internal/sources -v`; comprobar que falla por las interfaces ausentes.
- [ ] Implementar contratos y transporte: timeout 20 s, cuerpo descomprimido máximo 5 MiB, máximo tres redirecciones, User-Agent identificable, cancelación y error tipado con código y `RetryAfter`. Retirar solo fragmento y parámetros de rastreo enumerados (`utm_*`, `fbclid`, `gclid`); conservar el resto. Resolver enlaces relativos respecto de la URL final. Publicar aquí las estructuras Go base y sus etiquetas JSON para que los siguientes implementadores generen los mismos contratos.
- [ ] Implementar parser gofeed usando el transporte propio y registro con adaptador feed. Normalizar título/extracto a texto plano, rechazar entradas sin título ni URL HTTP(S) válida y conservar diagnóstico de las descartadas. No convertir descripción en cuerpo por su longitud: `content:encoded`/Atom content son candidatos a cuerpo; description/summary son extracto. Cuerpo se saneará en tarea 6 antes de llegar a la UI. Descubrimiento acepta RSS/Atom/JSON Feed declarado; rechaza HTML disfrazado de canal y no ejecuta JavaScript del sitio.
- [ ] Añadir `sourcecheck --input catalog/sources.json --output docs/validation/sources.json`; salida JSON distingue red fallida, formato inválido y actividad editorial sin inventar frescura. `make probe-sources` ejecuta ese comando. Repetir pruebas; salida esperada PASS, incluida respuesta malformada y cancelación.
- [ ] Commit `feat: parse and inspect news sources with bounded HTTP`. Aún no aprobar un catálogo basándose únicamente en respuestas de prueba.

## Task 3: SQLite, identidad y consultas locales

**Files:** crear `internal/platform/paths.go`, `paths_test.go`, `internal/store/db.go`, `migrate.go`, `migrations/001_initial.sql`, `articles.go`, `categories.go`, `sources.go`, `search.go`, `db_test.go`, `articles_test.go`, `search_test.go`; modificar dependencias.

**Interfaces:** `platform.Paths() (platform.AppPaths,error)` devuelve rutas `DataDir, ConfigDir, StateDir`; `store.Open(path string)(*store.DB,error)`, `Close() error`, `Ingest(ctx,source,result) error`, `ListArticles(ctx,query)(domain.ArticlePage,error)`, `GetArticle(ctx,id)(domain.Article,error)`, `PutCategory(ctx,category) error`, `DeleteCategory(ctx,id) error`, `PutSource(ctx,source) error`, `SetAssignment(ctx,assignment) error`, `RemoveAssignment(ctx,sourceID,categoryID) error`, `ListCategories(ctx)([]domain.Category,error)`, `ListSources(ctx)([]domain.Source,error)`, `ListAssignments(ctx)([]domain.Assignment,error)`, `GetValidators(ctx,sourceID)(domain.Validators,error)`, `GetStatuses(ctx)([]domain.SourceStatus,error)`. Firmas abreviadas `ctx` son `context.Context`; IDs son `domain.ID`.

- [ ] Crear pruebas `TestIngestStableIdentityAcrossTitleAndURLChanges`, `TestSamePublisherTwoFeedsOneArticle`, `TestDifferentPublishersRemainSeparate`, `TestPublishedAndSeenDatesAreDistinct`, `TestSearchSpanishAccentsAndLiteralPunctuation`. Afirmar IDs persistentes, una fila por noticia del mismo medio, dos para distintos medios y búsquedas seguras con `política`, comillas y dos puntos. Aserciones: `before.ID == after.ID`, `samePublisherCount == 1`, `differentPublishersCount == 2`, `searchErr == nil`.
- [ ] Ejecutar `go test ./internal/store ./internal/platform -v`, esperando FAIL por almacenamiento ausente.
- [ ] Crear migración versionada transaccional: fuentes, categorías, asignaciones/reglas, artículos, alias, procedencias, asociaciones artículo-categoría, estados, guardadas/instantáneas y FTS5. Habilitar claves foráneas, WAL, `busy_timeout=5000` y un escritor. Actualizar artículo/alias/categorías en la misma transacción; contenido guardado tiene copia independiente, sin cascada que lo borre.
- [ ] Implementar contratos. SQLite bajo `$XDG_DATA_HOME/mi-noticiero/news.db` porque contiene datos irremplazables, no bajo caché. Credenciales en configuración y logs en estado. Ignorar variables XDG relativas conforme a XDG. Paginación por cursor opaco de orden y ID, máximo 100 filas; orden categoría/rango, publicación o detección descendente, ID como desempate. FTS5 `unicode61 remove_diacritics 2`; tokenizar la entrada y escapar términos, sin entregar sintaxis FTS cruda.
- [ ] Verificar pruebas más `TestMigrationPreservesExistingRows` y `TestFailedIngestRollsBackAliasesAndRows`; reabrir SQLite desde disco temporal, no solo `:memory:`. Esperado PASS y ningún artículo a medias.
- [ ] Commit `feat: persist articles and configurable topics locally`.

## Task 4: Catálogo inicial con cobertura demostrada

**Files:** crear `catalog/sources.json`, `internal/catalog/catalog.go`, `seed.go`, `catalog_test.go`, `docs/validation/source-matrix.md`, `docs/validation/sources.json`; modificar `Makefile` y herramienta `sourcecheck` si hace falta exponer campos del informe.

**Interfaces:** `catalog.Load() (catalog.Catalog,error)` devuelve fuentes, categorías, asignaciones y recetas; `catalog.Seed(ctx,*store.DB) error` es idempotente. Definir aquí `catalog.SiteRecipe` con `ID, ListURL, LinkSelector, ArticleSelector, DateSelector, DateLayout string` y `Domains []string`; la consumen tareas 6 y 8. Categorías iniciales: `ecuador` rango 0, `mundo` 1, `ia` 2, `deportes` 3, `anime-manga` 4. La matriz editorial distingue fútbol ecuatoriano, NBA, tenis, anime y manga aunque compartan categoría.

- [ ] Escribir `TestSeedDoesNotReenableUserDisabledSources` y `TestDefaultCoverageRejectsUnverifiedEndpoints`: ejecutar siembra dos veces tras desactivar una fuente debe preservar esa elección; una ruta que devuelve HTML no puede marcarse como fuente activa validada. Aserciones: `afterSecondSeed.Enabled == false`, `invalidEndpointEnabled == false`. Ejecutar `go test ./internal/catalog -v` y observar FAIL.
- [ ] Construir el catálogo con IDs estables de fuente y editor. Incluir estado de comprobación, método, idiomas, atribución, capacidades y intervalo mínimo de proveedor; mantener candidatos no resueltos desactivados. No compartir claves ni crear cuentas automáticamente.
- [ ] Ejecutar `make probe-sources` desde una conexión utilizable. Revisar una muestra de hasta diez entradas por fuente, fechas, cuerpo/extracto, atribución y condiciones para el uso previsto; repetir comprobación en otra apertura, y observar actividad varios días antes de calificar una fuente de estable. Guardar métricas/enlaces, no un archivo de artículos completos de terceros en Git.
- [ ] Completar matriz: al menos dos fuentes nacionales distintas para Ecuador, dos para mundo y cobertura de cada interés inicial; al menos una fuente entrega cuerpo real para probar lectura interna y otra ofrece lectura externa. Son criterios operativos del plan, no promesas de incluir cada medio investigado. Si falta cobertura, buscar alternativa o exponer el vacío; una consulta fallida no pasa como validación.
- [ ] Repetir pruebas de siembra y comprobar que el catálogo activo referencia solo rutas aceptadas. Esta tarea entrega el catálogo base y la matriz explícita de vacíos; tarea 8 resuelve los vacíos y tarea 12 verifica la cobertura completa como criterio de entrega. No hay dependencia circular de tarea 4 respecto de 8. Si ni siquiera se puede validar la base por restricciones de red, continuar el núcleo con fixtures, dejando esta comprobación pendiente.
- [ ] Commit `feat: seed a verified bilingual source catalog` cuando haya evidencia real de la selección base. Etiquetar evidencia pendiente si la red está restringida.

## Task 5: Actualización automática y aislamiento de errores

**Files:** crear `internal/syncer/clock.go`, `scheduler.go`, `runner.go`, `events.go`, `scheduler_test.go`, `runner_test.go`; añadir estado de consulta en `internal/store/sources.go` y sus pruebas.

**Interfaces:** `syncer.New(db *store.DB, adapters *sources.Registry, clock syncer.Clock, sink syncer.Sink) *syncer.Scheduler`; `Start(ctx context.Context)`, `Focus()`, `Reload(ctx context.Context) error`, `Close() error`. Consume registro de tarea 2. `syncer.Clock` expone `Now() time.Time` y `After(time.Duration) <-chan time.Time`; el reloj de prueba permite avanzar sin dormir. `syncer.Event { Revision uint64; Kind string; SourceID domain.ID }`; `syncer.Sink.Publish(syncer.Event)` no bloquea red/escrituras. Añadir `store.SetStatus(ctx context.Context,status domain.SourceStatus) error` para resultados fallidos; un éxito y sus validadores se persisten con `Ingest`.

- [ ] Escribir `TestFocusThresholdIsTwoMinutes`, `TestPeriodicUpdateIsTenMinutes`, `TestConcurrentTriggersFetchSourceOnce`, `TestSlowSourceDoesNotBlockFastSource`, `Test429AndShutdown`. Afirmar umbrales exactos, progreso de fuente rápida mientras otra espera, respeto de `Retry-After` y cancelación de todos los trabajos al cerrar. Con fuente sin restricción adicional: `callsAfterFocus119s == callsAfterStartup`, `callsAfterFocus120s == callsAfterStartup+1`, `concurrentCallsPerSource <= 1`, `activeJobsAfterClose == 0`.
- [ ] Ejecutar `go test ./internal/syncer -v`, esperando FAIL.
- [ ] Implementar consulta inicial en segundo plano, foco y ticker; máximo cuatro peticiones simultáneas y una por fuente. Umbral global de foco evita cambios rápidos de ventana; respetar también intervalo/espera de cada proveedor. Primera consulta y foco tras más de dos minutos no se retrasan por la cadencia general si la fuente está habilitada para consulta.
- [ ] Persistir éxito, último intento, publicaciones observadas y validadores por separado. Emitir evento solo tras commit. En 304 actualizar éxito sin borrar artículos ni validadores; en 429 usar `Retry-After`; para otros fallos, espera por fuente de 1, 2, 4… hasta 60 minutos. No aumentar ese contador por ausencia de publicaciones.
- [ ] Ejecutar `go test -race ./internal/syncer ./internal/store`; añadir `TestClosingDuringCommitKeepsCommittedRows` y reabrir DB para comprobar consistencia. Esperado PASS sin carreras ni goroutines que mantengan el proceso vivo.
- [ ] Commit `feat: refresh sources automatically without blocking reading`.

## Task 6: Contenido legible y salida al navegador

**Files:** crear `internal/reader/service.go`, `sanitize.go`, `extract.go`, `service_test.go`, `sanitize_test.go`, `testdata/html/{article,active-content,paywall}.html`, `docs/decisions/article-content.md`; modificar `internal/store/articles.go` para contenido y dependencias.

**Interfaces:** `reader.New(db *store.DB,client *http.Client,recipes []catalog.SiteRecipe) *reader.Service`; `reader.Service.Get(ctx context.Context,id domain.ID) (reader.View,error)` devuelve `{Article domain.Article; SourceName string; Notice string}`; `reader.Sanitize(raw,baseURL string)(string,error)`; `reader.Service.Extract(ctx context.Context,source domain.Source,article domain.Article)(reader.Extracted,error)` usa solo receta validada. `reader.Extracted` contiene `BodyHTML string`, `Complete bool`, `SubscriptionRequired bool`; este último solo se activa por evidencia del portal. `store.SetContent(ctx,id,bodyHTML string,kind domain.ContentKind) error`. Fuente sin extractor retorna vista con extracto/enlace, sin error fatal.

- [ ] Escribir `TestReaderUsesFeedBodyBeforeNetwork`, `TestExtractorFailureKeepsExcerpt`, `TestUnknownFailureIsNotPremium`, `TestSanitizerRemovesActiveContent`. Afirmar cero peticiones si ya hay cuerpo, preservación de extracto, ausencia de etiqueta premium sin evidencia y eliminación de scripts, iframes, formularios, handlers, CSS activo y esquemas ejecutables. Aserciones: `httpCalls == 0`, `view.Article.Excerpt == originalExcerpt`, `strings.Contains(safeHTML,"<script") == false`; inspeccionar además el DOM saneado para atributos y URLs activas.
- [ ] Ejecutar `go test ./internal/reader -v`, esperando FAIL.
- [ ] Implementar política HTML permitida con bluemonday: párrafos, encabezados, listas, citas, énfasis y enlaces HTTP(S) resueltos; sin recursos remotos automáticos. Sanear cada cuerpo antes de devolver una vista, incluido contenido que ya estaba en DB o en una instantánea. No cargar páginas del medio en un iframe ni exponerles el puente de Wails. Marcar descripción como extracto; una extracción incompleta no se anuncia como artículo completo.
- [ ] Implementar extracción por dominio/receta con `x/net/html`, preferencia por `articleBody` estructurado o contenedor explícito validado. Timeout 20 s, límite 2 MiB y cancelación. Sin extractor universal de páginas desconocidas ni evasión de acceso de suscripción.
- [ ] Ejecutar pruebas, incluida `TestRelativeArticleLinksResolveAndOpenExternally`, y comprobar manualmente un cuerpo real saneado y un caso de apertura externa desde el escritorio de tarea 1. Esperado PASS y ninguna petición automática causada por imágenes/incrustaciones del artículo.
- [ ] Commit `feat: support safe hybrid article reading`.

## Task 7: Guardadas y retención sin pérdida de copias

**Files:** crear `internal/store/saved.go`, `retention.go`, `saved_test.go`, `retention_test.go`; modificar `internal/store/articles.go` para enriquecer una guardada que aún no tenga cuerpo, `search.go` para consultar sus instantáneas, `internal/reader/service.go` y su prueba para lectura de la copia guardada.

**Interfaces:** `store.SaveArticle(ctx,id) error`, `UnsaveArticle(ctx,id) error`, `GetSavedArticle(ctx,id)(store.SavedArticle,error)`, `Prune(ctx,now time.Time)(int,error)`. Definir `store.SavedArticle { Article domain.Article; SourceName string; CategoryNames []string; SavedAt time.Time }`; `ListArticles(SavedOnly=true)` lee metadatos/categorías de la instantánea, aunque ya no existan en catálogo. Añadir `reader.Service.GetSaved(ctx context.Context,id domain.ID)(reader.View,error)`, que devuelve la copia saneada sin pedir una versión nueva al medio.

- [ ] Escribir `TestSaveSurvivesRestartAndOffline`, `TestSavedSnapshotSurvivesEditsAndCategoryDeletion`, `TestLateBodyEnrichesOnlyEmptySnapshot`, `TestPruneThirtyDaysPreservesSaved`. Afirmar texto original tras edición remota, conservación de nombres y permanencia a día 31; una copia con cuerpo no se reemplaza y una vacía sí se puede completar una vez. Aserciones: `saved.Article.BodyHTML == originalBody`, `saved.SourceName == originalSourceName`, `savedCountAfter31Days == 1`, `expiredUnsavedCount == 0`.
- [ ] Ejecutar `go test ./internal/store -run 'TestSave|TestSaved|TestLateBody|TestPrune' -v`, esperando FAIL.
- [ ] Implementar instantánea transaccional independiente de las tablas de relación; guardar también solo enlace es válido. Diferenciar `body`, `excerpt`, `link`. No borrar copia por eliminar categoría, desactivar fuente o limpiar caché.
- [ ] Implementar retención de no guardadas por su fecha efectiva de publicación/detección anterior a `now - 30*24h`; ejecutar limpieza al arrancar y una vez cada 24 h mientras esté abierta, sin interrumpir lecturas. Al quitar guardada, el artículo normal sigue si aún existe en caché.
- [ ] Repetir pruebas desde archivos SQLite temporales. Agregar `TestSavedSearchUsesSnapshotAfterLiveArticleChanged`; esperado PASS y búsquedas de guardadas basadas en lo que realmente se conservó.
- [ ] Commit `feat: retain offline saved articles independently of cache`.

## Task 8: APIs puntuales y conectores de sitios

**Files:** crear `internal/sources/guardian.go`, `site.go`, `guardian_test.go`, `site_test.go`, `internal/config/credentials.go`, `credentials_test.go`, `testdata/api/guardian.json`, `testdata/html/site-index.html`; modificar registro de tarea 2, `cmd/sourcecheck/main.go`, `catalog/sources.json`, informes de tarea 4 y recetas en catálogo.

**Interfaces:** añadir fábrica `sources.NewRegistry(client *http.Client,credentials *config.Credentials,catalog catalog.Catalog) *sources.Registry`; los adaptadores cumplen `sources.Adapter`. `config.OpenCredentials(dir string)(*config.Credentials,error)`, `Get(ref string)(string,error)`, `Set(ref,value string) error`, `Delete(ref string) error`. Consumir `catalog.SiteRecipe` de tarea 4; seleccionar nodos mediante goquery sobre `x/net/html`, sin implementar un parser CSS propio ni ejecutar código remoto. La herramienta `sourcecheck` pasa el adaptador seleccionado a `Probe` y no registra claves.

- [ ] Escribir `TestGuardianNeedsOwnCredential`, `TestGuardianNormalizesBodyAndDates`, `TestSiteRecipeResolvesAndDeduplicatesLinks`, `TestUnconfiguredSiteNeverReportsSuccess`. Aserciones: `missingKeyErr != nil`, `result.Entries[0].Article.BodyHTML != ""`, `len(result.Entries) == uniqueFixtureURLs`, `unknownRecipeErr != nil`. Usar servidor local; no llamar servicios pagos ni depender de una clave real en tests.
- [ ] Ejecutar `go test ./internal/sources ./internal/config -v`, esperando FAIL de los adaptadores ausentes.
- [ ] Implementar Guardian con búsqueda de artículos de secciones acordadas y solicitud de cuerpo, usando la documentación oficial y cuotas de su nivel no comercial. No activar sin clave del usuario. Credenciales en archivo 0600 y directorio 0700 de configuración, fuera de catálogo/DB de noticias; DTO solo indica si existe una clave, nunca la devuelve ni la registra.
- [ ] Implementar el adaptador de sitios para recetas verificadas en tarea 4, máximo dos dominios inicialmente. Resolver primero vacíos de Ecuador o anime/manga. Si una receta no puede verificarse, mantenerla desactivada y usar otra fuente; no inventar selectores ni rastrear todo el sitio. Registrar expresamente qué cobertura se logra y cuál queda pendiente.
- [ ] Ejecutar pruebas de credenciales —incluido `TestCredentialsFileModeAndRedaction`— y `make probe-sources` para las fuentes adicionales. Cerrar la matriz de cobertura pendiente de tarea 4 solo con evidencia real. La API opcional se verifica con fixtures sin afirmar operación autenticada hasta tener clave.
- [ ] Commit `feat: add optional API and validated website adapters`.

## Task 9: Casos de uso y puente Go–escritorio

**Files:** crear `internal/app/service.go`, `dto.go`, `events.go`, `service_test.go`, `internal/platform/desktop.go`; modificar `main.go`, composición de dependencias y bindings generados bajo `frontend/bindings/`.

**Interfaces:** `app.Service` expone `Bootstrap()(app.Bootstrap,error)`, `ListArticles(domain.ListQuery)(domain.ArticlePage,error)`, `GetArticle(id domain.ID,fromSaved bool)(reader.View,error)`, `SaveArticle(domain.ID) error`, `UnsaveArticle(domain.ID) error`, `OpenOriginal(id domain.ID,fromSaved bool) error`. `fromSaved` selecciona instantánea en vez de artículo vivo también al abrir su URL. `app.Bootstrap` contiene categorías, fuentes sin secretos, estados y revisión. Ciclo Wails: `ServiceStartup(context.Context,application.ServiceOptions) error`, `ServiceShutdown() error`; foco nativo llama `syncer.Focus()`.

- [ ] Escribir `TestBootstrapReturnsCacheWithoutWaitingForNetwork`, `TestSaveUsesRequestedID`, `TestShutdownClosesWorkersBeforeDB`, `TestEventsFollowCommittedRevision`. Afirmar respuesta local mientras adaptador bloqueado, artículo correcto con solicitudes concurrentes y notificación posterior al commit. Aserciones: `bootstrapErr == nil` antes de liberar el adaptador, `saved.Article.ID == requestedID`, `publishedRevision > priorRevision` y lectura de la fila confirmada desde el receptor del evento.
- [ ] Ejecutar `go test ./internal/app -v`, esperando FAIL.
- [ ] Componer almacenamiento, catálogo, lector, registro y planificador; no introducir HTTP público ni servidor de producción adicional. Inicializar esquema/catálogo antes de ofrecer consultas locales. En fallo de escritura o migración, dar error recuperable sin borrar DB ni ejecutar restauraciones destructivas.
- [ ] Implementar fachada sin contexto expuesto a JS; utiliza el contexto de vida del servicio. `GetArticle(...,true)` llama `GetSaved` y no pide el cuerpo vivo; `OpenOriginal(...,true)` utiliza la URL de la instantánea. Registrar foco mediante evento nativo `events.Common.WindowFocus`. Cerrar ventana cancela trabajo y termina aplicación. Emitir `news:changed` con evento de tarea 5 y revisión creciente; frontend recupera estado local, no depende de recibir cada evento. Suscripción ocurre antes de Bootstrap, y tras recibirlo se reconcilia contra la última revisión observada.
- [ ] Ejecutar `go test -race ./internal/app ./internal/syncer`, `wails3 generate bindings` y compilación TypeScript. Confirmar que bindings provienen de Go v3 y no contienen claves. Esperado PASS sin métodos de actualización manual requeridos en la UI.
- [ ] Commit `feat: expose persistent news services to desktop UI`.

## Task 10: Interfaz B con lista y lectura estables

**Files:** crear `frontend/src/api.ts`, `state.ts`, `navigation.ts`, `news-list.ts`, `reader.ts`, `search.ts`, `frontend/src/state.test.ts`, `frontend/tests/news-reader.spec.ts`, `frontend/tests/bridge-fixture.ts`, `frontend/playwright.config.ts`; modificar `main.ts`, `styles.css`, paquetes y `Makefile`.

**Interfaces:** `api.ts` encapsula bindings/eventos reales; `state.ts` exporta `selectArticle(id:string):Promise<void>`, `selectCategory(id:string):Promise<void>`, `reconcileList(rows:ArticleRow[]):void`. La fixture de navegador implementa la misma API, no una segunda lógica del producto. `reader.ts` recibe exclusivamente `reader.View` ya saneada.

- [ ] Escribir pruebas `ignoresLateArticleResponse`, `keepsSelectionAndScrollAnchorOnNewRows` y `preservesOpenBodyUntilReselection`. Resolver primero la petición B y luego A debe mantener B; insertar nuevas filas conserva ID/offset del primer elemento visible y posición del lector; cuerpo actualizado espera nueva selección. Aserciones Vitest: `expect(selectedId).toBe("b")`, `expect(anchorAfter).toEqual(anchorBefore)`, `expect(openBody).toBe(originalBody)`. Ejecutar `npm --prefix frontend test -- --run` y observar FAIL.
- [ ] Implementar navegación, Portada agrupada con orden Ecuador/mundo/intereses y Guardadas; paginación incremental con claves ID, sin reemplazar todo el DOM en cada evento. Si un artículo aparece en varios grupos, una noticia ocupa una sola fila de Portada bajo la categoría de menor rango y conserva sus otras etiquetas; filtros individuales también la encuentran.
- [ ] Implementar lector con estados cuerpo/extracto/enlace, atribución, fecha publicada o detectada correctamente etiquetada y guardar/abrir original. La sección Guardadas pasa `fromSaved=true` a lectura/apertura. Usar contador de solicitud para descartar respuestas antiguas y manejar carga/error sin borrar la selección. Noticias nuevas se insertan automáticamente preservando ancla; no hace falta pulsar un indicador para actualizarlas.
- [ ] Añadir búsqueda local con debounce de 200 ms y cancelación lógica de respuestas; etiquetas accesibles, foco visible y atajos `/` para buscar y `Esc` para regresar a lista en ventana estrecha. Controles de guardar anuncian estado; al borrarse una guardada, enfocar la siguiente fila o el estado vacío. Tema sigue sistema y preferencia local; respetar reducción de movimiento.
- [ ] Ejecutar unitarias, `npm --prefix frontend run build` y `npm --prefix frontend run test:e2e`. En navegador verificar 1280×820, 1024×768 y 760×600, modo claro/oscuro y teclado; repetir el recorrido en WebKitGTK real porque Chromium no prueba el puente ni el motor final. No escribir tests de colores/píxeles que reflejen CSS; guardar capturas de revisión.
- [ ] Commit `feat: build the three-pane personal news reader`.

## Task 11: Personalización de categorías, fuentes y claves

**Files:** crear `internal/app/preferences.go`, `preferences_test.go`, `frontend/src/preferences.ts`, `frontend/tests/preferences.spec.ts`; modificar fachada, bindings, consultas de asignaciones y estilos.

**Interfaces:** `app.Service` añade `PutCategory(domain.Category)(domain.Category,error)`, `DeleteCategory(domain.ID) error`, `SetSourceEnabled(domain.ID,bool) error`, `DiscoverFeeds(string)([]sources.DiscoveredFeed,error)`, `AddFeed(string,domain.ID)(domain.Source,error)`, `SetAssignment(domain.Assignment) error`, `RemoveAssignment(sourceID,categoryID domain.ID) error`, `SetCredential(ref,value string) error`, `DeleteCredential(ref string) error`. Nuevos IDs/rangos los asigna Go; nombres vacíos se rechazan y duplicados se comparan sin distinguir mayúsculas.

- [ ] Escribir `TestCategoryWithoutSourcesIsEmptyAndActionable`, `TestDeletingCategoryKeepsSavedSnapshot`, `TestSharedSourceSurvivesCategoryDeletion`, `TestDisableSourceCancelsPendingWork`, `TestNewRuleReclassifiesCachedArticles`. Cambiar asignación/filtro debe actualizar también noticias ya almacenadas, no solo las futuras. Aserciones: `len(emptyCategory.Items) == 0`, `savedCountAfterDelete == savedCountBefore`, `matchingCachedArticlePresent == true`, `disabledSourceActiveJobs == 0`. Ejecutar `go test ./internal/app -run 'TestCategory|TestDeleting|TestShared|TestDisable|TestNewRule' -v`, esperando FAIL.
- [ ] Implementar CRUD y reglas: términos OR sin distinguir caso/diacríticos sobre título/extracto, sin expresiones regulares arbitrarias. Eliminar categoría pide confirmación breve con mensaje de que las guardadas se conservan. Cambios de fuentes/credenciales llaman `Scheduler.Reload`, cancelan fuentes desactivadas y programan consulta de la fuente nueva habilitada sin esperar diez minutos.
- [ ] Implementar gestión en UI: catálogo sugerido por tema, activar/desactivar, agregar categoría, pegar sitio/feed, elegir canal descubierto y términos opcionales. No confundir «sin publicaciones» con «sin fuentes». URL HTML sin feed/conector ofrece explicación y deja la categoría utilizable con otra fuente.
- [ ] Añadir formulario de clave API opcional: guardar/borrar, mostrar solo estado configurada/no configurada y limpiar campo después de enviar. Abrir registro del proveedor solo por acción del usuario; no contratar, enviar correo ni crear cuenta desde la app.
- [ ] Ejecutar pruebas Go y `npm --prefix frontend run test:e2e -- preferences.spec.ts`. Comprobar reinicio, filtros sobre caché y que una clave nunca vuelva en Bootstrap, errores o logs. Esperado PASS y ninguna edición manual de JSON requerida para el usuario.
- [ ] Commit `feat: manage personal categories and source preferences`.

## Task 12: Instalación local, aceptación y documentación

**Files:** crear `packaging/linux/mi-noticiero.desktop.in`, `mi-noticiero.svg`, `install.sh`, `uninstall.sh`, `install_test.sh`, `README.md`, `docs/validation/acceptance.md`, `internal/app/acceptance_test.go`, `frontend/tests/acceptance.spec.ts`; modificar `Makefile`, configuración de compilación y `.gitignore` para binarios/logs/credenciales.

**Interfaces:** `make check` ejecuta formato, `go vet ./...`, comprobación TypeScript y compilación frontend; `make test` ejecuta `go test -race ./internal/...` y Vitest; `make test-e2e` ejecuta Playwright; `make desktop-build` produce `dist/mi-noticiero`. Instalador admite `DESTDIR` para staging y rutas XDG, no necesita root; desinstalador conserva datos salvo petición separada explícita.

- [ ] Escribir `TestAcceptanceMorningAfternoonOffline`: con reloj y servidor local, primera consulta, nueva entrada por la tarde, guardado y reapertura sin red conservan lo acordado. Aserciones: `afternoonCount == morningCount+1`, `savedOffline.Article.BodyHTML == savedMorningBody`, `activeJobsAfterClose == 0`. Añadir recorrido e2e equivalente con la fixture. Ejecutar pruebas nuevas y observar FAIL si falta una integración.
- [ ] Implementar empaquetado con ejecutable, `.desktop` y SVG original sencillo. Lanzador usa nombre «Mi Noticiero», ejecutable instalado con ruta correctamente escapada y apertura sin terminal. No instalar Node, un servidor de desarrollo, un demonio ni un actualizador permanente en el equipo final.
- [ ] Probar instalador/desinstalador en `DESTDIR=/tmp/mi-noticiero-stage`, incluidos espacios en las rutas, permisos y preservación de `news.db`; `bash packaging/linux/install_test.sh` debe pasar. No instalar en carpetas personales fuera del espacio permitido cuando el entorno lo impida: entregar staging y el comando exacto de instalación, sin simular que el lanzador real ya existe.
- [ ] Ejecutar `make check`, `make test`, `make test-e2e` y `make desktop-build`. Verificar dependencias de runtime del binario y abrir la compilación final desde GNOME en Wayland. Marcar cada escenario 1–12 del diseño con evidencia o pendiente concreto; las pruebas de navegador no sustituyen esta comprobación nativa.
- [ ] Completar README: requisitos Arch comprobados, compilación, instalación/desinstalación, ubicaciones XDG, fuentes disponibles, clave Guardian opcional, lectura sin conexión, ausencia de ingesta al cerrar y límites de historia de feeds. Cerrar la matriz de fuentes y lectura real; no declarar listo si una categoría inicial sigue sin cobertura viable o falta prueba nativa.
- [ ] Commit `feat: package and verify the personal desktop news app` y registrar resultado completo de aceptación. Proponer versión local `0.1.0`; publicar/AUR queda fuera del alcance.

## Revisión del plan antes de entregarlo

- Cobertura: los doce escenarios del diseño se asignan a tareas 1, 3–7 y 9–12; fuentes/capacidades a 2, 4 y 8.
- Cada tarea de comportamiento tiene pruebas específicas, un resultado comprobable y su commit; los spikes se verifican con evidencia de ejecución y no con tests que solo repitan configuración.
- Contratos compartidos se definen una vez; en ejecución, si una firma necesita cambiar, actualizar consumidores y plan antes de cerrar la tarea.
- Revisión visual requiere motor real y escritorio objetivo; no se contabiliza un intento bloqueado como PASS.
- Se preserva la distinción entre candidato, integración probada con fixture y fuente validada en vivo.

## Handoff

Plan preparado para revisión del usuario. La aprobación del diseño autorizó planificar; este turno no inicia implementación.

Método recomendado: ejecución directa en esta sesión, tarea por tarea, con revisión independiente final. Las interfaces están muy relacionadas y la viabilidad inicial puede cambiar detalles de las tareas posteriores. Alternativa: implementador y revisor nuevos por tarea, con mayor separación de contexto y costo. Conservar el método que el usuario elija para la ejecución.
