# Traducción al español con Google

Estado: implementado y verificado; aceptación gráfica pendiente en GNOME.

Usuario eligió Google Cloud, autorizó integración directa y proporcionó .env local con key=...; no mostrar ni versionar ese valor. API Basic v2, NMT estándar, clave por cabecera x-goog-api-key. Sin gcloud/ADC ni servicios nuevos. Traducción únicamente bajo demanda: título, extracto y cuerpo disponible; nunca suplir texto premium ausente. Volver al original sin mutar artículo ni snapshot. Etiqueta explícita de traducción automática de Google.

Backend: resolver clave de variable GOOGLE_TRANSLATE_API_KEY, .env local/configuración privada y credenciales opcionales. Instalación copia únicamente la clave de .env al directorio privado XDG para funcionar desde GNOME. Permisos0600, sin clave en binario, URL, logs, errores ni bootstrap. Configuración de pruebas nunca toma la clave real por accidente.

HTTP con tiempo acotado y sin redirecciones; fragmentos HTML equilibrados conservan enlaces/párrafos y Unicode, lotes <=20k caracteres y <=128 fragmentos; sanitizar salida. Máximo100k caracteres por noticia. Caché persistente identificada por contenido original/proveedor/destino; guardadas y artículos actualizados quedan separados por hash. Usar caché sin red ni clave cuando exista. Reservar consumo antes de enviar, en SQLite, límite local500k caracteres por mes UTC, contando intentos de forma conservadora. Este límite no representa el crédito restante real de Google ni el consumo de otros clientes del proyecto.

UI: traducir/volver al original, estado ocupado, errores mantienen lector; selección/generación evita aplicar respuestas tardías a otra noticia. Personalizar muestra clave configurada/origen sin valor y uso mensual. Campo privado opcional si no hay clave de entorno. No traducción automática del feed ni llamadas periódicas.

Aceptación: clave/env/permisos; caché/reinicio/concurrencia/cuota; fragmentación de noticias largas, errores HTTP sin secretos, sanitize; original y saved sin mutación; cambios rápidos de noticia; pruebas completas, sonda real pequeña autorizada con .env sin imprimir secretos (si transporte lo permite), revisión independiente y binario. No instalar en perfil personal ni cambiar recursos/billing en Cloud.
