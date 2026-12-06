package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/red/cliente"
)

func cargarArchivoEnv(rutas ...string) {
	for _, ruta := range rutas {
		archivo, err := os.Open(ruta)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(archivo)
		for scanner.Scan() {
			linea := strings.TrimSpace(scanner.Text())
			if linea == "" || strings.HasPrefix(linea, "#") {
				continue
			}
			partes := strings.SplitN(linea, "=", 2)
			if len(partes) == 2 && os.Getenv(partes[0]) == "" {
				_ = os.Setenv(strings.TrimSpace(partes[0]), strings.TrimSpace(partes[1]))
			}
		}
		_ = archivo.Close()
		break
	}
}

func obtenerEnv(clave, porDefecto string) string {
	if valor := strings.TrimSpace(os.Getenv(clave)); valor != "" {
		return valor
	}
	return porDefecto
}

func leerLinea(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func registrarEnFastAPI(authURL, usuario, password, rol string) {
	if usuario == "" || password == "" || rol == "" {
		fmt.Println("[ERROR] Todos los campos (usuario, contraseña y rol) son obligatorios.")
		return
	}
	body, err := json.Marshal(map[string]string{
		"usuario":  usuario,
		"password": password,
		"rol":      rol,
	})
	if err != nil {
		fmt.Println("[ERROR] No se pudieron procesar los datos del formulario.")
		return
	}

	httpClient := &http.Client{Timeout: 3 * time.Second}
	resp, err := httpClient.Post(authURL+"/register", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("[ERROR 503] Servicio FastAPI no disponible. Verifique que esté encendido e intente más tarde.")
		return
	}
	defer resp.Body.Close()

	var res map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&res)

	if resp.StatusCode == 200 {
		fmt.Printf("[OK 200] %v (Rol: %v)\n", res["mensaje"], res["rol"])
	} else {
		fmt.Printf("[ERROR %d] %v\n", resp.StatusCode, res["detail"])
	}
}

func main() {
	cargarArchivoEnv(".env", "../.env")

	serverURL := obtenerEnv("CLIENT_SERVER_URL", "http://127.0.0.1:8080")
	authURL := obtenerEnv("AUTH_URL", "http://127.0.0.1:8000")

	cli := cliente.NuevoClienteCorreo(serverURL)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		if cli.TokenSesion == "" {
			fmt.Println("\n==========================================")
			fmt.Println(" SISTEMA DE CORREOS INTERNOS | ACCESO")
			fmt.Printf(" Servidor: %s\n", serverURL)
			fmt.Println("==========================================")
			fmt.Println("[1] Iniciar sesión")
			fmt.Println("[2] Registrar nuevo usuario")
			fmt.Println("[0] Salir")
			opcionInicio := leerLinea(scanner, "> Seleccione opción: ")

			switch opcionInicio {
			case "0":
				fmt.Println("Saliendo del sistema...")
				return
			case "2":
				fmt.Println("\n--- REGISTRO DE USUARIO (Política C-01) ---")
				usr := leerLinea(scanner, "Nuevo usuario: ")
				pwd := leerLinea(scanner, "Contraseña: ")
				rol := leerLinea(scanner, "Rol (operativo / administrativo / supervisor): ")
				registrarEnFastAPI(authURL, usr, pwd, rol)
			case "1":
				usr := leerLinea(scanner, "Usuario: ")
				pwd := leerLinea(scanner, "Contraseña: ")
				if usr == "" || pwd == "" {
					fmt.Println("[ERROR] Complete usuario y contraseña.")
					continue
				}
				res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "login", Usuario: usr, Password: pwd})
				if res.Exito {
					fmt.Printf("[OK] %s | Rol: %s | Token asignado en memoria.\n", res.Mensaje, res.Rol)
				} else {
					fmt.Printf("[ERROR %d] %s\n", res.Codigo, res.Mensaje)
				}
			default:
				fmt.Println("[ERROR] Opción inválida. Ingrese 1, 2 o 0.")
			}
			continue
		}

		fmt.Printf("\n--- USUARIO: %s (%s) | SESIÓN: [ACTIVA] ---\n", cli.UsuarioActivo, cli.RolActivo)
		fmt.Println("[1] Redactar y enviar correo")
		fmt.Println("[2] Consultar bandeja de entrada")
		fmt.Println("[3] Consultar bandeja de salida")
		fmt.Println("[4] Leer correo por ID (ej. MSG-001)")
		fmt.Println("[5] Eliminar correo por ID")
		fmt.Println("[6] Panel de Auditoría (Solo Supervisor)")
		fmt.Println("[0] Cerrar sesión")
		op := leerLinea(scanner, "> Seleccione opción: ")

		switch op {
		case "1":
			para := leerLinea(scanner, "Para: ")
			asunto := leerLinea(scanner, "Asunto: ")
			cuerpo := leerLinea(scanner, "Cuerpo: ")
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{
				Accion: "enviar",
				Correo: dominio.Correo{Destinatario: para, Asunto: asunto, Cuerpo: cuerpo},
			})
			fmt.Printf("[%d] %s\n", res.Codigo, res.Mensaje)
		case "2":
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "entrada"})
			if !res.Exito {
				fmt.Printf("[ERROR %d] %s\n", res.Codigo, res.Mensaje)
				continue
			}
			if len(res.Correos) == 0 {
				fmt.Println("[INFO] No hay mensajes en la bandeja de entrada.")
				continue
			}
			for _, m := range res.Correos {
				est := "NO LEÍDO"
				if m.Leido {
					est = "LEÍDO"
				}
				fmt.Printf("- %s | [%s] | De: %s | Asunto: %s\n", m.ID, est, m.Remitente, m.Asunto)
			}
		case "3":
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "salida"})
			if !res.Exito {
				fmt.Printf("[ERROR %d] %s\n", res.Codigo, res.Mensaje)
				continue
			}
			if len(res.Correos) == 0 {
				fmt.Println("[INFO] No hay mensajes en la bandeja de salida.")
				continue
			}
			for _, m := range res.Correos {
				fmt.Printf("- %s | Para: %s | Asunto: %s\n", m.ID, m.Destinatario, m.Asunto)
			}
		case "4":
			id := leerLinea(scanner, "ID del correo: ")
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "leer", IDCorreo: id})
			if res.Exito && res.Correo != nil {
				fmt.Printf("\nDe: %s | Para: %s\nAsunto: %s\nCuerpo: %s\n", res.Correo.Remitente, res.Correo.Destinatario, res.Correo.Asunto, res.Correo.Cuerpo)
			} else {
				fmt.Printf("[ERROR %d] %s\n", res.Codigo, res.Mensaje)
			}
		case "5":
			id := leerLinea(scanner, "ID del correo a eliminar: ")
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "eliminar", IDCorreo: id})
			fmt.Printf("[%d] %s\n", res.Codigo, res.Mensaje)
		case "6":
			res := cli.EnviarSolicitud(dominio.SolicitudCorreo{Accion: "ver_auditoria"})
			fmt.Printf("[%d] %s\n", res.Codigo, res.Mensaje)
		case "0":
			cli.TokenSesion = ""
			cli.UsuarioActivo = ""
			cli.RolActivo = ""
			fmt.Println("[OK] Sesión cerrada.")
		default:
			fmt.Println("[ERROR] Opción inválida. Ingrese un número del 0 al 6.")
		}
	}
}