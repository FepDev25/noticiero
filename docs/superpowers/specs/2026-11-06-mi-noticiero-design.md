# Mi Noticiero: diseño de la primera versión

Estado: aprobado por el usuario el 6 de noviembre de 2026 como base del plan de implementación.

Revisión de planificación: un revisor independiente no encontró preguntas importantes pendientes antes de preparar un plan, respetando las decisiones expresamente delegadas al constructor. El usuario aprobó posteriormente el documento, incluidas las propuestas identificadas del asistente.

Fecha: 6 de noviembre de 2026.

## Intención

Aplicación personal de escritorio para informarse desde un solo lugar, sin depender del feed de X ni tener que preparar manualmente una lista de medios. El usuario vive en Ecuador y quiere priorizar actualidad nacional y mundial, además de recorrer sus intereses.

Se abre desde el lanzador de GNOME en Arch Linux. Debe resultar útil a cualquier hora: muestra lo almacenado y busca novedades automáticamente al abrirla o volver a ella. La mañana es un hábito de uso, no un horario de publicación.

## Decisiones expresas del usuario

- Aplicación de escritorio con Go para su equipo Arch Linux con GNOME.
- Prioridad de Ecuador: política, seguridad, economía y actualidad general; también mundo, política internacional y conflictos.
- Intereses adicionales: lanzamientos de LLMs, aplicaciones y funciones de agentes; fútbol, NBA y tenis; anime y manga.
- Español e inglés, sin necesidad de traducción automática.
- Categorías que pueda agregar y quitar.
- Catálogo inicial que ayude a descubrir fuentes.
- Fuentes mediante RSS/Atom, APIs puntuales y conectores de sitios relevantes.
- Actualización automática en segundo plano, sin un botón de actualizar como paso necesario.
- Lectura híbrida: artículo en la app cuando se pueda; navegador para el original o contenido que requiera suscripción.
- Guardar enlace, metadatos y texto cuando esté disponible, para leer después incluso sin conexión. No se necesitan carpetas o etiquetas propias en la primera versión.
- Distribución B del boceto: categorías, lista de noticias y lector al costado, por comodidad de navegación y rapidez de lectura.
- No quiere resúmenes de noticias generados por LLM. Una integración de LLM solo tendría sentido si resolviera otro problema concreto.

## Propuestas del asistente incluidas en la aprobación

Estas decisiones completaron el alcance y se aprobaron con este documento; se conserva su origen como propuestas del asistente:

1. Uso personal, datos locales, sin cuenta propia de la aplicación, servidor central ni sincronización entre dispositivos.
2. Primera versión sin costos recurrentes obligatorios y sin LLM. Las claves de APIs opcionales se configuran solo cuando sean necesarias; no habrá claves compartidas incrustadas en el binario.
3. Actualizar al iniciar, al recuperar foco si pasaron al menos dos minutos desde la consulta anterior, y cada diez minutos mientras la ventana permanezca abierta. Evitar trabajos concurrentes duplicados.
4. Al cerrar la última ventana, la aplicación termina. No hay proceso permanente ni notificaciones del sistema en esta versión. Al volver, consulta novedades; no recupera necesariamente todo lo publicado mientras estuvo cerrada.
5. Orden explícito: Ecuador, mundo y luego los demás temas; publicaciones recientes primero dentro de cada grupo. Sin clasificación secreta de importancia ni algoritmo basado en clics.
6. Guardadas sin fecha de caducidad; caché de noticias no guardadas con retención inicial de treinta días. Eliminar una categoría o desactivar una fuente no borra las guardadas.
7. Búsqueda local por título, fuente y extracto; no se presenta como buscador universal de Internet.

Los intervalos y la retención son valores iniciales propuestos, ajustables durante la planificación si las cuotas de las fuentes lo requieren.

## Objetivos y criterios de utilidad

- Entrar y encontrar noticias sin preparar fuentes desde cero ni iniciar una búsqueda manual.
- Recorrer varios temas manteniendo la lista de titulares y la lectura accesibles.
- Saber qué fuente publica cada artículo, cuándo se publicó y si se leerá dentro o fuera de la app.
- Volver a noticias guardadas sin que una fuente eliminada o una limpieza de caché las haga desaparecer.
- Ver novedades durante el día sin interrupciones, reordenamientos bruscos ni pérdida de posición.
- Incorporar nuevas fuentes sin cambiar el modelo central de noticias.

No se promete cobertura completa, tiempo real ni consenso editorial: la aplicación depende de lo que publiquen y entreguen las fuentes configuradas.

## Fuera de la primera versión

- Resúmenes, traducción y redacción de noticias mediante LLM.
- Agrupación semántica de distintas coberturas del mismo acontecimiento. Se eliminarán duplicados del mismo artículo, pero no se ocultarán medios distintos bajo una sola noticia.
- Marcadores deportivos en directo, estadísticas y calendarios de resultados.
- Seguimiento individual de cada episodio o capítulo de anime/manga.
- Notificaciones, demonio permanente, sincronización en la nube y aplicación móvil.
- Integración con la cuenta de X o importación automática de suscripciones de correo.
- Carpetas, etiquetas y anotaciones de guardadas.
- Garantía de descargar todos los artículos completos o importar sesiones de suscripción del navegador.

## Alternativas consideradas

### Obtención de noticias

1. Solo RSS/Atom: simple y con pocas dependencias, pero deja vacíos si un medio importante no proporciona un canal usable.
2. RSS/Atom + APIs puntuales + conectores de sitios: permite cubrir esos vacíos sin depender de un proveedor generalista. Es la alternativa elegida por el usuario.
3. Una API generalista como centro: facilita consultas amplias, pero introduce costos, cuotas, posibles retrasos y cobertura local por demostrar.

La investigación de proveedores y sus límites está en [el catálogo de fuentes](../../research/2026-11-06-fuentes-noticias.md). Las rutas identificadas como XML no se consideran feeds validados de extremo a extremo.

### Lectura

1. Solo enlaces: reduce complejidad, pero obliga a salir de la app en cada lectura.
2. Solo lectura interna: cómoda, pero no viable de forma uniforme entre fuentes.
3. Híbrida: elegida por el usuario para leer dentro cuando sea posible y visitar el medio en el navegador cuando haga falta.

### Organización de la interfaz

1. A, portada por temas: ofrece un panorama con más espacio por noticia.
2. B, lista y lector: elegida por el usuario porque facilita recorrer titulares y leer rápidamente sin cambiar de contexto.

Los bocetos son exploratorios, con contenido ficticio y guardados en memoria. La elección fija la organización, no un toolkit, unos colores definitivos ni todos los detalles de interacción.

## Interfaz y recorridos

### Estructura principal

Tres áreas con tamaños adaptables al ancho de una ventana de escritorio:

- Navegación: Portada, Guardadas y categorías configuradas.
- Lista: títulos, fuente, fecha y disponibilidad de lectura; agrupada por categoría en Portada.
- Lector: artículo seleccionado, atribución, estado del contenido y acciones de guardar/abrir el original.

La selección de una categoría filtra la lista. Portada reúne las categorías activas con las prioridades indicadas. Guardadas muestra también artículos de fuentes desactivadas y categorías eliminadas.

El constructor decide el ancho mínimo y el comportamiento por debajo de tres columnas cómodas. Debe permitir redimensionar la ventana y evitar texto ilegible o contenido inaccesible; una ventana estrecha puede alternar lista y lectura.

### Apertura y actualización

Si existe caché, se muestra sin esperar a la red. En una primera ejecución vacía, se presenta la estructura con un estado de carga y las fuentes iniciales se consultan automáticamente.

Las respuestas se incorporan por fuente, sin esperar a que termine la más lenta. La interfaz muestra discretamente si está buscando, cuándo consultó con éxito y si hay fallos parciales.

Las novedades se incorporan automáticamente, conservando el artículo seleccionado y la posición de lectura y de la lista. Puede aparecer un indicador de entradas nuevas, pero no se exige pulsarlo para obtenerlas. Los cambios de una noticia ya abierta no sustituyen su texto a mitad de lectura; su nueva versión se aplica al volver a abrirla.

Si no hay conexión, se puede navegar y leer lo que esté guardado localmente. Un fallo no vacía noticias existentes ni se presenta como ausencia de publicaciones.

### Lectura híbrida

Orden de obtención de contenido:

1. Texto disponible en el feed o API de la fuente.
2. Si falta el cuerpo, extracción de la página original únicamente cuando el conector de esa fuente haya sido validado para ello. Una petición puntual al seleccionar la noticia puede intentar obtenerlo sin bloquear la lista.
3. Si solo se dispone de un extracto, no hay extractor validado o la extracción falla, mostrarlo como extracto y ofrecer abrir el original.

Un estado de suscripción solo se afirma cuando hay evidencia de la fuente; un error de extracción no se etiqueta automáticamente como contenido premium.

El contenido interno se sanea para lectura: sin scripts, formularios, incrustaciones activas ni ejecución de instrucciones del artículo. Se conserva la atribución y el enlace al original. Las imágenes y demás recursos remotos no son requisito de la lectura sin conexión.

El original se abre con el navegador predeterminado del sistema, donde el usuario puede utilizar su sesión y suscripción del medio. La app no pide credenciales del portal ni presupone poder reutilizarlas internamente.

### Guardar para después

Guardar es una acción reversible que conserva título, fuente, enlace original, fechas, idioma, categorías y el texto ya obtenido. Si se intenta obtener texto y falla, guardar el enlace sigue funcionando.

Una guardada indica si contiene artículo, extracto o solo enlace; no promete lectura completa sin conexión si no existe una copia del cuerpo. Si el texto llega después mientras la noticia sigue guardada, puede añadirse a su copia local.

La copia guardada no se sobrescribe automáticamente por ediciones remotas. Quitar de Guardadas no elimina inmediatamente la noticia de la lista si sigue dentro de la caché normal.

### Personalización de categorías y fuentes

Categoría es una agrupación personal; fuente es un sitio, canal o API que aporta noticias. Una fuente puede servir a varias categorías y una noticia puede aparecer en más de una sin duplicar su almacenamiento.

El catálogo inicial propone fuentes por tema, muestra qué integra realmente y permite activarlas o desactivarlas. Agregar una categoría permite elegir fuentes del catálogo o pegar la URL de un sitio/feed; cuando se pega un sitio, se intenta descubrir un feed declarado. Los filtros por palabras en título/extracto permiten delimitar temas dentro de una fuente amplia.

Crear una categoría no implica descubrir automáticamente nuevos medios en todo Internet. Si no tiene fuentes asignadas, se explica cómo añadirlas. Un sitio sin feed o conector compatible se identifica como pendiente o no compatible; no se simula una integración.

Eliminar una categoría requiere una acción explícita y conserva sus noticias guardadas. Se ofrece recuperación sencilla o confirmación breve según el patrón que el constructor elija. Las fuentes siguen existiendo si se usan en otras categorías.

## Selección de fuentes y descubrimiento

El catálogo investigado es una lista de candidatos, no un conjunto ya integrado. Antes de fijar las fuentes predeterminadas hay que probar entradas, fechas, actividad reciente, duplicados, disponibilidad de texto y condiciones aplicables al uso previsto.

Prioridades de validación:

- Ecuador: El Universo y El Comercio como generalistas candidatos; Plan V y Ecuador Chequea como complementos. Investigar Primicias y Ecuavisa por su utilidad editorial, sin aceptar como feed una ruta que redirige a HTML.
- Mundo: BBC, DW, Al Jazeera y Guardian; Bellingcat y ReliefWeb como complementos opcionales.
- IA: fuentes oficiales de anuncios, Hugging Face y publicaciones de versiones de herramientas.
- Deportes: fútbol ecuatoriano, cobertura de NBA y tenis.
- Anime/manga: resolver acceso y canales de Crunchyroll News y Anime News Network; VIZ como candidato de anuncios editoriales.

GK queda en revisión de actividad por su anuncio de pausa. Ninguna API generalista con doce o veinticuatro horas de retraso será el soporte principal de noticias recientes.

Antes de dar por lista la primera versión debe existir una selección validada que cubra los temas iniciales. No se exige incluir todos los medios investigados. Deben funcionar la lectura interna con artículos reales de al menos una fuente y la apertura externa con otra. Si la investigación técnica revela que un tema no puede cubrirse de forma razonable dentro del alcance, hay que presentar el vacío antes de considerarlo terminado.

## Diseño técnico conceptual

El núcleo de adquisición, normalización y persistencia se implementa en Go. La interfaz será una ventana de escritorio instalada localmente, no un servicio que obligue al usuario a abrir una URL.

Propuesta de almacenamiento: SQLite en los directorios de datos del usuario según XDG. El constructor valida driver, migraciones, ubicación de configuración y modo de empaquetado durante la planificación. Los datos del usuario no se escriben en el directorio de instalación.

Componentes conceptuales:

- Catálogo y configuración de fuentes/categorías.
- Planificador de actualizaciones y control de concurrencia, cancelación, tiempos de espera y reintentos.
- Adaptadores RSS/Atom, APIs concretas y sitios específicos.
- Normalización de artículo, deduplicación y asociación a categorías.
- Persistencia de caché y guardadas.
- Servicio de contenido legible y apertura externa.
- Interfaz que consume estado local y recibe cambios incrementales.

Entidades mínimas: fuente, categoría, asociación fuente-categoría con filtros, artículo, asociación artículo-categoría, copia guardada y estado de consulta de la fuente.

La identidad de un artículo utiliza primero un identificador de fuente estable cuando exista y una URL normalizada como apoyo. Las reglas de normalización no eliminan parámetros que identifiquen contenido diferente. Un cambio de texto o título no debe crear automáticamente otra noticia. Artículos de diferentes medios permanecen separados en esta versión.

La fecha de publicación, la de modificación, la primera detección y la última consulta exitosa son campos distintos. Se almacenan instantes consistentes y se muestran en la zona local del usuario. Si la fecha original no está disponible, se presenta la de detección con su etiqueta correcta.

Cada fuente tiene capacidades y estado propios: formato, necesidad de clave, entrega de cuerpo/extracto, política de consulta, error reciente y actividad conocida. Una descarga válida sin publicaciones nuevas y un feed abandonado no se presentan como el mismo fenómeno editorial.

Utilizar consultas condicionales cuando la fuente las soporte y respetar sus cuotas. El fallo de un conector se aísla del resto. Los errores deben ser entendibles y el diagnóstico técnico quedar en registros locales sin exponer claves.

## Decisiones que quedan al constructor

- Toolkit de interfaz y sus bindings, después de comparar opciones actuales para Go, Arch, GNOME y Wayland y probar una ventana con lista, lector y apertura externa en el entorno objetivo. El boceto HTML no elige una tecnología web para el producto.
- Bibliotecas de feeds, extracción y sanitización, driver SQLite y formatos internos.
- Estrategia de paginación/virtualización, índices y límites de concurrencia y tamaño de descarga.
- Fuentes predeterminadas concretas tras la validación, sin cambiar las prioridades editoriales ni añadir costos obligatorios.
- Detalles de accesibilidad, atajos, tamaños de paneles y tema que respeten las convenciones de escritorio y permitan navegación por teclado.
- Empaquetado local con ejecutable y archivo `.desktop`, ícono y dependencias documentadas. No exige publicar en AUR ni una tienda.

Estas decisiones deben documentarse en el plan junto con la evidencia de compatibilidad; no necesitan convertirse en nuevas preferencias del usuario salvo que cambien el alcance, añadan costos o impongan una limitación material.

## Riesgos y respuesta prevista

- Cambios de HTML o bloqueo de un portal: usar otro canal o conector; conservar lista y enlace original.
- Feed válido pero desactualizado: registrar actividad editorial aparte del éxito técnico y revisar el catálogo.
- Cobertura insuficiente de Ecuador: priorizar su validación antes de perfeccionar temas secundarios.
- Retención corta del feed: explicar el límite y recuperar lo disponible al abrir; no prometer un archivo completo sin servicio de ingestión permanente.
- Dependencias de interfaz en Arch/Wayland: validarlas antes de comprometerse con un toolkit.
- Fragmentos presentados como artículos: indicar siempre el alcance del contenido almacenado.
- Copias guardadas y cambios de fuente: conservar la instantánea y su procedencia, sin reemplazo silencioso.

## Escenarios de aceptación

1. Desde el lanzador GNOME se abre una ventana con navegación, lista y lector; con caché existente se muestran noticias sin esperar a la red.
2. En una primera apertura sin datos, se consultan automáticamente las fuentes configuradas; los resultados llegan progresivamente.
3. Tras abrir por la mañana y volver por la tarde, se buscan novedades automáticamente y se agregan las disponibles sin perder la selección y posición actuales.
4. Una fuente lenta o fallida no congela la interfaz ni impide actualizar las demás.
5. Ecuador y mundo aparecen antes de los demás grupos en Portada; una categoría propia muestra únicamente las noticias que le correspondan.
6. Seleccionar una noticia con cuerpo permite leerla dentro; una sin cuerpo muestra extracto/enlace y permite abrir el original en el navegador predeterminado.
7. Guardar un artículo con cuerpo y reiniciar sin conexión conserva su lectura; guardar solo un enlace indica correctamente esa limitación.
8. Eliminar una categoría, desactivar una fuente o limpiar caché no borra guardadas.
9. Consultar de nuevo el mismo artículo no duplica su entrada, aunque cambie su título o aparezca en varias categorías.
10. Agregar y quitar categorías, activar/desactivar fuentes y buscar dentro de una sección funcionan sin editar archivos manualmente.
11. La interfaz se puede recorrer por teclado, tiene foco visible y permite redimensionar sin volver inaccesibles los controles.
12. La instalación local deja una entrada en el lanzador y conserva los datos entre aperturas; no requiere una cuenta de Mi Noticiero ni un servicio pago para sus funciones básicas.

## Próximo paso

Preparar el plan de implementación empezando por validación técnica de fuentes y toolkit, antes de desarrollar el producto. Véase [el plan](../plans/2026-11-06-mi-noticiero-implementation.md).
