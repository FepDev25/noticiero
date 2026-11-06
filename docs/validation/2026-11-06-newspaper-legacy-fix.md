# Corrección del periódico en instalaciones existentes

## Incidente y causas

En el perfil real, las fuentes originales conservaban `verified=false`, mientras que las fuentes agregadas después (juegos y subsecciones) tenían `true`. El periódico descartaba las primeras antes de examinar sus artículos. Esto explica que Minecraft funcionase y El Comercio/BBC no, aunque sus noticias estuviesen disponibles. La prueba inicial del periódico usaba fuentes nuevas marcadas como verificadas y no cubría esta diferencia de actualización.

La marca controla la habilitación de conectores específicos de tipo `site`; los adaptadores RSS no la requieren. El periódico aplica ahora esa misma distinción. Se mantienen la validación del contenido, la lista de portales HTML admitidos y el bloqueo de conectores `site` sin verificar. No se reescriben marcas, fuentes ni preferencias del usuario.

Además, el RSS de Crunchyroll entregaba cuerpos completos en texto plano, sin `<p>`. La comprobación de párrafos HTML los excluía. Ahora un cuerpo que la fuente declara completo puede conservarse como texto plano suficientemente extenso y se envuelve en un párrafo saneado para leerlo. Un extracto largo sigue sin ser admitido como artículo completo; el cambio no genera texto ni inventa divisiones editoriales.

## Comprobación sobre el perfil existente

Se copiaron el archivo SQLite y su WAL a `/tmp/mi-noticiero-newspaper-debug` durante un intervalo estable de escritura. La base original no se abrió para escritura ni se modificó. Las pruebas de creación se ejecutaron solo en la copia.

Se descargó una página actual de El Comercio, BBC Mundo y Guardian: las tres respondieron HTTP 200. Esas capturas se proporcionaron al servicio Go mediante un transporte controlado; no se consultaron credenciales ni se usó Google Translation. Las demás peticiones de la prueba devolvían indisponibilidad, permitiendo comprobar también el uso del cuerpo RSS almacenado.

| Fuente del perfil antiguo | Marca existente | Artículos en prueba acotada | Vía |
| --- | --- | --- | --- |
| El Comercio | false | 3 | RSS |
| BBC Mundo | false | 1 | HTML BBC |
| Guardian World | false | 1 | HTML Guardian |
| Plan V | false | 3 | RSS |
| Crunchyroll | false | 3 | RSS en texto plano |
| Ecuador Chequea | false | 3 | RSS almacenado |

BBC y Guardian disponían de una sola página HTML capturada cada uno para esta comprobación. Los números no representan un límite de cobertura de esos portales. Las imágenes no se descargaron en esta prueba, enfocada en selección y texto.

Las regresiones de feeds antiguos con cuerpo RSS y de BBC sin marca de conector se observaron fallar antes de la corrección y pasar después. También se comprobó el rechazo del conector `site` sin verificar. La prueba de RSS plano falló inicialmente y pasó conservando exactamente el texto, su escapado y el rechazo de extractos.

## Aviso de fuente al iniciar

La captura del estado del usuario identificó `ecuadorchequea` con `http_429`: el portal impuso un límite temporal. Su última consulta correcta estaba registrada y la app conservaba noticias anteriores. El scheduler ya programa reintentos y respeta `Retry-After`; no se desactivó el medio ni se forzaron consultas para eludir el límite.

La cabecera muestra ahora el nombre de la fuente afectada y «límite temporal (429)» cuando corresponde. El detalle del aviso incluye la explicación y el siguiente intento programado. Una regresión de estado comprueba el nombre, el límite, el recuento múltiple y la exclusión de fuentes desactivadas.

## Resultado de la entrega

`make check test desktop-build` pasó con Go fmt/vet, detector de carreras, TypeScript, 18 pruebas de estado/composición e instalador en staging. El nuevo binario pasó el self-check con un perfil aislado. No se modificó la instalación personal ni se afirma validación gráfica nueva; hay que cerrar la app, instalar el binario actualizado y abrirla otra vez.
