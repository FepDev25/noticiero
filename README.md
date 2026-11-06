# Mi Noticiero

**Tus temas, tus fuentes y un periódico hecho para ti.**

Mi Noticiero es una aplicación de escritorio para reunir las noticias que te interesan y leerlas con calma. Nació de una idea sencilla: abrir el noticiero al empezar el día y encontrar Ecuador, el mundo y los intereses personales en un solo lugar. Si vuelves por la tarde, la aplicación busca novedades automáticamente.

Puedes recorrer las noticias en una vista de categorías y lector, o preparar tu propia edición de un **periódico retro**: papel marfil, titulares clásicos, columnas y fotografías en tinta o color.

![El periódico retro de Mi Noticiero funcionando en GNOME](docs/assets/periodico-retro.png)

*Una edición real dentro de la aplicación, en GNOME. Las noticias e imágenes corresponden a sus publicaciones originales.*

## Un noticiero a tu manera

- **Todo en un lugar.** Actualidad de Ecuador, noticias mundiales, tecnología, deportes, anime, manga, juegos y MMOs.
- **Categorías y subsecciones propias.** Deportes puede contener Chelsea FC, Denver Nuggets y Novak Djokovic; Juegos puede tener su subsección de MMOs. Puedes agregar, editar o quitar temas.
- **Fuentes y filtros editables.** Combina RSS, APIs puntuales y conectores de sitios. Ajusta qué entra por palabras, etiquetas o secciones del portal.
- **Actualización automática.** Muestra lo almacenado y busca novedades en segundo plano al abrir, al recuperar el foco después de dos minutos y cada diez minutos mientras permanece abierta.
- **Lectura híbrida.** Lee dentro de la app cuando hay texto disponible o visita la publicación original en tu navegador.
- **Traducción al español.** Traduce bajo demanda con Google Cloud Translation y vuelve al original cuando quieras.
- **Lecturas para después.** Guarda artículos o conserva una edición completa en tu hemeroteca local.

La interfaz comienza en modo claro y permite alternar al oscuro. La aplicación está pensada para **Arch Linux y GNOME**, con un lanzador de escritorio propio.

## Tu edición de periódico

Abre **Leer periódico**, elige temas y/o fuentes y prepara una edición de hasta 6, 12, 18 o 24 artículos. La composición distribuye automáticamente las noticias en páginas de seis, con una principal, lecturas secundarias y prioridad para Ecuador.

El periódico se abre en un modal dentro de la app. Pulsa un titular para leer el artículo, cambia las fotografías entre tinta y color, ajusta el tamaño del texto o solicita una traducción. **Ampliar** aprovecha toda el área de la ventana.

La edición permanece como la abriste: las noticias que lleguen después pertenecen a una edición nueva. **Conservar edición** guarda los textos y las imágenes locales para volver a leerlos desde **Ediciones → Tu hemeroteca**, incluso sin conexión.

Las ediciones conservadas permanecen hasta que las elimines. También se guardan las tres más recientes sin conservar. Si quitas la conservación de una edición más antigua, saldrá de la hemeroteca.

### ¿Todas las noticias pueden entrar al periódico?

El periódico admite artículos con cuerpo completo disponible. Utiliza el contenido suministrado por RSS y extracción HTML específica para **El Comercio Ecuador, BBC Mundo y The Guardian**. También acepta cuerpos completos en texto plano, como los de Crunchyroll.

Los directos, accesos restringidos y textos no verificables quedan fuera. Otros medios pueden aportar únicamente extractos o enlaces para la vista habitual. La disponibilidad depende de cada portal; el texto que falte no se inventa ni se completa con un LLM.

Las imágenes compatibles del periódico proceden actualmente de los servidores de El Comercio, BBC y Guardian. Los artículos sin fotografía también tienen su lugar. **Visitar la publicación original** permite continuar en el navegador, donde puedes utilizar tus suscripciones al medio.

## Qué puedes seguir

| Tema | Selección inicial |
| --- | --- |
| Ecuador | Actualidad, política y noticias del país |
| Mundo y conflictos | Acontecimientos internacionales y contexto político |
| LLMs y agentes | Lanzamientos, aplicaciones y herramientas, con filtros para reducir ruido de versiones |
| Deportes | Fútbol, NBA y tenis; Chelsea FC, Denver Nuggets y Novak Djokovic |
| Anime y manga | Noticias y lanzamientos |
| Juegos | Clash Royale, Guild Wars 2, LoL, Wild Rift, Elder Scrolls, EverQuest, Minecraft, AoE II, Final Fantasy, Cuphead y Dream League Soccer |
| MMOs | Descubrimientos para PC y Android y proyectos en desarrollo, incluido Guild Wars 3 |

En **Personalizar** puedes ajustar las fuentes y sus asociaciones a temas. **Seguimientos** permite editar los juegos y proyectos con sus reglas. Agregar un tema o un nombre no descubre medios nuevos automáticamente: puedes asociarle fuentes existentes o agregar un feed.

## Empezar

Necesitas Go 1.27, un compilador C, `pkg-config`, Node/npm, TypeScript (`tsc`) y Python 3. Las bibliotecas nativas son **GTK4, WebKitGTK 6.0 y SQLite**.

Desde el repositorio:

```sh
pkg-config --modversion gtk4 webkitgtk-6.0 sqlite3
make desktop-build
./dist/mi-noticiero
```

Para instalar el ejecutable y el icono en tu usuario:

```sh
make install-user
```

Después busca **Mi Noticiero** en el lanzador de GNOME. Para actualizarlo, cierra la app, ejecuta el mismo comando y vuelve a abrirla. Node y TypeScript se utilizan para compilar; no se necesitan para ejecutar la aplicación instalada.

```sh
make uninstall-user
```

La desinstalación quita el ejecutable, el lanzador y el icono, y conserva tus noticias y configuración.

## Traducción y APIs opcionales

La lectura de noticias funciona sin configurar claves. Para traducir al español necesitas una clave de **Google Cloud Translation Basic (NMT)**. Usa [.env.example](.env.example) como referencia y configura tu `.env` local:

```dotenv
GOOGLE_TRANSLATE_API_KEY=tu_clave
```

También se admite `key=tu_clave`. Al instalar, se copia únicamente la clave de traducción a la configuración privada del usuario, con permisos `0600`, para que funcione desde el lanzador GNOME. Si cambias el `.env`, vuelve a instalar. Puedes usar la variable de entorno `GOOGLE_TRANSLATE_API_KEY` o, si no hay clave de entorno/archivo, configurarla desde **Personalizar → APIs y traducción**.

La traducción se solicita al pulsar el botón, conserva el original y utiliza una caché local para evitar repetir consultas del mismo contenido. En el periódico traduce la revisión incluida en la edición. El límite local es de **500.000 caracteres por mes UTC**, incluyendo intentos reservados; no representa el saldo ni el uso total facturado del proyecto Google. Las noticias de más de 100.000 caracteres quedan fuera de la traducción en esta versión.

La **API de The Guardian** es otra opción, independiente, para obtener texto estructurado. Se configura con su propia clave en la misma pestaña y viene desactivada. Los feeds funcionan sin ella. La aplicación no utiliza LLMs para redactar o resumir noticias.

## Tus lecturas se quedan en tu equipo

Mi Noticiero guarda sus datos en SQLite. No requiere una cuenta de la aplicación ni un servidor central.

| Datos | Ubicación por defecto |
| --- | --- |
| Noticias, temas, guardadas y ediciones | `~/.local/share/mi-noticiero/news.db` |
| Claves opcionales | `~/.config/mi-noticiero/credentials.json` |
| Clave de traducción instalada | `~/.config/mi-noticiero/translation.env` |
| Estado de la aplicación | `~/.local/state/mi-noticiero` |

Se respetan `XDG_DATA_HOME`, `XDG_CONFIG_HOME` y `XDG_STATE_HOME`. Las claves se guardan en archivos privados y sus valores no se muestran en la interfaz.

La caché habitual de noticias dura treinta días. Las guardadas conservan el texto disponible; las imágenes pertenecen a las ediciones del periódico. Las guardadas y las ediciones conservadas no caducan con el caché.

La app contacta a los medios para buscar noticias y recursos. Solo envía texto a Google cuando solicitas una traducción. Al cerrar la ventana terminan las consultas de noticias. Si pasan días sin abrirla, algunos feeds pueden haber retirado publicaciones antiguas que ya no será posible recuperar.

## Cómo está construido

**Go** coordina la ingesta, las consultas automáticas, el almacenamiento, las imágenes y la traducción. Un host de **GTK4/WebKitGTK mediante CGO** presenta una interfaz de **TypeScript y CSS**, conectada al núcleo con un puente JSON. Los recursos de la interfaz están embebidos en el ejecutable; no hay servidor web de producción.

El contenido de los portales se sanea antes de mostrarse. Las fotografías del periódico se descargan y validan en Go y se guardan localmente. La cabecera utiliza **UnifrakturMaguntia** y los iconos **Tabler Icons**, con sus licencias incluidas en [los recursos tipográficos](frontend/assets/newspaper/README.md) y [los iconos](frontend/assets/tabler/LICENSE).

## Desarrollo y comprobaciones

```sh
make check
make test
make desktop-build
```

Para probar sin utilizar el perfil habitual:

```sh
./dist/mi-noticiero --profile-dir /tmp/mi-noticiero-manual
./dist/mi-noticiero --self-check --profile-dir /tmp/mi-noticiero-check
```

El self-check comprueba almacenamiento y catálogo. Para auditar fuentes en vivo o ejecutar las pruebas de navegador:

```sh
make probe-sources
make test-e2e
```

Las pruebas de navegador requieren Playwright y Chromium; admiten `PLAYWRIGHT_MODULE` y `CHROMIUM_EXECUTABLE`. Usan un puente de prueba y complementan la comprobación real en GNOME. `probe-sources` realiza peticiones a los portales y genera un informe en `docs/validation/`.

La aplicación está en evolución. Las capturas del usuario confirman su funcionamiento en GNOME y la vista de periódico; cada comprobación automatizada y sus límites se documentan por separado. Los portales pueden cambiar formatos, limitar peticiones o entregar solo extractos. El estado de fuentes muestra esos casos y programa los reintentos que correspondan.

## Para explorar el proyecto

- [Guía para agentes y futuras sesiones](AGENTS.md).
- [Arquitectura del host de escritorio](docs/decisions/desktop.md).
- [Investigación de fuentes](docs/research/2026-11-06-fuentes-noticias.md).
- [Piloto del periódico retro](docs/research/2026-11-06-periodico-retro-piloto.md).
- [Diseño del periódico](docs/superpowers/specs/2026-11-06-newspaper-design.md).
- [Validación de la integración](docs/validation/2026-11-06-newspaper.md).
- [Compatibilidad con perfiles existentes](docs/validation/2026-11-06-newspaper-legacy-fix.md).
- [Cobertura de juegos y MMOs](docs/validation/games-sources.md).
