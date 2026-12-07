# PROYECTO-INTEGRADOR
## Integrantes del Equipo
* Camila Isabel Paucar Guaranda
* Santiago Alejandro Lucina Mena
* Pamela Stefania Toapanta Pila

## Descripción del Proyecto
Este proyecto consiste en el diseño e implementación de una aplicación cliente-servidor desarrollada modularmente en *Go* para la gestión de correos electrónicos internos entre dos sedes de una organización. El sistema opera sobre una infraestructura de red interconectada mediante *OSPF*, integrando un servicio de autenticación y validación de tokens de sesión mediante *FastAPI*.

## Funcionalidades Principales:
* **Arquitectura Cliente-Servidor:** Desacoplamiento total entre el cliente y el servidor mediante peticiones TCP/HTTP.
* **Gestión de Correos:** Redacción, envío, consulta de bandejas de entrada y salida, lectura con actualización de estado y eliminación de mensajes.
* **Seguridad y Autenticación:** Intercepción y validación de tokens de sesión emitidos por FastAPI en cada transacción.
* **Modularidad y POO:** Aplicación de principios de Programación Orientada a Objetos en *Go* como estructuras, encapsulamiento, composición y polimorfismo mediante interfaces para el repositorio de datos.
* **Concurrencia:** Atención concurrente y segura de múltiples clientes mediante el uso de *goroutines* y canales.
## Tablero de seguimiento de tareas
| Por Hacer (To Do) | En Proceso (In Progress) | Completado (Done) |
| :--- | :--- | :--- |
| - Diseño de casos de uso y flujos de mensajería (Camila Paucar)<br><br>- Definición del modelo de datos e integración con FastAPI (Camila Paucar)<br><br>- Implementación de la persistencia de datos en Go (Santiago Lucina)<br><br>- Pruebas de concurrencia mediante goroutines y canales (Santiago Lucina) | - Configuración del repositorio Git inicial con README, licencia y tablero (Pamela Toapanta)<br><br>- Despliegue de la infraestructura de red en dos sedes con OpenWrt, OSPF y VLANs (Pamela Toapanta)<br><br>- Modelado de POO en Go, structs y composición (Santiago Lucina) | - Selección del sistema de correos internos y análisis del problema (Camila Paucar)<br><br>- Redacción de los requisitos funcionales de software (Santiago Lucina)<br><br>- Elaboración del cronograma y diagrama de Gantt (Pamela Toapanta)<br><br>- Definición de actores, roles y consideraciones éticas (Equipo)<br><br>- Creación del diagrama de clases UML preliminar (Equipo) |

## Video Explicativo:
https://drive.google.com/file/d/1fxkeK9a3nD_wC4BHaLp9tCqehMOz-OfU/view?usp=sharing

## Fase 3
-Fase 3_POO: https://drive.google.com/file/d/1-c-NxG_Ft8bFMtjgA_O3_mFTx7bPAO8c/view?usp=sharing 

## Arquitectura y Ejecución del Servidor (Go)
El servidor backend está estructurado modularmente dentro de `app-go/internal/`:
- **`dominio/`**: Estructuras base del sistema (`Usuario`, `Correo`, `SolicitudCorreo`, `RespuestaServidor`).
- **`almacenamiento/`**: Interfaz `RepositorioCorreo` con persistencia en memoria (`RepositorioMemoria`) y almacenamiento cifrado en disco mediante AES-256-GCM (`RepositorioArchivo` en `data/correos.json`).
- **`negocio/`**: Reglas de negocio, control de acceso por roles y auditoría concurrente (`ServicioCorreo`).
- **`seguridad/`**: Cliente HTTP (`ClienteFastAPI`) para autenticación y validación de tokens JWT contra el servicio en Python.
- **`red/`**: Servidor concurrente (`ServidorCorreo`) y clientes (`ConsolaCLI` e interfaz gráfica web en `cmd/gui`).

### Requisitos Previos
- **Go** 1.21 o superior.
- **Python** 3.10 o superior con **FastAPI** y **Uvicorn** instalados.
- Archivo `.env` configurado a partir de `.env.example` en la raíz del proyecto.

### Cómo Ejecutar el Servidor
1. Levantar el servicio de autenticación FastAPI (`auth-service`) en el puerto `8000`.
2. En otra terminal, ubicarse en `app-go` y ejecutar el servidor de correos:
```bash
cd app-go
go run ./cmd/server
```
## Variables de Entorno
Copia `.env.example` a `.env` en la raíz del proyecto antes de ejecutar:
* `SERVER_ADDR`: Dirección y puerto de escucha del servidor Go (`0.0.0.0:8080`).
* `SERVER_URL`: URL del servidor Go para los clientes (ej. `http://192.168.18.54:8080`).
* `AUTH_URL`: URL del servicio de autenticación FastAPI (`http://127.0.0.1:8000`).
* `DATA_FILE`: Ruta del almacenamiento cifrado (`data/correos.json`).
* `AUTH_TIMEOUT_SEG`: Tiempo máximo de espera hacia FastAPI en segundos.
* `DATA_ENCRYPTION_KEY`: Clave de 32 bytes para cifrado `AES-256-GCM`.

## Ejecución de Pruebas
```bash
cd app-go
go test -v ./...

## Fase 4
-Fase 4_POO: