# Piloto de ingesta para el periódico retro

Fecha: 6 de noviembre de 2026. Investigación aislada; no modifica la aplicación instalada.

## Acuerdo y muestra

Combinar RSS/API y HTML, admitir por ahora artículos completos, incluir fotografías y conservar cada edición sin cambios durante la lectura. Una edición nueva será otra edición, sin sustituir lo que el usuario está leyendo.

Se capturaron las primeras diez URL distintas de cada feed, en su orden original y sin reemplazar fallos por artículos más fáciles:

- [El Comercio, Ecuador](https://www.elcomercio.com/feed/).
- [BBC Mundo](https://feeds.bbci.co.uk/mundo/rss.xml).
- [Chelsea en The Guardian](https://www.theguardian.com/football/chelsea/rss). Esta es cobertura periodística del equipo, no el sitio oficial de Chelsea FC.

Las páginas se descargaron entre 20:34 y 20:35 UTC (15:34–15:35 en Ecuador). Las treinta respondieron HTTP 200 sin autenticación ni ejecución de JavaScript. Se comparó el RSS con el HTML capturado; un HTTP 200 o un texto largo por sí solos no se consideraron prueba de integridad.

## Resultado

| Fuente | Candidatos con texto editorial recuperado | Vía seleccionada | Imágenes verificadas |
| --- | --- | --- | --- |
| El Comercio | 10/10 | Contenido del RSS | 10/10; ancho 966–2560 px |
| BBC Mundo | 9/10 | HTML; tres necesitan reglas específicas | 10/10; ancho 800 px |
| Chelsea / Guardian | 9/10 | HTML; uno necesita reglas específicas | 10/10; ancho 930 px |
| Total | **28/30** | RSS + extracción HTML | **30/30** |

Las dos exclusiones son `bbc-01` y `chelsea-05`: seguimientos cronológicos en directo, aunque el segundo ya terminó. Se excluyen del primer formato de artículo estático; no son errores de descarga. Sus imágenes no aumentan el total de candidatos: quedan 28 artículos estáticos con imagen.

La combinación de RSS y extractor genérico da 24 candidatos estáticos con cobertura completa de los bloques auditados. Las reglas específicas recuperan los cuatro restantes. No basta con instalar un extractor y tratar cualquier salida como artículo completo.

### Integridad del texto

Se usó [Go Readability v2.1.3](https://pkg.go.dev/codeberg.org/readeck/go-readability/v2), sucesor mantenido del [repositorio archivado go-shiori/go-readability](https://github.com/go-shiori/go-readability). Se ejecutó en un módulo independiente; no se añadieron dependencias al módulo de la aplicación.

Referencia: párrafos, títulos y listas del contenedor editorial del HTML estático, de al menos 30 caracteres; se deduplicaron bloques y se excluyeron promociones identificadas de newsletter, redes y enlaces relacionados. Se normalizaron Unicode, mayúsculas, espacios y puntuación para comparar, evitando falsos fallos por iniciales separadas en etiquetas. Esto comprueba presencia del texto de esos bloques; no certifica formato, orden, bloques cortos, tablas, multimedia ni contenido que el servidor no entregó.

Los 28 candidatos recuperan 812/812 bloques de referencia: 176 de El Comercio, 458 de BBC y 178 de Guardian. El primer y último bloque de cada candidato están presentes. Las omisiones observadas antes de aplicar reglas específicas fueron:

- El Comercio: en `comercio-01`, el extractor HTML pierde un bloque que sí conserva el RSS. Se prioriza el RSS en los diez casos.
- BBC: `bbc-02`, `bbc-06` y `bbc-10` pierden un párrafo editorial cada uno con el extractor genérico. Seleccionar los párrafos editoriales y encabezados del cuerpo lo recupera.
- Guardian: `chelsea-09` pierde un subtítulo con el extractor genérico. Seleccionar el cuerpo editorial y retirar módulos comerciales conserva el subtítulo.

**“Completo” aquí significa cobertura de la referencia estática auditada en esta captura.** No demuestra acceso a contenido oculto, restringido o cargado posteriormente, ni garantiza que los selectores sigan funcionando cuando cambie un portal. El propio adaptador participa en la definición de la referencia; antes de producción hacen falta comprobaciones visuales y ejemplos de regresión independientes para no compartir puntos ciegos.

### Fotografías

Las treinta descargas respondieron 200 y se verificaron decodificación, dimensiones, formato y hash. Hay JPEG, PNG y WebP. Una hoja de contacto permitió revisar las treinta: son fotos o composiciones editoriales, sin placeholders ni logos usados como sustitutos.

Se eligió la imagen principal del artículo en BBC y Guardian; en El Comercio se usó la imagen de metadatos. No se promete conservar todas las imágenes interiores. Los anchos sirven para el piloto en pantalla; no equivalen a calidad de impresión a página completa.

- BBC: créditos localizados en 10/10; pie de foto en 9/10.
- Guardian: créditos y pies localizados en 10/10.
- El Comercio: no se localizó pie ni crédito individual en los campos examinados. Debe quedar marcado como pendiente, sin inventar autoría. El enlace y la atribución al medio se conservan. Encontrar una imagen públicamente accesible no determina sus condiciones de reutilización.

## APIs y decisión técnica

No se necesitó una API para lograr estos resultados. La [API de Guardian](https://open-platform.theguardian.com/access/) sigue siendo una alternativa para contenido estructurado, pero no se probó sin su propia credencial. La [sindicación de BBC](https://information-syndication.api.bbc.com/) requiere una relación de acceso; no se asume como API pública disponible para esta app. La clave de Google Translation no se utilizó en el piloto.

La vía propuesta para la primera edición es **RSS completo cuando exista y HTML con reglas por portal cuando haga falta**. Un extractor genérico sirve como respaldo, acompañado de validación. No se incorpora contenido restringido ni se recurre a un navegador automatizado para esta muestra.

El feed de Chelsea también contiene panoramas de la Premier y guías de televisión. Eso es un problema de selección editorial, separado de poder extraer el texto: la edición debe priorizar artículos realmente centrados en Chelsea.

## Cómo conservar la edición

El piloto genera un digest de los 28 pares texto/imagen seleccionados, registrado en el JSON de validación. Es una identificación reproducible de candidatos, no una edición persistida en la app.

Para implementarlo se propone guardar un manifiesto inmutable con artículos en orden, revisión del texto, fotos locales, pies, créditos, URL y fecha de captura. La actualización de noticias alimentará la siguiente edición. Una edición conservada debe seguir disponible al reiniciar la app; la traducción debe asociarse a la revisión original que se incluyó en ella.

## Evidencia y reproducción

- [Mediciones por artículo](../validation/retro-pilot-2026-11-06.json): URL, método, bloques, dimensiones y hashes. No contiene cuerpos completos ni fotografías.
- [Herramientas aisladas del piloto](retro-pilot/README.md): extractor Go y auditoría Python, etiquetados como prototipo desechable.
- Capturas, cuerpos e imágenes temporales: `/tmp/mi-noticiero-retro-pilot`, fuera de Git. Los feeds capturados están en `/tmp/mi-noticiero-retro-{comercio,bbc,chelsea}.xml`. No son almacenamiento permanente y el sistema puede eliminarlos.

El siguiente paso es diseñar el modo periódico sobre estos resultados: selección de fuentes/temas, composición de la edición, lectura de artículos y conservación. Después vendrá su plan de implementación. La muestra respalda su viabilidad técnica; no convierte automáticamente a todos los futuros artículos de estos medios en candidatos completos.
