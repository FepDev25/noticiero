# Traducción al español — verificación

Google Cloud Translation Basic v2, modelo NMT estándar, elegido por el usuario. Clave aportada mediante .env local key=..., sin mostrar su valor. Se ignoró .env en Git y se restringieron sus permisos. No se usó gcloud ni se modificaron proyecto/facturación/cuotas en Google.

## Flujo

En el lector: Traducir al español → resultado identificado como traducción automática → Ver original. Se conserva la noticia y el snapshot, incluidos URL/fechas/metadatos. Solo se traduce título, extracto y cuerpo disponibles; sin extraer contenido premium ausente. Si la revisión cambió desde que se abrió, se pide volver a abrirla para evitar traducir otro texto.

Las respuestas tardías se descartan si cambió el lector. Caché persistente por contenido/URL/proveedor/destino; se reutiliza sin clave/red cuando el lector original esté disponible. Máximo1000 entradas de caché; los snapshots originales no dependen de ella. Batches <=20k caracteres/128 fragmentos, fragmentos HTML equilibrados <=5k, máximo100k caracteres por noticia. Se sanea la salida antes de mostrarla.

## Clave e instalación

Backend solamente: cabecera x-goog-api-key, nunca query-string, bootstrap o frontend. Orden: variable GOOGLE_TRANSLATE_API_KEY; .env del directorio de trabajo; translation.env privado del directorio XDG; credencial privada opcional guardada desde la app. Se admite key=... o GOOGLE_TRANSLATE_API_KEY=... en los archivos, sin ejecutar variables/comandos.

make install-user copia únicamente la clave de .env a $XDG_CONFIG_HOME/mi-noticiero/translation.env (por defecto ~/.config/mi-noticiero/translation.env), permisos0600. Así GNOME no depende del directorio de trabajo del proyecto. La clave no se incorpora al ejecutable. Cambiar .env y reinstalar actualiza esa copia. La desinstalación conserva configuración y datos. Personalizar muestra el origen, no el valor. Si el origen es un archivo/variable, el formulario alternativo se oculta para evitar guardar una clave que no tendría prioridad.

## Consumo

Límite local fijo de 500.000 caracteres por mes UTC. Reserva transaccional antes de enviar: incluye intentos fallidos/partes no completadas de forma conservadora, evita duplicar llamadas simultáneas del mismo proceso y sobrepasar el contador local entre procesos. No mide el saldo del crédito gratuito de Google ni consumo de otros clientes de mineria. No garantiza factura cero. La caché no suma consumo nuevo. No hay traducción automática de feeds.

## Evidencia

- make check test desktop-build: PASS; Go con detector de carreras,14 pruebas de estado frontend, instalador privado aislado.
- Backend: header/modelo/formato, caché concurrente y sin clave, diferencia de revisiones, texto original/snapshot intactos, HTML saneado, errores sin cuerpo ni clave, fragmentos Unicode equilibrados, cuota persistente y reinicio/mes siguiente.
- Primera prueba real pequeña con la clave del usuario (13 caracteres): HTTP200, Hello, world! → ¡Hola Mundo!, idioma detectado en. Se descargó con curl, sin clave en argumentos/URL/salida; se borró la cabecera temporal privada. Las llamadas Go se comprobaron con transporte HTTP de memoria por restricciones de sockets/red del entorno.
- Comprobación de privacidad: clave ausente de159 archivos versionables y ejecutable; .env está ignorado. Self-check aislado mantiene10 categorías/42 fuentes/12 seguimientos.
- Browser sin navegadores conectados; Chromium bloqueado por setsockopt/SIGTRAP. El recorrido gráfico incluye traducir/volver al original y cambio de noticia con respuesta pendiente, pero no se declara aprobado aquí.

## Revisión independiente

El revisor independiente encontró un problema importante: concatenar fragmentos podía duplicar contenedores de tablas, listas numeradas y párrafos largos. Se corrigió en una sola pasada: identificadores internos de ascendencia, reconstrucción de contenedores y verificación de que Google conserva los identificadores antes de aceptar su respuesta. Los marcadores se retiran antes de sanear/guardar/mostrar el cuerpo. La revisión de caché cambió para no reutilizar resultados del formato anterior.

`TestIdentityTranslationPreservesContainersAcrossChunks` reprodujo los tres casos RED→GREEN. La suite completa con carreras volvió a pasar tras la corrección. Una segunda llamada real pequeña con HTML confirmó HTTP200 y conservación de ambos marcadores, sin mostrar la clave. No hubo segunda revisión ni observaciones menores aplazadas.

Lo que el revisor no acreditó se mantiene explícito: facturación/configuración global del proyecto (el contador local no garantiza coste cero), calidad lingüística del proveedor (traducción automática identificada y original disponible), y apariencia/interacción nativa sin prueba gráfica aprobada (pueden quedar detalles visuales/de foco).

El ejecutable final pasó la comprobación de privacidad y la migración de una copia del perfil real (DB+WAL, validada antes y después):10 categorías/42 fuentes/48 asignaciones/12 seguimientos conservados, sin guardadas en esa copia. Integridad y claves foráneas OK. No se escribió en el perfil original; la copia se utilizó porque la conexión de backup de solo lectura no estaba disponible en el entorno.
