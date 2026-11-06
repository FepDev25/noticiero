# Tema claro e iconos

Solicitud ejecutada: inicio claro independiente de la preferencia del sistema, oscuro manual conservado. Botón accesible Modo oscuro con estado aria-pressed y glifo luna/sol; los refrescos no cambian el tema elegido en la sesión.

Paquete descargado de npm: @tabler/icons 3.50.0, MIT. Se incorporan 22 SVG seleccionados con licencia y manifest/version/SHA256 del archivo original en frontend/assets/tabler. Sprite incrustado y glifo del lanzador derivados de esos archivos, con aviso de licencia incorporado; sin dependencia de JavaScript ni CDN. Se distinguen Ecuador, Mundo, IA, Deportes, anime/manga, Juegos, MMOs y los tres deportes. Categorías genéricas usan carpeta; Juegos/MMOs se reconocen por sus identidades mapeadas aunque se renombren.

Comprobaciones: make check test desktop-build PASS; 13 pruebas de estado frontend, suite Go con carreras y prueba del instalador. Iconos XML válidos y símbolos únicos; SVG del lanzador renderizado con rsvg-convert y revisado visualmente. El recorrido gráfico ahora emula sistema oscuro para comprobar inicio claro y alternancia, pero Browser sigue sin navegadores conectados y Chromium no arranca (setsockopt/SIGTRAP). No se afirma prueba visual completa de la app.

Traducción: solo investigación en docs/research/2026-11-06-traduccion-opciones.md. No se agregó ningún proveedor, clave, cuota ni llamada de traducción; la vía queda por acordar con el usuario.
