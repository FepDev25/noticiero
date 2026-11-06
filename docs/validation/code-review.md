# Revisión independiente y pase de correcciones

El revisor leyó el conjunto de código sin modificarlo, ejecutó Go con detector de carreras y las pruebas Node, y no confirmó fallos críticos. Encontró cinco problemas importantes y dos menores. No se usaron SHAs ficticios: esta copia no tiene Git utilizable.

Se realizó un solo pase de correcciones con regresiones observadas antes de corregir:

| Hallazgo | Corrección | Evidencia |
| --- | --- | --- |
| RSS sin enlace colapsaba artículos en la URL del feed | Referencias vacías se rechazan; GUID HTTP(S) permalink se utiliza como destino | `TestRSSPermalinkGUIDsWithoutLinksStayDistinct` RED→GREEN |
| Un refresh de fondo perdía la intención de navegación | Coordinador separado de intención y generación; lector se limpia al cambiar sección | `backgroundRefreshCannotConsumeNavigationIntent` RED→GREEN; e2e con respuestas retrasadas preparado, pendiente de navegador |
| Reemplazar nodos eliminaba el foco de teclado | Se conserva la identidad del control y se restaura el foco; al quitar una guardada se elige la siguiente fila | `restoresTheEquivalentFocusedControlAfterReplacement` RED→GREEN; recorrido de teclado e2e pendiente |
| Configuración nueva heredaba backoff de credenciales antiguas | Versiones de trabajo, cancelación y reprogramación; un 429 conserva su espera | `TestReconfigureClearsOldCredentialBackoff`, `TestReconfigureKeepsProviderRetryAfter`, `TestCorrectingCredentialImmediatelyRequeriesSource` RED→GREEN |
| Raíz RSS/Atom/JSON reconocida se confundía con feed válido | Validación estructural y tratamiento explícito de feeds vacíos legítimos | `TestFeedRejectsMissingStructureButAcceptsEmptyChannel` RED→GREEN |
| `MinInterval` no sobrevivía SQLite | Persistencia explícita y mínimo conservador de diez minutos para API Guardian | `TestSourceIntervalSurvivesSQLiteRoundTrip`, `TestGuardianHasConservativeQuotaInterval` RED→GREEN |
| Agregar de nuevo un feed inactivo comunicaba éxito sin activarlo | Se asigna y reactiva la fuente existente | `TestAddingExistingDisabledFeedReactivatesIt` RED→GREEN |

Los dos últimos hallazgos se reclasificaron como importantes por su efecto: pérdida de control de cuotas y un flujo de agregado que no entregaba noticias. No se trataron como mejoras cosméticas. No quedaron menores del informe diferidos.

Las pruebas de lógica no prueban por sí solas que GTK/WebKit gestione correctamente el foco, los diálogos o la apertura del navegador en el equipo real. Esos recorridos y la cobertura de los medios continúan como criterios pendientes de aceptación.

## Comportamientos que el revisor no pudo juzgar

- GTK, Wayland, apertura externa y diálogos: requieren acceso real al escritorio; se mantienen pendientes.
- Cobertura y actividad editorial de los candidatos: requieren red utilizable y revisión de fuentes; se mantienen pendientes.
- Recetas de sitios: el motor no equivale a una integración; ninguna receta sin validar se activó.
- AUR, publicación, sincronización y sesiones de suscripción: están fuera del alcance aprobado y no se incorporaron.
