# Aceptación de Juegos/MMOs — 2026-11-06

## Alcance entregado

Dos categorías añadidas al final, once juegos/sagas y Guild Wars 3; seguimiento editable con varias reglas/fuentes, filtros por juego y vistas MMO Todo/Descubrir/Proyectos seguidos. La lista filtra en SQLite antes de paginar y el cursor distingue filtros. Se conserva lectura híbrida, actualización automática y snapshots guardados. No se añade emulación ni ports comunitarios.

## Evidencia

- `make check test desktop-build`: tipado, gofmt/vet, suite Go con detector de carreras, nueve pruebas frontend y prueba aislada del instalador. Todas pasaron en la comprobación previa a revisión; se repite tras las correcciones finales.
- `TestGamesCatalogUpgradeSaveAndOfflineRestart`: arranque con catálogo anterior, preferencia desactivada, migración, guardado, desactivar juego y reiniciar sin arrancar consultas de red. Snapshot y preferencias permanecen.
- Store: relaciones multijuego, filtros antes de límite y cursores incompatibles, desactivación con fuente compartida, guardadas tras eliminar seguimiento, updated-only y vistas MMO. Instalación transaccional ante fallos, colisiones de nombre/URL y aplicación única conservando decisiones posteriores.
- Retención: historial de más de 30 días no vuelve tras podar; se mantienen las fechas de la fuente y se permite completar el cuerpo de una guardada sin cambiar su título/instantánea. La hipótesis inicial de alias huérfanos no se confirmó: ya tienen FK ON DELETE CASCADE; no hubo modificación innecesaria de ese esquema.
- Conectores: fixtures oficiales reducidos, metadatos y fechas de día, dominios y redirecciones, límite de solicitudes incluso ante fallos, enlaces fechados ante detalle protegido, reseñas Google Play excluidas y charset XML. [Informe de fuentes](games-sources.md).
- Binario `--self-check` en perfil nuevo aislado: almacenamiento OK, 7 categorías, 40 fuentes, 12 seguimientos. También en copia de la base real: mismas cantidades; sus 5 categorías, 21 fuentes y 24 asignaciones previas permanecieron idénticas; no había guardadas en esa copia. Integridad SQLite OK. Nunca se abrió la base original para escritura; no se copiaron credenciales.

## Comprobación gráfica pendiente en GNOME

Browser no tiene navegadores conectados (lista vacía). Fallback Playwright con Chromium del sistema falla al arrancar por `setsockopt: Operation not permitted`, SIGTRAP. Por tanto el recorrido gráfico ampliado existe en `frontend/tests/browser-check.cjs`, pero **no se declara aprobado**. Las pruebas de estado/tipos sí pasaron. Las capturas antiguas del usuario verifican el host anterior, no estos controles nuevos.

Cerrar la app e instalar con `make install-user`. Comprobar Juegos → selector → editar reglas → desactivar/reactivar; MMOs → Descubrir/Proyectos seguidos; guardar noticia y volver a abrir sin red. DLS puede estar vacío porque la última actualización observada queda fuera de 30 días; su cobertura parcial y enlace oficial deben aparecer.

## Límites deliberados

Cobertura editorial parcial, sin redes sociales ni promesa de todos los anuncios. DLS solo notas Android; AoE2 DE como canal inicial; MDHR sin fechas de publicación públicas. Beta Watch puede mezclar varios proyectos en un artículo, conservando el título original sin inferir plataformas/hitos por perfil. Filtros transparentes y ajustables; las guardadas no caducan. Los vacíos restantes de Ecuador/fútbol/manga pertenecen a la siguiente etapa general de cobertura.

## Revisión independiente

Pendiente de registrar el resultado de la revisión final y sus regresiones, si las hubiera.
