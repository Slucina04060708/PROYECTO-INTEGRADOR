# Interfaz gráfica – Correos Internos (Go)

Programa **adicional** (`cmd/gui`) que no modifica ningún archivo existente.
Reutiliza el paquete `internal/red/cliente`, así que el token de sesión, el cierre
por 10 minutos de inactividad (C-02) y los roles/permisos del servidor funcionan igual
que en el cliente de consola (`cmd/client`, que sigue disponible).

## Cómo ejecutarla

Abra tres terminales (como siempre):

```
# 1) Autenticación (carpeta auth-service)
uvicorn app.main:app --port 8000

# 2) Servidor de correo (carpeta app-go)
go run ./cmd/server

# 3) Interfaz gráfica (carpeta app-go)  <- en lugar de cmd/client
go run ./cmd/gui
```

Se abre el navegador en http://127.0.0.1:9090. Opciones:

| Opción | Por defecto | Uso |
|---|---|---|
| `-servidor` | http://127.0.0.1:8080 | URL del servidor de correo |
| `-dir` | 127.0.0.1:9090 | Dirección local de la interfaz (solo localhost) |
| `-sin-navegador` | false | No abrir el navegador automáticamente |

Para generar un ejecutable: `go build -o correos-gui.exe ./cmd/gui` (la interfaz va embebida).

## Cuentas de usuario

La interfaz **no crea cuentas**. Según el alcance de las Fases 2 y 3 de POO, la gestión de
cuentas y credenciales es exclusiva del servicio de autenticación FastAPI y está a cargo del
área de sistemas (por ejemplo, con la opción de registro del cliente de consola o con
`POST /register`). Aplican las mismas reglas de contraseña (C-01).

## Cómo se relaciona con los requisitos

- Pantallas: inicio de sesión, bandeja de entrada, enviados, redactar, lectura, papelera y
  auditoría (solo supervisor). Usan las acciones existentes: `login`, `entrada`, `salida`,
  `leer`, `enviar`, `eliminar` y `ver_auditoria`.
- RF-SW-02: los correos se distinguen con etiqueta de texto **[NO LEÍDO] / [LEÍDO]**, no solo
  con color; leer un correo lo marca como leído en el servidor.
- RNF-08 / criterios de accesibilidad (Tabla 5 de la Fase 3 POO): mensajes con prefijos
  **[OK] / [ERROR] / [INFO]**, textos que indican qué pasó y qué hacer, sin códigos técnicos
  ([C-04], 401, etc.), navegación completa con teclado y todo el contenido como texto real.
- C-02: si el servidor responde 401 (token vencido, inactividad o sesión abierta en otro
  equipo) la interfaz cierra la sesión local y vuelve al inicio de sesión.
- C-04: el supervisor solo ve Auditoría (el servidor le niega los buzones personales).
- Contraseñas: no se guardan en la aplicación; los campos desactivan el autocompletado del
  navegador para equipos compartidos.

## Lo que vive solo en la interfaz (el servidor no lo ofrece)

- **Papelera**: muestra los correos eliminados durante la sesión actual (el servidor hace
  eliminación lógica, pero no tiene acción para listarlos ni restaurarlos).
- **Favoritos (estrella)** y **buscador**: viven en el navegador y se borran al cerrar sesión.
- **Responder a todos**: el sistema admite un solo destinatario, así que se comporta como Responder.
- No hay actualización automática: el botón **Actualizar** consulta al servidor, para no
  reiniciar el contador de inactividad de 10 minutos.

## Seguridad

- Escucha solo en localhost y valida `Host`/`Origin` y `Content-Type`.
- El token nunca llega al navegador: queda en memoria del proceso Go.
- El contenido de los correos se muestra siempre como texto (sin ejecutar HTML).
