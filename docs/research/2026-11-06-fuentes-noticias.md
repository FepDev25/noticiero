# Investigación de fuentes para Mi Noticiero

Fecha de consulta: 6 de noviembre de 2026. Investigación para el brainstorming; no es un diseño aprobado ni una implementación.

## Conclusión

La propuesta más prometedora es un catálogo inicial de fuentes con RSS/Atom como base, APIs puntuales cuando aporten contenido o búsquedas útiles y adaptadores de sitios solo donde haya un vacío importante. Ecuador y actualidad mundial deben tener prioridad editorial. No se necesita un LLM para obtener las noticias.

La lectura híbrida sigue siendo apropiada: contenido suministrado por el feed o API dentro de la aplicación, y enlace al original siempre disponible. La extracción adicional de artículos es una capacidad distinta que debe evaluarse por fuente; no está demostrada por la existencia de un feed.

## Lo que ya decidió el usuario

- Aplicación de escritorio con Go, en Arch Linux con GNOME, abierta desde su ícono.
- Noticias disponibles al abrir; actualización automática en segundo plano, también al volver durante el día. Sin botón de actualizar como requisito de uso.
- Prioridad: Ecuador —política, seguridad, economía y actualidad— y mundo/conflictos.
- Otros temas: LLMs, agentes y sus aplicaciones; fútbol, NBA y tenis; anime y manga.
- Español e inglés. Categorías modificables, noticias guardadas y lectura híbrida.
- La aplicación debe ayudar a descubrir fuentes; el usuario actualmente se informa principalmente en X.
- Sin resúmenes de noticias generados por LLM.

## Alcance y límites de la comprobación

Se consultaron páginas de los proveedores, documentación, precios y rutas de feeds mediante búsqueda y navegación web. Se distinguieron estos estados:

- **Documentado:** el propio proveedor publica la capacidad o dirección.
- **XML observado:** la herramienta reporta una respuesta XML/RSS/Atom, pero no permite leerla. No confirma que el documento sea válido, reciente o suficientemente completo.
- **Pendiente:** la ruta no fue accesible, hubo un bloqueo o no se confirmó un canal de integración.
- **Redirección:** una ruta candidata llevó a una página HTML, por lo que no se acepta como feed.
- **Actividad en revisión:** existe un anuncio editorial que afecta su utilidad como fuente de actualidad.

La terminal no pudo resolver nombres de Internet. El navegador de investigación rechazó varios tipos de contenido XML y algunos sitios limitaron su acceso. Ninguna fuente se declara integrada ni validada de extremo a extremo. Un 403 de esta herramienta no prueba que la aplicación vaya a recibir el mismo bloqueo.

No se crearon cuentas, solicitaron claves, contrataron servicios ni probaron APIs autenticadas. Tampoco se midieron cobertura, latencia, volumen, duplicados o calidad de extracción con una muestra de artículos.

## Ecuador

| Fuente | Aporte propuesto | Evidencia de integración | Evaluación |
| --- | --- | --- | --- |
| [El Universo](https://www.eluniverso.com/rss/) | Actualidad, política, economía, seguridad, ciudades y deportes | Directorio RSS oficial por secciones; dos enlaces de noticias devolvieron tipo XML a la herramienta | Primer candidato para la base nacional. El directorio promete titulares y enlaces; no texto completo |
| [El Comercio de Ecuador](https://www.elcomercio.com/pages/rss/) | Segundo medio generalista nacional | Publica instrucciones RSS; `/rss` dio 403, mientras `/feed/` fue identificado como RSS por la herramienta | Candidato prioritario, con ruta vigente y frescura pendientes. No confundir con el medio peruano |
| [Primicias](https://www.primicias.ec/) | Política, seguridad, economía, sociedad y fútbol ecuatoriano | Portal consultado; `/feed/` redirigió a la portada y `/rss/` no fue accesible | Alto interés editorial, integración sin resolver. No prometer un RSS basándose en listas externas |
| [Ecuavisa](https://www.ecuavisa.com/) | Actualidad y cobertura nacional complementaria | Portal accesible; `/rss` no accesible mediante la herramienta | Candidato para investigación de adaptador o descubrimiento indirecto |
| [Plan V](https://planv.com.ec/) | Investigación, política y reportajes | Portal consultado; `/feed/` reportado como RSS | Complemento de profundidad; distinguir noticias, análisis y opinión |
| [Ecuador Chequea](https://ecuadorchequea.com/) | Verificaciones de afirmaciones y contenidos virales | Portal consultado; `/feed/` reportado como RSS | Complemento de verificación, no sustituto del flujo de actualidad |
| [La República](https://www.larepublica.ec/feed/) | Alternativa para diversificar la cobertura | Ruta reportada como RSS; contenido y actividad no inspeccionados | Reserva técnica hasta evaluar contenido y frescura |
| [GK](https://gk.city/2026/10/30/gk-toma-pausa-para-reinventarse/) | Archivo de explicaciones e investigaciones | Feed identificado como RSS; el medio anunció una pausa indefinida y cese de nuevo contenido | No usar como pilar de noticias recientes sin comprobar una reanudación |

El anuncio de GK tiene una fecha de actualización del 29 de octubre, aunque su URL lleva el día 30. El sitio también muestra elementos con fechas posteriores: la conclusión prudente es revisar su actividad, no deducir el estado de todo el medio a partir de una fecha de portada.

Se probaron además rutas candidatas de Teleamazonas y Expreso, sin lograr confirmarlas. Eso no demuestra que carezcan de RSS u otras vías de integración.

### Rutas nacionales observadas

| Fuente | Ruta | Resultado observado |
| --- | --- | --- |
| El Universo, política | `https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/politica?outputType=xml` | Enlazada desde el directorio oficial; tipo `application/xml` |
| El Universo, Ecuador | `https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/ecuador?outputType=xml` | Enlazada desde el directorio oficial; tipo `application/xml` |
| El Comercio | `https://www.elcomercio.com/feed/` | Tipo `application/rss+xml` |
| Plan V | `https://planv.com.ec/feed/` | Tipo `application/rss+xml` |
| Ecuador Chequea | `https://ecuadorchequea.com/feed/` | Tipo `application/rss+xml` |
| La República | `https://www.larepublica.ec/feed/` | Tipo `application/rss+xml` |
| GK | `https://gk.city/feed/` | Tipo `application/rss+xml`; actividad editorial en revisión |
| Primicias | `https://www.primicias.ec/feed/` | Redirección a HTML; rechazar como ruta de feed |

## Mundo y conflictos

| Fuente | Aporte propuesto | Integración y límites |
| --- | --- | --- |
| [BBC Mundo / BBC News](https://support.bbc.co.uk/platform/feeds/NewsFeeds.htm) | Actualidad mundial en español e inglés | Hay documentación oficial de feeds. La ruta de Mundo devolvió tipo XML; campos y frescura pendientes |
| [DW](https://rss.dw.com/rdf/rss-sp-all) | Cobertura internacional en español | Ruta candidata identificada como XML; no se inspeccionó el cuerpo |
| [The Guardian](https://open-platform.theguardian.com/access/) | Mundo, política y conflictos; candidato fuerte para lectura interna | API oficial con texto de artículos, clave y nivel no comercial gratuito; cuotas detalladas abajo |
| [Al Jazeera English](https://www.aljazeera.com/xml/rss/all.xml) | Ampliar las perspectivas geográficas sobre conflictos | Ruta identificada como RSS; pendiente evaluar contenido, cobertura y campos |
| [Le Monde en inglés](https://www.lemonde.fr/en/about-us/article/2026/03/27/le-monde-rss-feeds_6751860_115.html) | Otra perspectiva internacional | Directorio oficial por temas. El uso RSS se describe como personal, no profesional y no colectivo. No garantiza acceso a artículos de suscriptores |
| [Bellingcat](https://www.bellingcat.com/tag/conflict/) | Investigaciones de fuentes abiertas sobre conflictos | Se consultó su sección de conflictos; `/feed/` identificado como RSS. Complemento de investigación, no flujo exhaustivo de última hora |
| [ReliefWeb](https://apidoc.reliefweb.int/) | Consecuencias humanitarias y reportes de situación | API JSON oficial; requiere `appname` aprobado. Útil como complemento especializado |

France 24 queda como candidato editorial adicional: no se pudo verificar directamente su canal en español con esta herramienta. No se incluye como integración lista.

Rutas candidatas observadas: `https://feeds.bbci.co.uk/mundo/rss.xml`, `https://rss.dw.com/rdf/rss-sp-all`, `https://www.aljazeera.com/xml/rss/all.xml`, `https://www.bellingcat.com/feed/`.

Propuesta editorial: combinar fuentes, conservar atribución y distinguir noticia, opinión, investigación y comunicado. Agrupar coberturas del mismo acontecimiento no debe ocultar versiones distintas ni dar por independientes publicaciones que reproducen el mismo despacho de agencia.

## LLMs y agentes

| Fuente | Para qué serviría | Estado |
| --- | --- | --- |
| [OpenAI News RSS](https://openai.com/news/rss.xml) | Anuncios del fabricante | Respuesta identificada como XML; entradas y contenido sin inspeccionar |
| [Anthropic News](https://www.anthropic.com/news) | Anuncios de modelos, productos y agentes | Sala de prensa consultada; no se confirmó RSS oficial en esta investigación |
| [Google AI RSS](https://blog.google/technology/ai/rss/) | Novedades de IA de Google | Ruta identificada como XML; filtrar publicaciones ajenas a los intereses concretos |
| [Hugging Face](https://huggingface.co/blog) | Modelos y herramientas del ecosistema abierto | `https://huggingface.co/blog/feed.xml` identificado como RSS; revisar alcance editorial frente a artículos de la comunidad |
| [Releases de Claude Code](https://github.com/anthropics/claude-code/releases) | Cambios publicados de una aplicación de agentes | `https://github.com/anthropics/claude-code/releases.atom` identificado como Atom |
| [Releases de Codex](https://github.com/openai/codex/releases) | Cambios publicados de otra aplicación de agentes | `https://github.com/openai/codex/releases.atom` identificado como Atom |

Los anuncios de fabricantes son fuentes primarias sobre sus productos, pero su evaluación de esos productos tiene interés comercial. Propuesta: identificarlos como anuncios oficiales y, después, complementar con cobertura independiente evaluada por separado.

Los feeds de versiones permiten seguir herramientas elegidas sin depender exclusivamente de X. No prueban que todas las funciones de un producto se anuncien ahí; cambios de servicios alojados pueden publicarse en otros canales.

## Deportes

| Fuente | Uso propuesto | Estado |
| --- | --- | --- |
| [BBC Sport, fútbol](https://feeds.bbci.co.uk/sport/football/rss.xml) | Noticias internacionales de fútbol | Tipo XML observado |
| [BBC Sport, tenis](https://feeds.bbci.co.uk/sport/tennis/rss.xml) | Noticias de tenis | Tipo XML observado |
| [The Guardian, NBA](https://www.theguardian.com/sport/nba/rss) | Cobertura periodística de NBA | Tipo XML observado |
| [NBA News](https://www.nba.com/news) | Noticias oficiales de NBA | Portal accesible; canal de ingesta pendiente |
| [WTA News](https://www.wtatennis.com/news) | Cobertura oficial de tenis femenino | Portal consultado; no se confirmó feed o API |
| El Universo y Primicias | Fútbol ecuatoriano | El primero documenta canales deportivos; integración del segundo pendiente |

Las rutas probadas de ESPN devolvieron una comprobación de navegador; no se validaron. ATP devolvió 403 en la ruta ensayada. Mantenerlos como candidatos, sin asumir que sean imposibles de integrar.

Noticias deportivas y marcadores en directo son necesidades distintas. Para la primera versión se propone cubrir noticias; no se ha acordado un servicio de resultados, calendarios o estadísticas.

## Anime y manga

| Fuente | Uso propuesto | Estado |
| --- | --- | --- |
| [Crunchyroll News](https://www.crunchyroll.com/hi/news/about) | Anuncios, estrenos y novedades de anime | La página oficial indexada menciona RSS y equipo editorial multilingüe. La navegación no permitió extraer los enlaces; rutas ES/EN y contenido pendientes |
| [VIZ Blog](https://www.viz.com/blog) | Anuncios de manga y anime de su catálogo | Portal consultado, sin RSS/API confirmado. Sus lanzamientos no deben suponerse disponibles en Ecuador |
| [Anime News Network](https://www.animenewsnetwork.com/) | Candidato para ampliar cobertura de anime y manga | Sitio y ruta RSS candidata no accesibles con esta herramienta; no validado |

Una noticia de anuncio, la fecha de estreno en Japón y la disponibilidad en una plataforma en Ecuador son hechos distintos. El producto debe conservar esas diferencias. Tampoco se ha acordado seguir cada capítulo o episodio: podría saturar la sección si el objetivo es enterarse de novedades.

## APIs: utilidad y costo observado

Los precios se consultaron en esta fecha y deben revisarse antes de contratar. Las cuotas gratuitas no garantizan cobertura suficiente de Ecuador.

| Servicio | Evidencia oficial | Evaluación para este proyecto |
| --- | --- | --- |
| [Guardian Open Platform](https://open-platform.theguardian.com/access/) | Developer: uso no comercial gratuito, hasta 500 llamadas/día y 1/segundo, acceso a texto de artículos | Buena API complementaria para lectura interna. Requiere clave; revisar términos para el uso final |
| [GDELT](https://gdeltproject.org/data.html) | Ofrece APIs de búsqueda y análisis de cobertura; [DOC 2.0](https://blog.gdeltproject.org/gdelt-doc-2-0-api-debuts/amp/) documenta consultas de noticias | Candidato para descubrir enlaces y ampliar cobertura. No confundir búsqueda sobre texto con entrega del artículo completo; cobertura local y operación sin probar |
| [ReliefWeb](https://apidoc.reliefweb.int/) | API de reportes y datos humanitarios; `appname` aprobado. [Reportes](https://apidoc.reliefweb.int/read/resources/reports/) pueden incluir cuerpo y adjuntos | Complemento para conflictos; atribución y derechos dependen también de la fuente original |
| [NewsAPI.org](https://newsapi.org/pricing) | Gratis: 100 solicitudes/día, 24 h de retraso, solo desarrollo/pruebas. Business mensual: USD 449. No entrega artículo completo con ningún plan | Mala base para la app de uso diario: el plan gratuito no cubre ese uso y la demora contradice su propósito |
| [GNews](https://gnews.io/pricing) | Gratis no comercial: 100 solicitudes/día, 10 artículos/solicitud, 12 h de retraso, contenido truncado a 250 caracteres. Essential mensual: EUR 49,99, tiempo real y contenido completo anunciados | Considerar solo si una prueba demuestra que cubre vacíos importantes. No basar la actualización inmediata en el nivel gratuito |
| [NewsData.io](https://newsdata.io/documentation) | Gratis: 200 créditos/día, 12 h de retraso y ventana reciente de 48 h. Basic mensual anunciado: USD 199,99 | Alternativa de descubrimiento; no recomendable como pilar gratuito de actualidad |
| [AP Media API](https://api.ap.org/media/v/docs/Getting_Started_API.htm) | Documentación oficial vinculada a contrato, credenciales y precios contratados | Servicio profesional a evaluar solo ante una necesidad y presupuesto concretos; no asumir acceso gratuito por ser API |
| [Reuters Connect](https://reutersagency.com/content-delivery-platforms/reuters-connect/) | Plataforma de contenido con API y oferta comercial | No se verificó un nivel gratuito para esta app. Fuera de la base inicial propuesta |

Google News RSS, RSSHub/RSS-Bridge y servicios que revenden feeds quedan para otra evaluación si hay vacíos: no se validaron aquí sus rutas, condiciones u operación. No deben tratarse como APIs oficiales de los medios.

## Tres enfoques posibles

1. **Solo RSS/Atom.** Pocas dependencias, sin cuentas por cada fuente y mantenimiento relativamente acotado. Puede dejar fuera medios relevantes para Ecuador o fuentes de anuncios sin feed.
2. **RSS/Atom + APIs específicas + pocos adaptadores. Recomendado.** Mantiene una base sencilla y cubre vacíos por fuente. Exige registrar fallos y mantener algunos conectores, pero evita depender de una sola API generalista.
3. **API generalista como centro.** Facilita búsquedas entre múltiples medios, con cuotas, costos, posibles retrasos y cobertura local por demostrar. Obtener enlaces sigue sin garantizar lectura interna.

Esta recomendación es una propuesta del asistente, pendiente de elección del usuario. No implica aprobar proveedores pagos.

## Selección inicial propuesta

- **Ecuador:** comenzar la validación con El Universo, El Comercio, Plan V y Ecuador Chequea; investigar cómo incluir Primicias y Ecuavisa por su cobertura. Reservar La República hasta evaluar contenido. GK queda en revisión de actividad.
- **Mundo:** validar BBC, DW, Al Jazeera y Guardian. Bellingcat y ReliefWeb como profundidad opcional; Le Monde como alternativa adicional.
- **IA/agentes:** anuncios oficiales y versiones de herramientas, con filtros para no convertir cada corrección menor en una noticia destacada.
- **Deportes:** BBC Sport, Guardian NBA y cobertura ecuatoriana. Añadir fuentes oficiales cuando su integración esté clara.
- **Anime/manga:** resolver primero RSS de Crunchyroll y acceso a ANN; evaluar VIZ como complemento de anuncios de su catálogo.

No activar todas las fuentes generales y todos sus subfeeds a la vez: medir primero repetición y volumen. Tener varias perspectivas no requiere duplicar cada titular en la portada.

## Qué falta probar antes de convertir una fuente en predeterminada

1. Descargar el feed/API con un cliente real y verificar formato, entradas, enlaces y fechas de publicación frente a fechas de modificación.
2. Inspeccionar una muestra de contenido para saber si ofrece título, extracto, imágenes o cuerpo. No presentar un extracto como artículo completo.
3. Observar varios días de actividad: frescura, duplicados, errores y volumen. No tratar un feed válido pero abandonado como actualización exitosa.
4. Evaluar condiciones de uso aplicables, atribución y almacenamiento del material que se quiere mostrar. RSS no implica permiso ilimitado de republicación.
5. Probar la lectura híbrida: contenido suministrado, eventual extracción por fuente y apertura del original. Para una suscripción web, abrir el navegador donde el usuario ya inicia sesión no equivale a disponer de una API del contenido.
6. Comprobar qué ocurre tras varios días con la app cerrada: un feed puede retener solo sus últimas entradas. Buscar novedades al abrir no garantiza recuperar todo lo publicado durante la ausencia.
7. Contrastar la cobertura de Ecuador de cualquier API candidata con una muestra de noticias locales y enlaces originales; una lista de países o un total global de fuentes no alcanza.

## Consecuencias propuestas para el producto

- Guardar por separado la última consulta exitosa y la fecha de la última publicación de una fuente.
- Mostrar lo almacenado y actualizar al abrir o regresar, con un intervalo mínimo para evitar peticiones repetidas por cada cambio de foco. Las cifras e intervalos quedan por decidir.
- Distinguir noticia nueva, actualización del mismo artículo y otra cobertura del mismo hecho.
- Conservar las noticias guardadas cuando se quite una categoría o fuente; pendiente de confirmar con el usuario.
- Tratar cada fuente como una integración con capacidades propias, sin prometer texto completo universal.
- Empezar sin LLM en la ingesta. Si después aporta al filtrado o clasificación, evaluarlo con ejemplos concretos y control del usuario.

Pendiente conversar: elección del enfoque de integración, presupuesto recurrente, política de selección y orden, comportamiento con la app abierta o cerrada, y alcance exacto de guardar para después.
