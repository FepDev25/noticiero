# Mi Noticiero

Noticiero personal de escritorio para Arch Linux y GNOME, con Go, GTK4/WebKitGTK, SQLite y una interfaz TypeScript. Distribución de tres paneles: categorías, lista de noticias y lector.

## Uso

El ejecutable compilado queda en `dist/mi-noticiero`:

```sh
./dist/mi-noticiero
```

La interfaz inicia siempre en modo claro, aunque GNOME use modo oscuro. El botón **Modo oscuro** permite alternar durante la sesión y cambia entre luna y sol. Los iconos de controles, secciones y deportes proceden de **Tabler Icons 3.50.0**: 22 SVG locales, sin CDN ni peticiones de red. El lanzador utiliza su glifo de noticias; licencia y procedencia en `frontend/assets/tabler/` y avisos incluidos en los SVG incrustados.

Muestra lo almacenado y consulta las fuentes automáticamente al abrir, al recuperar foco después de dos minutos y cada diez minutos mientras sigue abierta. No hay botón de actualización. Cerrar la ventana termina la aplicación y sus consultas.

Juegos tiene MMOs como subsección; Deportes incluye Chelsea FC, Denver Nuggets y Novak Djokovic. Haz clic en el nombre para abrir sus noticias y en la flecha para desplegar sus subsecciones. Cada lista conserva sus fuentes y filtros propios; Portada reúne las coincidencias sin duplicarlas y respeta la prioridad de la sección principal.

En **Personalizar → Categorías**, el campo Sección principal permite crear o mover una subsección. Hay un nivel de anidación. Al borrar una categoría principal sus subsecciones pasan al nivel superior y las guardadas permanecen. La ampliación inicial se instala una sola vez y respeta los cambios posteriores. [Verificación y cobertura deportiva](docs/validation/subsections-acceptance.md).

Desde **Personalizar** puedes crear o quitar categorías, activar fuentes, asociarlas a temas y agregar la URL de un sitio o feed. Cada asignación permite incluir o excluir palabras, etiquetas originales del medio y secciones de la URL. Separa valores con comas: basta una inclusión de cualquiera de esos grupos; cualquier exclusión prevalece. Todo vacío incluye todas las noticias. Las etiquetas se comparan por nombre completo, sin distinguir mayúsculas ni acentos; las secciones son prefijos de rutas como `/actualidad/mundo/`. La búsqueda local usa títulos, extractos y nombres de medios.

La selección inicial separa las secciones de El Comercio, reduce contenido corporativo ajeno a modelos/herramientas en IA y filtra juegos o cuestionarios ajenos a anime/manga. Los feeds de versiones de Codex y Claude Code quedan desactivados por defecto; puedes reactivarlos en Personalizar. Los valores nuevos se instalan una sola vez, conservando reglas personalizadas y categorías eliminadas. Los cambios de clasificación conservan las guardadas. Son filtros explícitos y editables; conviene afinarlos según el uso.

La lectura interna muestra el texto suministrado por cada fuente, saneado y sin recursos activos. Un extracto o enlace se identifica como tal. **Abrir original** usa el navegador predeterminado, donde puedes utilizar tu suscripción al medio. La aplicación no importa contraseñas ni sesiones del navegador.

**Traducir al español** usa Google Cloud Translation Basic (NMT) únicamente cuando lo solicitas. **Ver original** vuelve al texto de la fuente; la traducción no modifica noticias ni copias guardadas. Se traduce el contenido disponible y se conserva una caché local para no repetir consumo al releer.

Configura `GOOGLE_TRANSLATE_API_KEY=…` o `key=…` en un `.env` local (ignorado por Git; no compartas su valor). Al ejecutar `make install-user` se copia únicamente esa clave a `~/.config/mi-noticiero/translation.env`, con permisos0600, para el lanzador GNOME. También se admite la variable de entorno `GOOGLE_TRANSLATE_API_KEY`. Si no hay clave de entorno/archivo, puedes guardarla desde **Personalizar → APIs y traducción**. Allí se muestra el origen y el contador, nunca la clave. Si cambias el `.env` del proyecto, vuelve a instalar para actualizar la copia de GNOME.

El límite local inicial es500.000 caracteres por mes UTC y cuenta reservas/intentos de forma conservadora; no representa el crédito gratuito restante ni el consumo de otros clientes del proyecto Google. Las noticias de más de100.000 caracteres no se traducen en esta entrega. Errores o límites dejan el original abierto. [Detalles de validación](docs/validation/2026-11-06-translation.md).

**Guardar** conserva los datos y el texto que ya esté disponible. Las copias guardadas permanecen aunque cambie el original o quites una categoría; solo una copia sin cuerpo puede completarse cuando llegue el texto. Las imágenes remotas no forman parte de la lectura sin conexión. La caché normal dura treinta días; las guardadas no caducan.

### Periódico retro

**Leer periódico**, en la cabecera, abre el periódico dentro de la aplicación. Elige temas y/o fuentes: sus noticias se suman sin duplicar artículos. Puedes preparar hasta 6, 12, 18 o 24 artículos; la composición crea páginas de seis y mantiene la prioridad de Ecuador. Los artículos sin foto también tienen su lugar. La preparación ocurre en segundo plano y puede cancelarse.

La edición usa cuerpos RSS suministrados por las fuentes y extracción HTML específica para El Comercio Ecuador, BBC Mundo y The Guardian. Los directos, accesos restringidos, textos demasiado breves y cuerpos no verificables quedan fuera. No todos los medios permiten recuperar artículos completos. La cobertura depende del formato que entregue cada portal; no se completa un extracto con texto inventado.

Pulsa un titular para leer dentro del mismo modal. Puedes cambiar fotos entre tinta y color, ampliar el texto, traducir bajo demanda y guardar el artículo en **Guardadas**. **Visitar la publicación original** abre el navegador predeterminado. **Ampliar** ocupa toda el área disponible de la ventana de la app.

**Conservar edición** guarda su selección, orden, textos e imágenes locales, independientes del caché de noticias. En **Ediciones → Tu hemeroteca** puedes reabrirla sin descargarla de nuevo o eliminarla. Las conservadas permanecen; también se retienen las tres ediciones recientes sin conservar. Si quitas la conservación de una edición más antigua, saldrá de la hemeroteca y volverás al selector. Una actualización del portal no cambia una edición existente ni el texto que se envía a traducir desde ella. El guardado individual conserva el texto; las fotos pertenecen a la edición.

Las primeras fotos compatibles proceden de los servidores de imágenes de El Comercio, BBC y Guardian. Se guardan en SQLite y se entregan a WebKit como imágenes locales; el frontend no contacta a los medios. La cabecera usa UnifrakturMaguntia, incrustada localmente con su licencia OFL en `frontend/assets/newspaper/`. [Validación y límites de esta entrega](docs/validation/2026-11-06-newspaper.md).

## Lanzador de GNOME

Para instalar el ejecutable y su ícono en tu usuario, desde tu terminal:

```sh
make install-user
```

Instala el binario en `~/.local/bin/mi-noticiero`, la entrada `local.mi_noticiero.desktop` en el directorio XDG de aplicaciones y el ícono en el tema hicolor del usuario. Después busca **Mi Noticiero** en el lanzador de GNOME.

```sh
make uninstall-user
```

Desinstala únicamente binario, lanzador e ícono; conserva noticias y configuración. Para probar el instalador sin afectar tus ubicaciones normales, usa `DESTDIR=/tmp/mi-noticiero-stage make install-user`.

## Compilación y comprobaciones

Herramientas de desarrollo: Go 1.27, compilador C, `pkg-config`, Node/npm, TypeScript (`tsc`) y Python 3 para el instalador. Bibliotecas nativas: GTK4, WebKitGTK 6.0 y SQLite. No se necesita Node para ejecutar el producto instalado.

```sh
pkg-config --modversion gtk4 webkitgtk-6.0 sqlite3
make desktop-build
make check
make test
```

Los módulos Go están fijados en `go.mod`/`go.sum`. La compilación de la interfaz usa el TypeScript instalado, sin bundler ni dependencias JavaScript de ejecución. La suite de interfaz utiliza el runner de Node y no necesita Vitest.

Pruebas adicionales:

```sh
./dist/mi-noticiero --self-check --profile-dir /tmp/mi-noticiero-check
make probe-sources
make test-e2e
```

La primera comprueba almacenamiento y catálogo, sin afirmar que funcionan la ventana ni las fuentes en vivo. `probe-sources` consulta las fuentes activas y escribe `docs/validation/sources-with-games.json`; devuelve error si alguna falla. `test-e2e` necesita Playwright y un Chromium ejecutable; acepta las variables `PLAYWRIGHT_MODULE` y `CHROMIUM_EXECUTABLE`. Las pruebas de navegador usan datos de prueba y no sustituyen una prueba del host GTK/WebKit real.

## Fuentes y estado de esta entrega

El catálogo contiene 42 fuentes, 38 activas por defecto y cuatro opcionales: Guardian API, Bellingcat y los dos feeds de versiones. La auditoría previa comprobó 19 canales el 6 de noviembre de 2026 descargando sus respuestas y procesándolas con el adaptador de la app: 17 con publicaciones recientes y dos feeds de GitHub con actualizaciones recientes, sin fecha de publicación. Se corrigieron las rutas de Ecuador y Política de El Universo según su directorio oficial. La nueva compilación aplica esas dos correcciones a perfiles existentes conservando las preferencias del usuario.

`verified: true` registra esta comprobación técnica del canal; no garantiza disponibilidad futura, artículo completo ni cobertura editorial. Guardian API y Bellingcat siguen sin validar en vivo. Véase la [matriz y evidencia de fuentes](docs/validation/source-matrix.md), que distingue la descarga con `curl` de la reproducción mediante el parser Go y de la prueba del transporte Go directo.

La API de Guardian está desactivada inicialmente. Puedes consultar sus condiciones, obtener tu propia clave y guardarla desde **Personalizar → API opcional**. La app la almacena en configuración privada y no la devuelve a la interfaz. No contrata servicios ni genera resúmenes con LLM.

Juegos reúne once seguimientos: Clash Royale, Guild Wars 2, LoL PC, Wild Rift, Elder Scrolls (incluye ESO), EverQuest I/II, Minecraft estable Java/Bedrock, AoE II DE, Final Fantasy (incluye XIV), Cuphead y Dream League Soccer. MMOs permite descubrir títulos y seguir proyectos, empezando por Guild Wars 3. Usa el selector de cada sección para filtrar antes de paginar. En **Personalizar → Seguimientos** puedes agregar, editar, desactivar o quitar perfiles y sus reglas por fuente. Agregar un nombre sin fuentes no busca medios nuevos automáticamente. Desactivar un perfil conserva sus guardadas y los otros juegos de fuentes compartidas. La selección de cada seguimiento se edita en esa pestaña; los filtros personalizados que pongas en Fuentes actúan como restricciones adicionales. Las asignaciones que ya existían antes de esta ampliación conservan su selección propia.

Las 19 fuentes nuevas se describen en [validación de Juegos/MMOs](docs/validation/games-sources.md). DLS cubre parcialmente notas del desarrollador para Android; Studio MDHR no expone fechas y sus noticias se identifican por detección. Las actualizaciones sin publicación se muestran como actualizadas. Los días informados sin hora conservan esa precisión. No se añaden emuladores, ports ni parches comunitarios.

Los conectores de sitios requieren una receta validada para el dominio; esta entrega activa ocho sobre respuestas públicas comprobadas. No se promete extraer contenido de cualquier URL.

**Verificación en tu escritorio:** las capturas proporcionadas por el usuario confirman que la ventana abre en GNOME, las categorías muestran noticias reales y funciona la lectura interna y la presentación de extractos. La sesión automatizada sigue sin acceso gráfico; el transporte HTTP Go tiene restricciones de red. La cobertura completa, frescura de todas las fuentes y los recorridos restantes se detallan en [aceptación](docs/validation/acceptance.md).

## Datos locales

- Noticias, categorías y guardadas: `$XDG_DATA_HOME/mi-noticiero/news.db`; por defecto `~/.local/share/mi-noticiero/news.db`.
- Claves opcionales: `$XDG_CONFIG_HOME/mi-noticiero/credentials.json`; por defecto `~/.config/mi-noticiero/credentials.json`, permisos 0600.
- Directorio de estado: `$XDG_STATE_HOME/mi-noticiero`; por defecto `~/.local/state/mi-noticiero`.

Un perfil de prueba separado evita utilizar tus datos normales:

```sh
./dist/mi-noticiero --profile-dir /tmp/mi-noticiero-manual
```

No hay servidor central, cuenta de la aplicación ni sincronización. Si la aplicación permanece cerrada durante días, un feed puede haber descartado publicaciones antiguas; abrirla recupera lo que las fuentes aún entreguen.

## Decisiones y documentos

- [Diseño aprobado](docs/superpowers/specs/2026-11-06-mi-noticiero-design.md).
- [Plan y contratos](docs/superpowers/plans/2026-11-06-mi-noticiero-implementation.md).
- [Cambio de host y dependencias](docs/decisions/desktop.md).
- [Investigación de fuentes](docs/research/2026-11-06-fuentes-noticias.md).

El usuario inicializó Git después de la primera entrega. El código, las pruebas y la documentación se organizan en commits por responsabilidad; los ejecutables, cachés, credenciales y bases locales quedan fuera del repositorio.
