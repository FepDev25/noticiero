# Periódico retro — diseño aprobado

El usuario aprobó la maqueta `periodico-retro-v1.html` y el flujo descrito en la conversación, y pidió su integración directa en esta sesión.

## Experiencia

«Leer periódico» abre un modal amplio dentro de Mi Noticiero. Se eligen categorías y/o fuentes; la selección combina ambos conjuntos. La portada utiliza papel marfil, tinta oscura, cabecera clásica, columnas, jerarquía editorial y fotos en tinta o color. Pulsar una noticia abre su texto dentro del modal. Hay regreso, tamaño de texto, traducción bajo demanda y acceso al original. La vista normal de noticias permanece disponible al cerrar.

La edición tiene orden y contenido fijos. La composición es automática y adaptable a la ventana: una principal con imagen cuando exista, secundarias y páginas adicionales. Ecuador conserva prioridad. No se apiñan todas las noticias en una portada. La selección se deduplica por artículo; los artículos sin imagen siguen teniendo una composición válida.

## Ingesta y conservación

Solo se incluyen textos completos según las vías verificables del piloto: RSS que suministra cuerpo completo y adaptadores HTML por portal. No se convierte cualquier extracto en artículo completo. Se excluyen directos, páginas restringidas y extracciones sin cuerpo editorial suficiente. Se explica cuántos candidatos no entraron sin impedir leer los aptos. El primer soporte HTML es El Comercio Ecuador, BBC Mundo y Guardian; otros sitios pueden entrar mediante un cuerpo RSS suficiente. No se usan LLMs para redactar ni resumir.

Las imágenes se descargan desde Go con límites, se validan y guardan localmente; la interfaz no contacta a servidores de noticias. Se conservan procedencia, créditos disponibles y enlace. La ausencia de crédito no se completa inventándolo. Los textos se sanitizan con el lector existente; las fotos se sirven como datos raster validados, fuera del HTML del portal.

Cada edición almacena las revisiones originales, metadatos, orden e imágenes en SQLite, independientes del caché de 30 días. Conservarla permite recuperarla tras reiniciar; las ediciones recientes no conservadas tienen retención acotada. Se pueden quitar ediciones del archivo explícitamente. La traducción utiliza exactamente el texto congelado de la edición, con la caché y límite existentes.

## Decisiones de implementación

- 12 artículos por defecto; opciones hasta 24, máximo nativo 36; 6 artículos por página editorial. Son límites iniciales ajustables.
- Creación en segundo plano, cancelable, con presupuesto global de 50 s y tres descargas concurrentes como máximo.
- La selección procede del caché ya actualizado automáticamente por la app. No se agrega un botón de refrescar noticias.
- Ediciones recientes: tres sin conservar; las conservadas no se eliminan automáticamente. Fotografías compartidas por hash y eliminadas cuando ninguna edición las referencia.
- Alternativa considerada: capturar páginas completas en un navegador. Se descarta para esta versión: los adaptadores del piloto funcionan sin ejecutar el sitio y permiten mantener la sanitización existente.
- Se mantiene el host GTK/WebKit y el frontend TypeScript/CSS, sin servidor web de producción ni nueva dependencia de extracción genérica.

## Validación

Persistencia y eliminación, selección combinada y deduplicación, HTML incompleto/restringido/directos, descarga segura y límites de imagen, creación cancelada, cuerpo sin foto, más de una página, reapertura sin red, traducción de revisión congelada, navegación por teclado y cierre del modal, más regresiones existentes.
