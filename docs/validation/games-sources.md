# Fuentes de Juegos y MMOs — 2026-11-06

19 fuentes públicas: 11 feeds y 8 conectores de sitio, 12 seguimientos iniciales. Las 19 devolvieron entradas válidas con los adaptadores de producción al reproducir respuestas reales descargadas con curl (sin cookies ni credenciales). El informe JSON registra conteos, coincidencias, fechas y SHA256 del índice/feed. Los detalles oficiales se descargaron también; las capturas completas permanecen en /tmp, fuera del repositorio. Los tests conservan fixtures reducidos.

El transporte Go de este entorno no dispone de DNS; la validación es descarga real + reproducción local, no una afirmación de consulta Go en vivo desde el sandbox. El cliente de escritorio sigue usando HTTP normal. Para repetir desde el PC: `make probe-sources` o `go run ./cmd/sourcecheck --extra catalog/games.json --output docs/validation/sources-with-games.json`.

- LoL PC y Wild Rift usan índices oficiales distintos; Minecraft usa el API público del Help Center oficial, sección de versiones estables Java/Bedrock, sin betas.
- EverQuest I/II y ESO se complementan con feeds temáticos de MassivelyOP; Guild Wars 3 se sigue mediante su etiqueta y noticias identificadas en nuevos juegos/Beta Watch. No inferimos hitos de desarrollo a partir del nombre del seguimiento.
- El descubrimiento utiliza New Games, Mobile y Beta Watch de MassivelyOP. Se excluyen columnas y streams; Los tres canales requieren evidencia explícita de género MMO/MMORPG en el título, extracto o etiquetas completas; se excluyen anuncios exclusivos de iOS. Un RPG cooperativo o una noticia de lanzamiento no bastan por sí solos. No se añade un agregador general de videojuegos.
- Google Play entrega solo las notas del desarrollador de DLS Android (última actualización observada: 2026-09-14), con precisión de día. Es cobertura parcial y puede no aportar entradas dentro de la ventana de 30 días.
- Studio MDHR no expone fechas en las páginas inspeccionadas: se conserva detección, sin inventar publicación. Los índices antiguos conservan FirstSeenAt entre consultas. FF publica fecha de día en la cabecera y Bethesda puede conservar enlace/fecha de índice si el detalle está protegido.
- Se descartan mantenimiento/avisos de FFXIV, streams, columnas, merchandising y juegos ajenos. No se activan emuladores, ports ni parches comunitarios.

Limitaciones: no es cobertura exhaustiva ni monitorización de redes sociales; los sitios pueden cambiar. Los errores de estructura se muestran como estado de fuente. La versión inicial de AoE2 cubre Definitive Edition; ampliar variantes requiere una fuente concreta.

Las asignaciones nuevas de Juegos se limitan al enrutamiento: las reglas editoriales viven en cada seguimiento, evitando duplicar exclusiones. Descubrimiento tiene su propia selección de género; no bloquea un proyecto seguido por no repetir el género en su titular.
