# Afinar la selección por categoría

El usuario autorizó el paso 2: reducir el ruido de versiones de Codex/Claude y mejorar la pertinencia de las categorías existentes. La infraestructura y los medios son los de la versión actual; ampliar cobertura con medios nuevos corresponde al siguiente paso.

## Enfoque

Se eligen reglas locales explícitas, editables y basadas en etiquetas originales, secciones de las URLs y palabras de título/extracto. Solo palabras es insuficiente: una noticia extranjera puede mencionar Ecuador y un artículo sobre consolas proviene de un medio de anime. Un clasificador con LLM añadiría dependencia y resultados variables sin ser necesario para estos ejemplos. No habrá ranking por clics ni resúmenes.

Las reglas permiten incluir por cualquiera de las palabras, etiquetas o rutas indicadas; una exclusión por palabra, etiqueta o ruta prevalece. Sin inclusiones se acepta todo excepto las exclusiones. Se conserva el comportamiento de los filtros de palabras existentes. Las etiquetas de RSS/Atom/JSON se conservan como datos de la fuente, sin convertirlas automáticamente en categorías propias. Las reglas se aplican también a la caché y no alteran las instantáneas guardadas.

## Valores iniciales delegados al implementador

- Codex y Claude Code: ocultar los feeds de versiones por defecto, conservándolos en Personalizar. Se preguntó opcionalmente si el usuario prefiere mantener las estables; el valor recomendado, anunciado durante la exploración, es ocultarlos.
- El Comercio: actualidad nacional en Ecuador; sección Mundo en mundo; fútbol, NBA/baloncesto y tenis en deportes. Excluir opinión y entretenimiento de estas asignaciones.
- Plan V: separar contenido con referencias nacionales del explícitamente internacional, manteniendo análisis y opinión relevantes.
- IA: productos, investigación y herramientas relacionadas con modelos/agentes; reducir casos comerciales, publicidad y noticias corporativas ajenas al producto. Las reglas son aproximaciones visibles, no garantía semántica.
- Anime/manga: priorizar etiquetas y anuncios correspondientes; excluir juegos/consolas aislados y cuestionarios.
- Mundo conserva cobertura amplia. Los feeds deportivos especializados ya son pertinentes y se mantienen.

## Actualización de perfiles

Se aplican los nuevos valores una sola vez. Solo se reemplazan reglas iniciales vacías; las reglas personalizadas, categorías eliminadas y fuentes ajenas al catálogo se conservan. Las nuevas asignaciones de un medio solo se agregan si su asignación inicial aún estaba sin personalizar. Desactivar los dos feeds de versiones es el cambio expresamente pedido; posteriormente el usuario puede reactivarlos y el siguiente arranque respeta su elección. La actualización de reglas, activación y marca de versión es transaccional y reclasifica al terminar.

## Verificación

Regresiones de inclusiones/exclusiones y etiquetas; parser RSS/Atom/JSON; reclasificación de caché conservando guardadas; actualización inicial idempotente que respeta reglas y categorías del usuario. Evaluar además los valores propuestos sobre una copia aislada del perfil real y respuestas ya descargadas, registrando ejemplos y cantidades antes/después. Compilar y ejecutar las comprobaciones del proyecto.
