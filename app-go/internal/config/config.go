// Package config reúne en un solo lugar las direcciones y rutas que antes estaban
// escritas dentro del código. Cada valor se lee de una variable de entorno; si no existe,
// se busca en un archivo .env (copie .env.example) y, por último, se usa un valor por
// defecto pensado para ejecutar todo en un solo equipo.
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Configuracion agrupa los valores que usan el servidor, el cliente de consola y la interfaz gráfica.
type Configuracion struct {
	ServidorDireccion string // dirección donde escucha el servidor de correo (ej. ":8080")
	ServidorURL       string // URL con la que los clientes encuentran al servidor de correo
	FastAPIURL        string // URL del servicio de autenticación FastAPI
	Almacenamiento    string // "archivo" (los correos sobreviven a un reinicio) o "memoria"
	DatosRuta         string // archivo JSON donde se guardan los correos
	GUIDireccion      string // dirección de la interfaz gráfica (ej. "127.0.0.1:9090" o "0.0.0.0:9090")
	GUICertificado    string // opcional: certificado TLS para servir la interfaz por HTTPS
	GUIClave          string // opcional: llave privada del certificado
}

// Cargar lee el archivo .env (si existe) y devuelve la configuración final.
// Las variables de entorno ya definidas siempre tienen prioridad sobre el .env.
func Cargar() Configuracion {
	cargarArchivoEnv(".env")
	if exe, err := os.Executable(); err == nil {
		cargarArchivoEnv(filepath.Join(filepath.Dir(exe), ".env"))
	}
	return Configuracion{
		ServidorDireccion: valor("SERVIDOR_DIRECCION", ":8080"),
		ServidorURL:       strings.TrimRight(valor("SERVIDOR_URL", "http://127.0.0.1:8080"), "/"),
		FastAPIURL:        strings.TrimRight(valor("FASTAPI_URL", "http://127.0.0.1:8000"), "/"),
		Almacenamiento:    strings.ToLower(valor("ALMACENAMIENTO", "archivo")),
		DatosRuta:         valor("DATOS_RUTA", filepath.Join("datos", "correos.json")),
		GUIDireccion:      valor("GUI_DIRECCION", "127.0.0.1:9090"),
		GUICertificado:    valor("GUI_TLS_CERT", ""),
		GUIClave:          valor("GUI_TLS_KEY", ""),
	}
}

func valor(clave, porDefecto string) string {
	if v := strings.TrimSpace(os.Getenv(clave)); v != "" {
		return v
	}
	return porDefecto
}

// cargarArchivoEnv define como variables de entorno las líneas CLAVE=valor del archivo,
// sin pisar las que ya existan. Ignora comentarios (#) y líneas vacías.
func cargarArchivoEnv(ruta string) {
	f, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		if _, existe := os.LookupEnv(k); !existe && k != "" {
			os.Setenv(k, v)
		}
	}
}
