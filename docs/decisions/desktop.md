# Host de escritorio

La sesión no puede resolver dominios, descargar Wails ni iniciar un navegador con sockets. El plan permite continuar el núcleo ante una restricción del entorno.

Decisión de implementación: host pequeño de GTK4/WebKitGTK 6.0 mediante CGO, con recursos embebidos y un puente JSON. Se usan las mismas bibliotecas nativas previstas, sin servidor de producción y con toda la lógica en Go. La interfaz se compila con el TypeScript disponible. El contenido remoto nunca se carga como página privilegiada: solo HTML saneado dentro del lector.

Se reemplazan Wails, su generador de bindings y Vite por este adaptador y una compilación TypeScript estática. Se reemplazan bibliotecas no disponibles por XML estándar, parser HTML de x/net y SQLite del sistema. Es una desviación explícita del plan técnico, no un cambio de requisitos del producto.

Costo: el puente nativo pasa a ser responsabilidad de este proyecto. Su superficie queda limitada a enviar solicitudes JSON, entregar respuestas/eventos, foco y cierre. Debe probarse en GNOME/Wayland antes de afirmar que la aplicación está lista para el usuario. Las restricciones gráficas de esta sesión no cuentan como validación de ejecución.
