# Traducción al español: alternativas por acordar

Estado: usuario eligió Google y autorizó la integración con su .env; implementada bajo demanda. El resto se conserva como comparación histórica. Consulta de documentación oficial: 6 de noviembre de 2026.

| Vía | Condiciones observadas | Encaje |
| --- | --- | --- |
| Google Cloud Translation Basic, NMT estándar | Primeros 500.000 caracteres al mes cubiertos por un crédito mensual de USD10; después USD20/millón de caracteres en pago por uso, sin descuentos por compromiso. Requiere proyecto, API y facturación habilitada. La detección incluida en la traducción no agrega una tarifa separada. | Propuesta inicial: cuota recurrente y traducción integrada por HTTP desde Go. No usar endpoints no oficiales del sitio gratuito Google Translate. |
| DeepL API | La documentación actual dice que API Free y API Pro ya no admiten nuevas altas; API Developer ofrece 1.000.000 de caracteres totales que no se restablecen. API Growth es de pago. El antiguo límite mensual gratuito de 500.000 sigue descrito para suscripciones previas, no debe prometerse como oferta nueva. | Alternativa para probar su traducción de noticias; comparar con textos reales antes de afirmar superioridad de calidad. |
| LibreTranslate local | Software autoalojable; modelos de traducción en el PC, sin facturar cada carácter a un proveedor. Requiere instalar/descargar modelos y mantener un proceso local (Python o contenedor). El servicio público libretranslate.com no es una API ilimitada gratuita. | Adecuado si se prioriza traducción local; probar velocidad, memoria y calidad en el equipo antes de elegir. |

Decisión posterior del usuario: Google Cloud Translation Basic, con clave local .env. A modo de escala, 500.000 caracteres equivalen aproximadamente a 80 artículos de 6.000 caracteres; la longitud y el HTML enviado cambian el consumo real. La comparación de alternativas se conserva como contexto histórico.

Comportamiento incorporado al elegir Google: botón Traducir al español, conservar original y volver a él, guardar traducción en caché por contenido/idioma/proveedor, traducir título/introducción/cuerpo disponibles, mantener párrafos y enlaces y mostrar errores sin cerrar la lectura. La cuota debe controlarse y las claves quedarse en el backend/configuración privada. Los proveedores en nube reciben el texto solicitado; la opción local lo mantiene en el PC.

Una API no recupera por sí misma texto que no está disponible. Si solo tenemos extracto/enlace, solo se puede traducir ese contenido; no promete leer completo un portal premium. La integración elegida se describe en [validación](../validation/2026-11-06-translation.md).

Fuentes oficiales:

- Google precios: https://cloud.google.com/products/translate/pricing
- Google requisitos/facturación: https://docs.cloud.google.com/translate/docs/setup
- DeepL planes vigentes/anteriores: https://support.deepl.com/hc/en-us/articles/360021200939-DeepL-API-plans
- LibreTranslate: https://docs.libretranslate.com/ y https://docs.libretranslate.com/guides/installation/
