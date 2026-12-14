# PROYECTO-INTEGRADOR

## Integrantes del Equipo / Autores
* **Camila Isabel Paucar Guaranda:** Análisis del problema, diseño de casos de uso y flujos de mensajería, desarrollo del microservicio de autenticación en FastAPI (`auth-service`), implementación de persistencia cifrada (`RepositorioArchivo` con AES-256-GCM), control de concurrencia y pruebas unitarias.
* **Santiago Alejandro Lucina Mena:** Levantamiento de requisitos funcionales y no funcionales, parametrización de variables de entorno (`CLIENT_SERVER_URL`, `AUTH_URL`), pruebas de despliegue distribuido cliente-servidor en red LAN, elaboración de diagramas técnicos y revisión documental APA.
* **Pamela Stefania Toapanta Pila:** Elaboración del cronograma y diagrama de Gantt, configuración inicial del repositorio en GitHub, desarrollo e integración de los clientes de consola (`cmd/client`) e interfaz gráfica web (`cmd/gui`), y validación operativa multi-equipo.

## Descripción del Proyecto
Este proyecto consiste en el diseño e implementación de una aplicación cliente-servidor desarrollada modularmente en Go para la gestión de correos electrónicos internos entre dos sedes de una organización. El sistema opera sobre una infraestructura de red interconectada mediante OSPF, integrando un servicio de autenticación y validación de tokens de sesión mediante FastAPI.

### Funcionalidades Principales
* **Arquitectura Cliente-Servidor:** Desacoplamiento total entre el cliente y el servidor mediante peticiones TCP/HTTP.
* **Gestión de Correos:** Redacción, envío, consulta de bandejas de entrada y salida, lectura con actualización de estado y eliminación de mensajes.
* **Seguridad y Autenticación:** Intercepción y validación de tokens de sesión emitidos por FastAPI en cada transacción.
* **Modularidad y POO:** Aplicación de principios de Programación Orientada a Objetos en Go como estructuras, encapsulamiento, composición y polimorfismo mediante interfaces para el repositorio de datos.
* **Concurrencia:** Atención concurrente y segura de múltiples clientes mediante el uso de goroutines y canales.

## Tablero de seguimiento de tareas

| Por Hacer (To Do) | En Proceso (In Progress) | Completado (Done) |
| :--- | :--- | :--- |
| Sin tareas pendientes (Proyecto Fase 4 finalizado) | - Sin trabajos en proceso | - Selección del sistema de correos internos y análisis del problema (Camila Paucar)<br>- Diseño de casos de uso, flujos de mensajería y modelo de datos con FastAPI (Camila Paucar)<br>- Redacción de requisitos funcionales y no funcionales (Santiago Lucina)<br>- Elaboración del cronograma, diagrama de Gantt y configuración inicial del repositorio (Pamela Toapanta)<br>- Definición de actores, roles, consideraciones éticas y diagrama de clases UML actualizado (Equipo)<br>- Implementación de persistencia cifrada (AES-256-GCM), concurrencia y pruebas unitarias en Go (Camila Paucar)<br>- Despliegue y ejecución cliente-servidor en dos equipos físicos en red LAN (Santiago Lucina y Pamela Toapanta)<br>- Desarrollo e integración de clientes CLI (`cmd/client`) e interfaz gráfica web (`cmd/gui`) (Pamela Toapanta) |

## Video Explicativo
* https://drive.google.com/file/d/1fxkeK9a3nD_wC4BHaLp9tCqehMOz-OfU/view?usp=sharing

## Entregables por Fase
* **Fase 3 POO:** [Fase3_POO_Grupo_7.pdf](docs/Fase3_POO_Grupo_7.pdf)
* **Fase 4 POO:** [Fase4_POO_Grupo7(3).pdf](docs/Fase4_POO_Grupo7(3).pdf)
* **Interfaz POO:** [Interfaz_POO_Grupo7.pdf](docs/Interfaz_POO_Grupo7.pdf)
## Estructura de Carpetas del Proyecto


```text
PROYECTO-INTEGRADOR/
├── app-go/
│   ├── cmd/
│   │   ├── client/
│   │   │   └── main.go                  # Punto de entrada del cliente de consola
│   │   ├── gui/
│   │   │   ├── web/                     # Recursos estáticos (index.html, estilos.css, app.js)
│   │   │   ├── LEEME.md                 # Guía rápida de uso de la interfaz web
│   │   │   └── main.go                  # Punto de entrada del servidor web de la interfaz gráfica
│   │   └── server/
│   │       └── main.go                  # Punto de entrada del servidor concurrente de correos
│   ├── data/
│   │   └── correos.json                 # Almacenamiento persistente cifrado con AES-256-GCM
│   ├── internal/
│   │   ├── almacenamiento/
│   │   │   ├── repositorio_archivo.go   # Persistencia cifrada en disco y escritura atómica (.tmp)
│   │   │   └── repositorio.go           # Interfaz RepositorioCorreo y RepositorioMemoria
│   │   ├── config/
│   │   │   └── config.go                # Carga centralizada de variables de entorno
│   │   ├── dominio/
│   │   │   └── modelos.go               # Estructuras base (Usuario, Correo, SolicitudCorreo, RespuestaServidor)
│   │   ├── negocio/
│   │   │   ├── servicio_correo.go       # Reglas de negocio, control por roles y auditoría concurrente
│   │   │   └── servicio_correo_test.go  # Pruebas unitarias automatizadas del paquete negocio
│   │   ├── red/
│   │   │   ├── cliente/
│   │   │   │   └── cliente.go           # Lógica de comunicación HTTP del cliente
│   │   │   └── servidor/
│   │   │       └── servidor.go          # Servidor HTTP concurrente con goroutines y recover()
│   │   └── seguridad/
│   │       └── cliente_fastapi.go       # Cliente HTTP para validación de tokens contra FastAPI
│   ├── construir.bat                    # Script de compilación en Windows
│   ├── construir.sh                     # Script de compilación en Linux/macOS
│   └── go.mod                           # Definición del módulo y dependencias en Go
├── auth-service/
│   ├── app/
│   │   └── main.py                      # Rutas, políticas de contraseña y validación de usuarios en FastAPI
│   ├── tests/                           # Pruebas del servicio de autenticación
│   └── requirements.txt                 # Dependencias de Python (FastAPI, Uvicorn, bcrypt, etc.)
├── docs/
│   ├── Fase3_POO_Grupo_7.pdf            # Entregable técnico de la Fase 3
│   ├── Fase4_POO_Grupo7.pdf             # Entregable técnico final de la Fase 4
│   ├── Interfaz_POO_Grupo7.pdf          # Entregable de interfaz gráfica y correcciones de Fase 4
│   └── ...                              # Diagramas UML y entregables previos
├── .env.example                         # Plantilla única de variables de entorno para servidor y cliente
├── .gitignore                           # Exclusión de archivos sensibles (.env, binarios, datos locales)
├── LICENSE                              # Licencia del repositorio
└── README.md                            # Documentación general y guía de ejecución
```

## Arquitectura y Ejecución del Servidor (Go)
El servidor backend está estructurado modularmente dentro de `app-go/internal/`:

* `dominio/`: Estructuras base del sistema (`Usuario`, `Correo`, `SolicitudCorreo`, `RespuestaServidor`).
* `almacenamiento/`: Interfaz `RepositorioCorreo` con persistencia en memoria (`RepositorioMemoria`) y almacenamiento cifrado en disco mediante AES-256-GCM (`RepositorioArchivo` en `data/correos.json`).
* `negocio/`: Reglas de negocio, control de acceso por roles y auditoría concurrente (`ServicioCorreo`).
* `seguridad/`: Cliente HTTP (`ClienteFastAPI`) para autenticación y validación de tokens JWT contra el servicio en Python.
* `red/`: Servidor concurrente (`ServidorCorreo`) y clientes (`ConsolaCLI` e interfaz gráfica web en `cmd/gui`).

### Requisitos Previos
* Go 1.21 o superior.
* Python 3.10 o superior con FastAPI y Uvicorn instalados.
* Archivo `.env` configurado a partir de `.env.example` en la raíz del proyecto.

### Cómo Ejecutar el Servidor
1. Levantar el servicio de autenticación FastAPI (`auth-service`) en el puerto `8000`.

```bash
   cd auth-service
   pip install -r requirements.txt
   python -m uvicorn app.main:app --host 127.0.0.1 --port 8000
```

2. En otra terminal, ubicarse en `app-go` y ejecutar el servidor de correos:

```bash
cd app-go
go run ./cmd/server
```

### Cómo Ejecutar el Cliente

Instalación de dependencias del microservicio de autenticación:

```bash
cd auth-service
pip install -r requirements.txt
```
Con `auth-service` y `cmd/server` activos, ejecuta en `app-go`:

```bash
cd app-go
go run ./cmd/client   # Consola
go run ./cmd/gui      # Interfaz web
```

### Usuarios de Prueba
Regístralos previamente en `auth-service` (`POST /register` en `http://127.0.0.1:8000`):

* `camila.paucar` / `Clave#Segura2026`
* `pamela.toapanta` / `Usuario#Prueba2026`
* `santiago.lucina` / `Clave#Usuario2026`

### Variables de Entorno
Copia `.env.example` a `.env` en la raíz del proyecto antes de ejecutar:

* `SERVER_ADDR`: Dirección y puerto de escucha del servidor Go (`0.0.0.0:8080`).
* `CLIENT_SERVER_URL`: URL del servidor Go para los clientes (ej. `http://192.168.18.54:8080`).
* `AUTH_URL`: URL del servicio de autenticación FastAPI (`http://127.0.0.1:8000`).
* `DATA_FILE`: Ruta del almacenamiento cifrado (`data/correos.json`).
* `AUTH_TIMEOUT_SEG`: Tiempo máximo de espera hacia FastAPI en segundos.
* `DATA_ENCRYPTION_KEY`: Clave de 32 bytes para cifrado AES-256-GCM.
* `GUI_ADDR`: Dirección y puerto local donde se sirve la interfaz gráfica web (`127.0.0.1:9090`).

### Ejecución de Pruebas

```bash
cd app-go
go test -v ./...
```
### Mejoras tras pruebas con nuevos usuarios

En las pruebas de usabilidad, una persona externa al grupo preguntó cómo debía
escribirse el nombre de usuario y por qué no llevaba un dominio como el de un
correo comercial. Para resolverlo se agregó una guía visible en la interfaz:

- **Placeholder en el login:** el campo *Usuario* muestra el ejemplo
  `Ej.: alejandro.lopez97` mientras está vacío. El formato es
  `nombre.apellido` seguido de los dos últimos dígitos de la cédula, lo que
  permite distinguir a dos personas con el mismo nombre.
- **Placeholder y texto de ayuda en "Crear una cuenta":** el campo *Usuario nuevo*
  muestra el mismo ejemplo y, debajo, una línea fija que explica el formato.
  Está enlazada al campo con `aria-describedby` para que los lectores de pantalla
  también la lean.
- **Contraste del placeholder:** se definió su color en `estilos.css`
  (`input::placeholder`) con el mismo gris del texto secundario, para que se
  lea bien.
  
## Licencia
Este proyecto se distribuye bajo la **Licencia MIT**. Consulta el archivo [LICENSE](LICENSE) en la raíz del repositorio para conocer los términos completos de uso, modificación y distribución.

## Créditos
* **Librerías y herramientas utilizadas:**
  * **Lenguaje Go (Biblioteca estándar):** `net/http`, `encoding/json`, `crypto/aes`, `crypto/cipher`, `crypto/rand`, `sync`, `os`, `bufio` y `testing`.
  * **Python / FastAPI (`auth-service`):** `fastapi`, `uvicorn`, `pydantic`, `passlib` / `bcrypt` y `PyJWT` para la autenticación y validación de tokens de sesión.
  * **Interfaz gráfica web (`cmd/gui`):** HTML5, CSS3 y JavaScript estándar embebidos en el cliente local.
* **Uso de Inteligencia Artificial:** Se utilizó **Google Gemini** como herramienta de asistencia técnica y documental para:
  1. Revisión y depuración de concurrencia (`sync.Mutex`, `defer recover()`), persistencia cifrada AES-256-GCM y lectura de variables de entorno en Go.
  2. Validación de pruebas de conectividad cliente-servidor en red LAN y resolución de conflictos de sincronización en Git.
  3. Estructuración de tablas, verificación de formato APA 7.ª edición y redacción técnica del informe.
