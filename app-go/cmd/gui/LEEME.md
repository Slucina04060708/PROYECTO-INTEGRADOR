# Interfaz gráfica web – Correos Internos (Go)

Tercer programa del sistema (`cmd/gui`), junto a `cmd/server` y `cmd/client` (la consola sigue
disponible). Sirve la interfaz HTML/CSS/JS **embebida en el ejecutable** y la conecta con el servidor
de correo con el mismo paquete `internal/red/cliente`: el token, el cierre a los 10 minutos de
inactividad (C-02) y los permisos por rol funcionan igual que en la consola.

## Ejecutar (compilando con `go build`)

```
# Windows: compila y arranca FastAPI + servidor + interfaz
iniciar-todo.bat            (carpeta app-go)

# o a mano, en tres terminales:
cd auth-service  &&  python -m uvicorn app.main:app --port 8000
cd app-go        &&  construir.bat    (genera bin\servidor.exe, bin\cliente.exe, bin\interfaz.exe)
cd app-go        &&  bin\servidor.exe
cd app-go        &&  bin\interfaz.exe
```

En Linux/macOS: `./construir.sh` y luego `bin/servidor`, `bin/interfaz`.
También funciona `go run ./cmd/gui` (equivale a compilar y ejecutar).
FastAPI es Python y no se compila: debe estar encendido para iniciar sesión.

## Abrirla como enlace web (desde otros equipos)

Por defecto solo se abre en el mismo equipo (`http://localhost:9090`). Para abrirla desde otros
equipos de la red, defina `GUI_DIRECCION=0.0.0.0:9090` (variable de entorno o archivo `.env`,
ver `.env.example`). Al arrancar, la terminal muestra los enlaces, por ejemplo
`http://192.168.1.20:9090`. Cada navegador tiene su **propia sesión**; varias personas pueden
usarla a la vez. Recuerde permitir el puerto 9090 en el firewall del equipo.

Sin HTTPS la contraseña viaja sin cifrar por la red. Para cifrarla, genere un certificado y
configure `GUI_TLS_CERT` y `GUI_TLS_KEY`; por ejemplo (PowerShell):
`go run "$(go env GOROOT)\src\crypto\tls\generate_cert.go" --host 192.168.1.20`.
Publicarla en Internet (un enlace público) requiere además un servidor accesible desde fuera o
un túnel, siempre con HTTPS; esta carpeta no lo configura.

## Configuración (sin direcciones en el código)

| Variable | Por defecto | Uso |
|---|---|---|
| `SERVIDOR_URL` | http://127.0.0.1:8080 | Dónde está el servidor de correo (use su IP si está en otro equipo) |
| `FASTAPI_URL` | http://127.0.0.1:8000 | FastAPI (aquí solo se usa para avisar si está apagado) |
| `GUI_DIRECCION` | 127.0.0.1:9090 | Dirección donde se sirve la interfaz |
| `GUI_TLS_CERT` / `GUI_TLS_KEY` | (vacío) | Activan HTTPS |

Los parámetros `-servidor`, `-auth`, `-dir` y `-sin-navegador` tienen prioridad sobre las variables.

## Cuentas de usuario

Igual que la opción **[2] Registrar nuevo usuario** del cliente de consola, la pantalla de inicio tiene
**Crear una cuenta** (usuario, contraseña repetida y rol). La interfaz solo reenvía la solicitud a
`POST /register` de FastAPI (`FASTAPI_URL`), que aplica la política C-01 y guarda el hash bcrypt; la
interfaz no guarda la contraseña ni inicia sesión sola: tras crear la cuenta hay que iniciar sesión.
Nota: igual que en la consola, el rol se elige libremente al registrarse (incluido `supervisor`).

## Requisitos que cumple

- RF-SW-02: enviar, bandeja de entrada, enviados, leer (marca como leído) y eliminar.
- Etiquetas de texto **[NO LEÍDO] / [LEÍDO]** y avisos **[OK] / [ERROR] / [INFO]** (no depende del color),
  mensajes que dicen qué pasó y qué hacer, sin códigos técnicos, navegación con teclado.
- C-02: si el servidor responde 401 (vencida, inactividad o sesión abierta en otro equipo) se vuelve al login.
  Además la pantalla cierra la sesión sola a los 10 minutos **sin acciones del usuario** (teclado, clic o
  desplazamiento), para no dejar correos a la vista en un equipo compartido.
- C-04: el supervisor solo ve Auditoría, que lista la bitácora de eventos (C-09) y se puede actualizar.
- Cada correo muestra su **ID** (MSG-001), que también sirve en el buscador (equivale a «leer por ID» de la consola),
  y su fecha completa (año incluido).
- Enviar exige destinatario, asunto **y mensaje** (CP-09).
- Si FastAPI se cae, la interfaz avisa que el servicio de autenticación no está disponible sin cerrar la sesión.
- Contraseñas: no se guardan; los campos desactivan el autocompletado para equipos compartidos.

## Lo que vive solo en la interfaz (el servidor no lo ofrece)

- **Papelera**: muestra los correos eliminados durante la sesión actual (el servidor hace eliminación
  lógica, pero no tiene acción para listarlos ni restaurarlos).
- **Favoritos** y **buscador**: viven en el navegador y se borran al cerrar sesión.
- Sin actualización automática: el botón **Actualizar** consulta al servidor. El contador de inactividad solo
  se reinicia con acciones reales del usuario (la pantalla avisa al servidor con `/gui/actividad`, que no
  revive una sesión ya vencida).
- Eliminar es lógico y global: el correo también deja de verse para la otra persona (así lo define el servidor).

## Seguridad

- Cookie de sesión `HttpOnly` + `SameSite=Strict` (y `Secure` con HTTPS); el token de FastAPI nunca llega al navegador.
- Valida `Origin`/`Content-Type` en cada POST, lista blanca de acciones, cabeceras CSP y `X-Frame-Options`.
- El contenido de los correos se muestra siempre como texto (sin ejecutar HTML).
- Máximo 1000 sesiones simultáneas; las inactivas más de 30 minutos se descartan.
