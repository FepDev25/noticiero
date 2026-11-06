# Subsecciones de Juegos y Deportes

Estado: implementado y verificado con pruebas y revisión independiente. Prueba gráfica pendiente en GNOME.

Solicitud: ejecutar el cambio en esta sesión, manteniendo el método de ejecución directa previamente elegido. Juegos conserva su lista y MMOs pasa a ser su subsección. Deportes conserva su lista y recibe Chelsea FC, Denver Nuggets y Novak Djokovic.

Decisión de navegación propuesta mientras llega la aclaración opcional: cada categoría muestra su propia asignación de noticias, sin sumar implícitamente las hijas. Portada sigue deduplicando todo. Se utiliza jerarquía real de un nivel, editable en Personalizar, no agrupación cosmética por nombres. Así renombrar no rompe vínculos ni seguimientos.

Alternativas: agrupar únicamente en frontend sería más corto pero no permitiría editar ni persistir la organización. Crear nuevos seguimientos deportivos implicaría ampliar innecesariamente el editor de juegos; las categorías existentes con reglas ya permiten filtrar equipos/personas. Se elige padre persistente + asignaciones de fuente por subsección.

MMOs mantiene ID, seguimientos, filtros y guardadas. Migración aditiva, transaccional y de aplicación única; no restaura cambios/borrados posteriores. Se reutilizan categorías y fuentes por nombre/URL cuando existan, conservando reglas y desactivaciones. Si falta un padre previamente eliminado, se omite su ampliación. Si se borra un padre, sus subsecciones pasan al nivel principal, sin borrar categorías ni guardadas. No se permiten ciclos ni un segundo nivel de anidación en esta entrega.

Fuentes: BBC fútbol/tenis y Guardian NBA existentes, con coincidencias inequívocas de Chelsea/Nuggets/Djokovic; feeds temáticos de Guardian Chelsea y Novak Djokovic comprobados con respuestas reales. El feed temático Denver devuelve publicaciones de agosto y no se incorpora; su cobertura usa NBA actual. No añadir estadísticas o calendarios. No garantizar toda noticia del equipo/jugador.

Interfaz: padre clicable con despliegue independiente de sus hijos; despliegue persiste durante refrescos automáticos. Navegar a una subsección abre su rama y muestra contexto del padre. Un cierre manual posterior se respeta durante refrescos y el padre indica que contiene la selección activa. Personalizar permite elegir categoría principal al crear/editar. Configuración de fuentes muestra el contexto padre/hija.

Verificación: persistencia, límites/ciclos, promover hijas al borrar, migración actual/nueva/idempotente/rollback, reglas antes de paginación, guardadas, prioridad de Deportes y deduplicación en Portada. Pruebas de estado y recorrido de navegador, con los bloqueos gráficos anteriores descritos honestamente. Compilar binario y commits por responsabilidad; no instalar en perfil personal.
