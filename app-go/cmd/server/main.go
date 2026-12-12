package main

import (
	"bufio"
	"log"
	"os"
	"strings"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/almacenamiento"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/negocio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/red/servidor"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/seguridad"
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

func main() {
	cargarArchivoEnv(".env", "../.env", "../../.env")

	serverAddr := obtenerEnv("SERVER_ADDR", "0.0.0.0:8080")
	authURL := obtenerEnv("AUTH_URL", "http://127.0.0.1:8000")
	dataFile := obtenerEnv("DATA_FILE", "data/correos.json")

	repo, err := almacenamiento.NuevoRepositorioArchivo(dataFile)
	if err != nil {
		log.Fatalf("[ERROR] No se pudo inicializar el repositorio en %s: %v", dataFile, err)
	}

	auth := seguridad.NuevoClienteFastAPI(authURL)
	servicio := negocio.NuevoServicioCorreo(repo, auth)
	srv := servidor.NuevoServidorCorreo(serverAddr, servicio)

	log.Printf("[INFO] Servidor de Correos escuchando en %s | FastAPI en %s | Datos en %s", serverAddr, authURL, dataFile)
	log.Fatal(srv.Iniciar())
}