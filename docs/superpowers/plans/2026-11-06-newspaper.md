# Retro Newspaper Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Integrar el periódico retro aprobado, con composición automática y ediciones locales inmutables.

**Architecture:** Un modelo de edición guarda revisiones completas y referencias a imágenes por hash en SQLite. Un servicio prepara candidatos desde el caché, extrae cuerpos verificables y descarga imágenes en Go. Un módulo TypeScript presenta selección, archivo, portada paginada y lectura en un dialog nativo HTML, sin navegador externo.

**Tech Stack:** Go, SQLite, golang.org/x/net/html, TypeScript y CSS; GTK4/WebKitGTK existente.

**Spec:** `docs/superpowers/specs/2026-11-06-newspaper-design.md`

## Global Constraints

- Solo artículos con cuerpo suficiente y procedencia verificable; excluir directos y restricciones.
- Ninguna actualización de fuentes modifica una edición creada.
- Fotografías locales raster, HTML sanitizado; sin conexiones web desde la interfaz.
- 12 artículos por defecto, máximo 36; 6 por página; 50 s y tres trabajadores de red como máximo.
- Tres ediciones recientes sin conservar; conservadas sin caducidad automática.
- No usar ni exponer la clave de traducción en ingesta ni fixtures.

## Review Focus

- Combinación de categorías y fuentes, con subsecciones y duplicados: unión explícita, orden estable y metadatos congelados.
- Portales que cambian o requieren acceso: omitir cuerpos no verificados, no presentar extractos como completos.
- Imágenes inválidas/redirecciones externas: límites de tamaño y destinos, solo raster comprobado; foto opcional.
- Cerrar el modal durante creación o traducción: cancelar trabajo y rechazar respuestas obsoletas.
- Reinicio/poda/cambio de categorías: ediciones conservadas y traducciones siguen mostrando la revisión original.

### Task 1: Almacenamiento de ediciones

**Files:** `internal/domain/newspaper.go`, `internal/store/newspaper.go`, `internal/store/migrations/005_newspaper.sql`, `internal/store/db.go`, `internal/store/newspaper_test.go`.

**Interfaces:** `NewspaperSelection`, `NewspaperEdition`, `NewspaperItem`, `NewspaperImage`, `NewspaperSummary`; DB `NewspaperCandidates`, `PutEdition`, `GetEdition`, `ListEditions`, `KeepEdition`, `DeleteEdition`, `EditionImage`, `SaveEditionArticle`.

- [x] Escribir y ejecutar pruebas fallidas de unión/deduplicación y snapshot que sobrevive cambios, poda y reinicio; retención y fotos compartidas.
- [x] Implementar modelos, migración idempotente y transacciones, sin FK al caché de artículos.
- [x] Ejecutar `go test ./internal/store ./internal/domain` y commitear.

### Task 2: Preparación e ingesta de una edición

**Files:** `internal/newspaper/{service,extract,images}.go`, pruebas correspondientes.

**Interfaces:** `New(db,client)`, `Create(ctx,selection) (NewspaperEdition,error)`; extracción de HTML y metadatos por los tres portales verificados; imágenes por hash.

- [x] Escribir y ejecutar pruebas fallidas con artículos sintéticos: RSS completo, BBC con todos los párrafos/subtítulos, Guardian sin módulos relacionados, restricciones/directos, imagen inválida y cancelación.
- [x] Implementar selección congelada, extracción y validación, imágenes opcionales y límites. Persistir solo resultados terminados; ninguna consulta cambia el artículo original.
- [x] Ejecutar `go test ./internal/newspaper ./internal/store` y commitear.

### Task 3: Puente y modal editorial

**Files:** `internal/app/newspaper.go`, `internal/app/dispatch.go`, `internal/app/service.go`, `frontend/src/newspaper.ts`, `frontend/src/newspaper-state.ts`, `frontend/src/api.ts`, `frontend/src/main.ts`, `frontend/index.html`, `frontend/src/newspaper.css`, build/Makefile/assets.

**Interfaces:** RPC `newspaperCreate/List/Get/Keep/Delete/Image/Save/Translate/Cancel`; selección `{categoryIds,sourceIds,limit}` y token de creación. Traducción desde `GetEdition`, nunca desde noticia mutable.

- [x] Escribir y ejecutar pruebas fallidas de despacho, revisión de traducción y composición 0/1/6/7/24 con duplicados, foto ausente y títulos largos.
- [x] Implementar puente, selección, archivo, modal con 6 artículos por página y lectura interior; selección obsoleta/cancelación protegidas por generación.
- [x] Incorporar fuentes tipográficas locales con licencias y CSP `font-src data:`; respetar la maqueta sin depender del servidor de brainstorming.
- [x] Ejecutar suite Go, tipos y pruebas frontend; commitear.

### Task 4: Integración y entrega

**Files:** `frontend/tests/newspaper-browser.cjs`, documentación de uso/validación, correcciones finales.

- [ ] Verificar flujo abrir → seleccionar → crear → paginar → leer → color/tamaño/traducir → conservar → cerrar → reabrir; imágenes y texto sin red.
- [x] Ejecutar `make check test desktop-build`, self-check de perfil aislado y comprobación de instalación en staging.
- [x] Revisar el cambio completo con un revisor fresco; corregir hallazgos importantes con regresiones.
- [x] Integrar los commits en la rama principal y entregar binario, instrucciones y límites comprobados.

**Limitación de validación:** el flujo gráfico no pudo ejecutarse: Browser sin conexión, Chromium bloqueado por `setsockopt EPERM` y GTK sin sesión gráfica. La suite de navegador queda preparada; no se marca ese paso como comprobado.

**Entrega:** commits integrados por fast-forward en `main`; `make check test desktop-build` y self-check de perfil aislado repetidos correctamente desde la raíz. Binario listo en `dist/mi-noticiero`; actualización de la instalación del usuario mediante `make install-user`.
