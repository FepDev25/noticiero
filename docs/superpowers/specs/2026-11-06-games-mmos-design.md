# Juegos seguidos y descubrimiento de MMOs

Estado: aprobado por el usuario, con plan y ejecución directa autorizados en esta sesión. Fecha: 6 de noviembre de 2026.

Implementación: completada; pruebas de lógica, migración y compilación aprobadas. Recorrido gráfico nuevo pendiente en GNOME; véase [aceptación](../../validation/games-acceptance.md).

Revisión de viabilidad: un revisor independiente leyó el diseño y no encontró decisiones importantes pendientes para poder planificarlo.

## Intención y alcance confirmado

El usuario quiere ampliar Mi Noticiero con las líneas 1 y 2 de la investigación: seguir juegos/sagas concretos y descubrir o vigilar MMOs para PC y móvil. Confirmó que su teléfono usa Android. Excluyó emulación, ports, recompilaciones y parches de la comunidad para evitar saturación. Ecuador y mundo conservan su prioridad y el resto de funciones existentes permanece disponible.

Lista inicial: Clash Royale, Guild Wars 2, League of Legends, Wild Rift, The Elder Scrolls, EverQuest, Minecraft, Age of Empires II, Final Fantasy, Cuphead y Dream League Soccer. Guild Wars 3 inicia la vigilancia de MMOs en desarrollo.

## Enfoques considerados

- Una categoría separada por cada juego: reutiliza casi toda la clasificación actual, pero llena la navegación de categorías y fragmenta el recorrido.
- Dos áreas de contenido con seguimientos específicos: agrupa las noticias y permite elegir un juego dentro de Juegos, además de distinguir descubrimientos de MMOs seguidos. Es la propuesta recomendada, acorde con la reducción de alcance elegida por el usuario.
- Un feed general de gaming con búsqueda: necesita menos configuración inicial, pero devuelve la mezcla y el ruido que motivan esta ampliación.

Se mantiene el enfoque ya elegido: RSS primero, APIs puntuales o conectores de sitios concretos cuando hagan falta, reglas locales explícitas y lectura híbrida. No se añade LLM, cuenta central ni servicio de pago obligatorio.

## Comportamiento propuesto

### Juegos

Se añade una sección Juegos a la navegación existente, después de las categorías actuales para respetar sus posiciones. Utiliza los mismos tres paneles. Tiene una selección “Todos mis juegos” y filtro por juego/saga; la búsqueda local opera dentro de esa selección y la paginación respeta el filtro.

Cada seguimiento tiene identidad estable, nombre, alcance/plataformas y selección por fuentes/alias inequívocos. Los once seguimientos se entregan preparados y activos. En Personalizar se pueden activar/desactivar, editar o agregar seguimientos asociándolos con fuentes existentes y reglas explícitas. Agregar un nombre no promete encontrar automáticamente medios nuevos; debe explicar si faltan fuentes.

El seguimiento no crea una categoría lateral por cada juego. Las categorías normales siguen siendo configurables como hoy; la representación persistente de los seguimientos es independiente de sus nombres visibles. El implementador elige el esquema/tablas y contratos concretos al escribir el plan, preservando estas relaciones.

Desactivar un seguimiento lo quita de las listas normales y de sus filtros, conserva sus guardadas y no altera otros seguimientos que compartan una fuente. Cambiar reglas reclasifica también la caché. Un artículo puede corresponder a varios juegos; Portada conserva la deduplicación física existente y no lo repite por cada coincidencia.

### MMOs

Se añade una sección MMOs con dos selecciones de contenido: Descubrir y En seguimiento, además de una vista de conjunto. Guild Wars 3 es el primer seguimiento preparado; se pueden agregar otros de la misma forma que los juegos.

Descubrir reúne noticias relacionadas con MMOs para PC y Android: anuncios, pruebas, acceso anticipado, lanzamientos y novedades que permitan conocer el juego. Incluye títulos ya disponibles que el usuario todavía no sigue. No marca automáticamente como MMO cualquier juego cooperativo o RPG. Noticias expresamente exclusivas de iOS quedan fuera inicialmente; si la fuente solo confirma “móvil”, se conserva esa precisión y no se inventa compatibilidad Android.

La plataforma y el tipo de hito se muestran cuando la fuente los identifica de forma comprobable; si son inciertos, se conserva la atribución y el texto original sin afirmar fechas/estados nuevos. La noticia de un seguimiento concreto puede coincidir con un descubrimiento, pero aparece una sola vez en la vista conjunta y en Portada.

## Selección inicial propuesta por el asistente

Son valores iniciales editables; se distinguen de las preferencias que el usuario expresó directamente.

- Incluir anuncios oficiales, expansiones, temporadas, contenido, parches regulares de balance y cambios relevantes para jugar. En Clash Royale, LoL y Wild Rift, balance no se trata como ruido técnico por defecto.
- Ofertas, cosméticos aislados, guías, códigos promocionales, streams, galerías, rumores y esports no se incorporan como flujo obligatorio; las reglas permiten ajustarlo.
- League of Legends PC y Wild Rift son seguimientos distintos. Evitar coincidencias genéricas como “LoL”, “EQ”, “FF” y “ESO” por subcadena.
- Elder Scrolls abarca la saga y ESO; EverQuest incluye I y II; Final Fantasy incluye la saga y sus MMOs. La identificación de cada entrega se conserva cuando la fuente la aporta.
- AoE II se prepara con Definitive Edition como canal de actualidad inicial; Minecraft incluye Java y Bedrock estables, con snapshots/previews fuera de la selección inicial. Cuphead sigue los anuncios de juegos de la marca, evitando mercancía general.
- Se consultan fuentes compartidas una sola vez por ciclo y se distribuyen sus resultados entre seguimientos. No activar simultáneamente cada feed general y todos sus subfeeds sin medir duplicación.

## Fuentes y requisitos de incorporación

La [investigación](../../research/2026-11-06-juegos-mmos-emulacion.md) y el [informe de sondas](../../research/2026-11-06-juegos-fuentes.json) contienen rutas, fechas y límites. Tener HTTP 200 o parser satisfactorio no acredita cobertura actual.

| Seguimiento | Base prevista y condición |
| --- | --- |
| Clash Royale | Blog oficial de Supercell; conector de índice/artículos validado con respuestas reales antes de activarlo. |
| Guild Wars 2 | RSS oficial y cobertura especializada por juego cuando aporte noticias adicionales; filtrar productos distintos y streams. |
| League of Legends / Wild Rift | Portales oficiales de actualizaciones de Riot, con identificación independiente y conectores validados. |
| Elder Scrolls | Portal de Bethesda y RSS especializado de ESO. No utilizar las rutas antiguas de RSS de ESO que fallaron en la investigación. |
| EverQuest | RSS especializados por juego, complementados con portales oficiales cuando se verifique su adaptación. Los feeds de Steam de 2019 no sirven como base de actualidad. |
| Minecraft | Portal oficial; conector validado y separación de ediciones/pruebas/Marketplace. |
| AoE II | RSS de Steam AoE II DE comprobado; el feed general de Age of Empires requiere filtro y su ventana de cinco entradas no garantiza cobertura del título. |
| Final Fantasy | Portal oficial de la saga y Lodestone con filtrado de mantenimiento/avisos. El flujo completo de XIV no sustituye la saga. |
| Cuphead | Newsroom público de Studio MDHR; el RSS está deshabilitado y REST respondió 401. No intentar autenticación; utilizar las páginas públicas y mantener claro el alcance. |
| Dream League Soccer | Ficha pública oficial Android `com.firsttouchgames.dls7` en Google Play: fecha y notas del desarrollador. Es seguimiento de actualizaciones Android con cobertura parcial de noticias, visible como tal. No usar datos de iOS, reseñas de usuarios o puntuaciones como novedades del juego. Complementar solo con fuentes verificadas. |
| Descubrimiento MMOs | Selección mínima de MassivelyOP y otras fuentes que demuestren aporte en PC/Android; excluir streams, códigos y listas genéricas. MMORPG.com solo después de resolver y probar su codificación XML. |
| Guild Wars 3 | Comunicados oficiales y RSS especializado ya comprobado; distinguir los hitos confirmados del contenido especulativo. |

La ampliación incluye los conectores necesarios para estos juegos, parte del enfoque de integración aprobado. El límite del primer prototipo de conectores no debe convertirse en promesa de cubrir todos estos portales con el adaptador actual: `siteAdapter` todavía busca enlaces dentro de `<article>` y no utiliza todos los campos de receta. Hay que comprobar cada formato y sus fechas antes de activarlo. Se permiten únicamente dominios enumerados para esta entrega, sin rastreador universal ni navegador automatizado obligatorio en el producto.

Las URLs de noticias individuales se deduplican con el modelo actual. Para una ficha de tienda que cambia en el mismo URL, el plan debe definir la identidad de la observación y evitar presentar cada consulta como novedad: se actualiza solo cuando cambian las notas/fecha verificadas, conservando las copias guardadas anteriores.

Una fuente válida puede llevar meses sin publicar sobre un juego. Eso no debe producir un error ni fingir una novedad al incorporarla. Se muestra la última información conocida y se mantienen las reglas de retención de treinta días; las guardadas no caducan. Si no hay publicaciones recientes, el seguimiento puede estar vacío con una explicación y su enlace oficial.

## Persistencia, actualización y compatibilidad

Se mantienen SQLite, Go, TypeScript y GTK/WebKit. Fuentes, reglas y seguimientos se actualizan de forma versionada y segura. Reutilizar categorías/fuentes ya existentes cuando correspondan, evitando duplicados por URL o nombre; respetar desactivaciones, reglas personalizadas, categorías eliminadas y cambios posteriores del usuario. Una falla no puede marcar la ampliación instalada a medias ni borrar datos.

Las relaciones entre artículos y seguimientos se guardan localmente o se derivan de forma equivalente antes de paginar: filtrar solo las primeras cien filas en el frontend no satisface el filtro por juego. Búsqueda y cursores deben distinguir categoría, seguimiento, vista MMO y términos de búsqueda.

La lectura sigue siendo híbrida y las instantáneas guardadas independientes. Conservar selección, foco, ancla de lista y cuerpo abierto durante actualización en segundo plano. No aparecen botones de actualización obligatorios.

Los feeds que solo entreguen `updated` requieren fecha visible de actualización y orden consistente; no convertirla en fecha de publicación ni colocar todo su historial como recién publicado. Para Google Play, conservar la precisión/origen de su fecha y no asegurar que la actualización ya está disponible para cada teléfono/región.

## Criterios de aceptación

1. Un perfil existente incorpora solo Juegos/MMOs, sin emulación ni proyectos de la comunidad y manteniendo el orden/prioridad de las categorías previas.
2. Juegos muestra la selección conjunta y filtra cualquiera de los once títulos/sagas sobre toda la caché, con búsqueda y paginación coherentes. Wild Rift no se mezcla automáticamente con LoL PC.
3. Cada juego tiene al menos una fuente comprobada de la cobertura declarada. DLS se identifica expresamente como seguimiento parcial de actualizaciones Android. Ausencia de noticias recientes se distingue de ausencia de fuentes o fallo técnico.
4. MMOs permite descubrir títulos para PC/Android y consultar sus seguimientos, incluido Guild Wars 3, con deduplicación en vistas conjuntas.
5. Activar/desactivar y editar seguimientos se conserva tras reinicio, reclasifica caché y deja intactas las guardadas. Una fuente compartida sigue funcionando para los otros seguimientos.
6. Fuentes indexadas con varias noticias, XML con codificación declarada, entradas Atom sin publicación y cambios de ficha Android tienen regresiones que verifican fechas e identidad.
7. Fuente o receta que falla no bloquea otras fuentes. Se comprueban respuestas reales antes de activar y se registran errores/cobertura sin inventar selectores.
8. Actualizar un perfil personalizado o repetir la actualización conserva sus decisiones; se prueban colisiones de nombres/URLs, fallos de transacción y copias guardadas.
9. Pasan `make check test desktop-build` y pruebas nuevas relevantes. Se intenta el recorrido gráfico y se distingue un bloqueo del entorno de una prueba aprobada. El usuario prueba el binario en GNOME como en las entregas anteriores.

## Fuera de esta entrega

Emulación y ports/romhacks; recomendaciones basadas en clics; resúmenes LLM; estadísticas en vivo, builds o calendario competitivo; sincronización en nube; iniciar sesión en redes sociales o tiendas; garantizar todos los anuncios de todos los juegos. Los restantes vacíos de Ecuador, fútbol y manga siguen pendientes en la etapa de cobertura general.

## Decisiones delegadas al implementador

Esquema y contratos concretos, almacenamiento de reglas y metadatos de fecha, selectores/lectura de datos estructurados por dominio, campos mínimos del editor y selección mínima de fuentes secundarias. Deben satisfacer los límites y recorridos anteriores. La aprobación de este documento permite pasar al plan de implementación; no declara las fuentes nuevas ya integradas.
