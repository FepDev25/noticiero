# Subsecciones — aceptación 2026-11-06

## Resultado

Juegos mantiene su lista y contiene MMOs. Deportes mantiene su lista y contiene Chelsea FC, Denver Nuggets y Novak Djokovic. Las listas principales consultan solo sus propias asignaciones; una misma noticia puede coincidir en principal e hija, con una sola fila en Portada. Esta conserva la prioridad del padre incluso para noticias exclusivas de una hija.

La jerarquía persiste por ID y es editable en Personalizar. Se admite un nivel de subsecciones; no ciclos ni padres inexistentes. Borrar un padre promueve sus hijas, conservando categorías y guardadas. Navegar a una hija abre su rama; cierres manuales posteriores persisten durante refrescos (no se promete persistencia del despliegue entre reinicios).

## Pruebas

- `make check test desktop-build`: aprobado; Go con detector de carreras, tipado frontend, 12 pruebas de estado y prueba aislada del instalador.
- Store: jerarquía persistente, edición/renombre, límites y rollback, promoción de hijas, prioridad y listas independientes, instalación de aplicación única, fuentes importadas desactivadas y reglas personalizadas, padres ausentes, reclasificación de caché y snapshots conservados.
- App: actualización desde catálogo anterior y reinicio sin consultas de red; MMOs mantiene seguimiento y los deportes reciben tres subsecciones.
- Perfil nuevo aislado: 10 categorías, 42 fuentes y 12 seguimientos.
- Copia consistente mediante backup SQLite de solo lectura del perfil real: 7 categorías, 40 fuentes, 43 asignaciones y 12 seguimientos previos conservados idénticos; añade 3 categorías, 2 fuentes y 5 asignaciones. No había guardadas en esa copia. Integridad y claves foráneas OK. No se instalaron binarios ni se modificaron datos lógicos del perfil original.

## Fuentes

Descargas reales públicas con curl, sin cookies ni claves, reproducidas con `sources.NewFeedAdapter` y `sources.Probe` de producción. Evidencia: [informe JSON](subsection-sources.json), con SHA256 y fechas; capturas completas en /tmp. Los artículos se leen con el mismo lector híbrido existente.

- [Guardian Chelsea](https://www.theguardian.com/football/chelsea/rss): 20 entradas; última publicación observada 2026-11-06. Complementa BBC Fútbol filtrado por Chelsea.
- [Guardian Novak Djokovic](https://www.theguardian.com/sport/novak-djokovic/rss): 20 entradas; última publicación 2026-11-05. Complementa BBC Tenis filtrado por Djokovic.
- [Guardian NBA](https://www.theguardian.com/sport/nba/rss): 20 entradas; última publicación 2026-11-06, con una coincidencia Nuggets (25 de octubre). Se reutiliza sin otra consulta del mismo canal.
- Feed temático Denver: HTTP200 pero publicaciones más recientes de agosto; no añadido. Yahoo Denver: HTTP404; descartado. La cobertura de Nuggets es limitada a lo que entregue el canal NBA, sin prometer todas las noticias.

## Prueba gráfica

Browser devolvió lista vacía de navegadores conectados. Chromium/Playwright no arrancó por `setsockopt: Operation not permitted` y SIGTRAP. El recorrido ampliado de `frontend/tests/browser-check.cjs` comprueba ramas, cierre durante refresco, navegación a hija y edición de padre, pero no se declara aprobado en este entorno. Hace falta comprobarlo en GNOME tras cerrar la aplicación e instalar con `make install-user`.

## Revisión

Revisión independiente aprobada sobre `d2008e6..f7e9e7b`, sin hallazgos Critical, Important o Minor. Se revisaron validación y promoción de hijas, instalación transaccional/idempotente, reutilización de fuentes/categorías, preferencias, snapshots, listas independientes, prioridad/deduplicación y flujo de formularios/despliegue.

Se mantienen dos límites que el revisor no pudo acreditar: apariencia/teclado/WebKit sin ejecución gráfica aprobada (pueden quedar regresiones visuales o de foco), y disponibilidad/completitud futura de feeds (pueden faltar noticias). No hay observaciones menores aplazadas.

La reclasificación sobre la copia real encontró 4 artículos de Chelsea, 1 de Nuggets y 2 de Djokovic ya en caché, sin consultar de nuevo sus feeds compartidos.
