# Validación en vivo de fuentes — 6 de noviembre de 2026

Resultado después de las correcciones: **19 de 19 fuentes activas con HTTP 200, contenido interpretable y actividad reciente**. Diecisiete entregan publicaciones de los últimos siete días; las dos de GitHub entregan actualizaciones recientes, sin fecha de publicación. Los dos candidatos opcionales desactivados no forman parte de esta cifra.

## Método y límites

- Descargas reales con `curl`, siguiendo redirecciones, entre aproximadamente 10:53 y 10:54 de Ecuador. Respuestas conservadas temporalmente en `/tmp/mi-noticiero-live-audit`.
- Las respuestas se procesaron con **el mismo adaptador RSS/Atom y `sources.Probe` de la aplicación**, mediante un transporte HTTP de reproducción. No se sustituyó el parser de producción por un parser de diagnóstico.
- Go sigue sin resolver dominios desde el sandbox. La prueba directa de `cmd/sourcecheck` falló por esa restricción; no se atribuyen esos fallos a los portales. La copia local de la DB del usuario corroboró consultas exitosas de 18 fuentes a las 10:39; Política de El Universo registraba `invalid_feed`. No se escribió en el perfil del usuario.
- El [informe JSON](sources-live-2026-11-06.json) registra URL, hora de descarga, HTTP, huella SHA-256 de la respuesta, entradas consumidas, fechas y disponibilidad de cuerpo. La fecha `checkedAt` corresponde al procesamiento; `retrievedAt`, a la descarga.
- «Reciente» significa siete días para esta auditoría; no impone una cadencia común a un diario, un blog técnico y un feed de versiones. No garantiza cobertura temática ni actualidad de cada entrada.
- Presencia de cuerpo significa que el feed entrega un campo de contenido; **no demuestra que contenga todo el artículo**. El límite de consumo es 300 entradas por respuesta.

## Matriz actual

Horas en Ecuador (UTC−05:00). Las cantidades describen la respuesta descargada, antes de deduplicación o retención local.

| Fuente | Entradas consumidas / en respuesta | Con cuerpo | Publicadas en 7 días | Fecha más reciente |
| --- | ---: | ---: | ---: | --- |
| El Universo · Ecuador | 43 / 43 | 42 | 43 | 06/11 10:36 |
| El Universo · Política | 64 / 64 | 64 | 64 | 06/11 10:41 |
| El Comercio | 20 / 20 | 20 | 20 | 06/11 10:52 |
| Plan V | 10 / 10 | 10 | 9 | 06/11 08:42 |
| Ecuador Chequea | 10 / 10 | 10 | 10 | 05/11 17:11 |
| BBC Mundo | 34 / 34 | 0 | 30 | 06/11 10:28 |
| DW · Español | 21 / 21 | 0 | 21 | 06/11 09:40 |
| Al Jazeera | 25 / 25 | 0 | 25 | 06/11 10:48 |
| The Guardian · World | 45 / 45 | 0 | 42 | 06/11 10:48 |
| OpenAI · Anuncios oficiales | 300 / 1366 | 0 | 23 | 05/11 15:00 |
| Hugging Face | 300 / 899 | 0 | 8 | 06/11 09:00 |
| Google AI · Anuncios oficiales | 20 / 20 | 0 | 2 | 05/11 12:00 |
| Claude Code · Versiones | 10 / 10 | 10 | Sin published | 03/11 19:01 (actualización) |
| Codex · Versiones | 10 / 10 | 10 | Sin published | 05/11 22:02 (actualización) |
| BBC Sport · Fútbol | 82 / 82 | 0 | 66 | 06/11 10:21 |
| BBC Sport · Tenis | 55 / 55 | 0 | 18 | 06/11 06:21 |
| The Guardian · NBA | 20 / 20 | 0 | 4 | 06/11 09:01 |
| Crunchyroll News | 50 / 50 | 50 | 50 | 06/11 06:37 |
| Anime News Network | 155 / 155 | 0 | 152 | 06/11 10:00 |

## Causas encontradas y correcciones

### El Universo: dos rutas heredadas

El [directorio RSS oficial](https://www.eluniverso.com/rss/) todavía incluye rutas de la antigua sección Noticias, junto con las de la estructura actual. Se comprobaron ambas alternativas:

- **Política:** `/rss-subsection/noticias/politica` devuelve HTTP 200 y un RSS vacío. La ruta oficial `/rss/category/politica/` devuelve 64 entradas, todas publicadas en siete días. Se actualizó el catálogo a esa ruta.
- **Ecuador:** `/rss-subsection/noticias/ecuador` devolvía cuatro entradas: tres recientes y una de septiembre de 2023. La ruta oficial `/rss-subsection/comunidad/ecuador` devuelve 43 entradas recientes. Se actualizó el catálogo.

El error de Política tenía además una causa en el parser: el campo `link` del canal era sobrescrito por el `atom:link` de autodiscovery, que no tiene texto. Al estar el canal vacío, fallaba la validación estructural. Una regresión reproduce ambos órdenes de los enlaces; ahora se conservan todos y se acepta un RSS vacío válido. No se convierte un canal vacío en evidencia de cobertura.

La nueva compilación corrige únicamente las URLs heredadas conocidas al abrir un perfil existente. Conserva activación, nombres y asignaciones/filtros del usuario y respeta una URL personalizada. El cambio de URL elimina validadores HTTP y estado de reintento de la URL anterior dentro de la misma transacción; editar nombre o activación con la misma URL los conserva. No se instala ni se modifica el perfil personal desde esta auditoría.

### Deportes: canales activos con una mezcla de fechas

Fútbol BBC, tenis BBC y NBA Guardian contienen publicaciones del 6 de noviembre. En la respuesta de NBA solo cuatro de veinte entradas son de los últimos siete días; en tenis, dieciocho de cincuenta y cinco. Los titulares de octubre de las capturas están dentro de una mezcla de noticias recientes y antiguas; no prueban que el feed esté detenido. La selección, retención y presentación de esa mezcla corresponden al siguiente paso.

### GitHub: updated no equivale a published

Los feeds de Codex y Claude Code entregan diez entradas cada uno, todas sin `published`, pero con `updated`. Se comprobó actividad del 6 y del 4 de noviembre en UTC, respectivamente (5 y 3 de noviembre en Ecuador). La aplicación conserva la publicación como desconocida y muestra detección; esta auditoría registra la actualización por separado. No se inventa una fecha de publicación. El volumen de versiones alpha queda para selección temática.

### Otras observaciones para el siguiente bloque

- BBC Mundo tiene dos entradas sin fecha de publicación.
- OpenAI y Hugging Face entregan 1366 y 899 entradas, respectivamente; el adaptador consume como máximo 300. No se ha validado exhaustividad histórica ni todos los enlaces de cada respuesta.
- El Comercio, Plan V y Anime News Network mezclan secciones; una descarga exitosa no resuelve su clasificación.
- APIs autenticadas y conectores de sitios no se evaluaron aquí: Guardian API y Bellingcat permanecen desactivados.

## Evidencia anterior

[sources.json](sources.json) conserva el intento automatizado inicial sin acceso a red. Describe esa sesión anterior, no la disponibilidad actual de los medios. Para repetir una consulta directa desde un entorno con red utilizable: `make probe-sources`. Ese comando utiliza el transporte HTTP Go real; su indicador `recent` solo considera publicaciones, por lo que debe revisarse `updated` por separado en Atom sin `published`.

## Verificación de las correcciones

- `make check test desktop-build`: exit 0; formato, Go vet, TypeScript, suite Go con detector de carreras, cinco pruebas Node, instalador en staging y binario nativo.
- Migración ejecutada sobre una copia aislada y consistente de la base real: integridad SQLite OK; se corrigieron las dos URLs y permanecieron idénticas las cinco categorías, veintiuna asignaciones, 896 noticias y sus relaciones/aliases. La copia tenía cero guardadas; la preservación de copias guardadas se cubre con la suite de persistencia, no con ese perfil vacío.
- Revisión independiente de parser, migración y almacenamiento: sin hallazgos críticos ni importantes.
- Binario actualizado en `dist/mi-noticiero`. Para actualizar el lanzador personal, cerrar la aplicación y ejecutar `make install-user` desde la terminal del usuario. La instalación personal y la primera consulta gráfica con las rutas nuevas no se ejecutaron desde el sandbox.
