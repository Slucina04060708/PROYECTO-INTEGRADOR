// Package config reúne en un solo lugar las direcciones y rutas que antes estaban
// escritas dentro del código. Cada valor se lee de una variable de entorno; si no existe,
// se busca en un archivo .env (copie .env.example) y, por último, se usa un valor por
// defecto pensado para ejecutar todo en un solo equipo.
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Configuracion agrupa los parámetros externos para el servidor, el cliente de consola y la interfaz web.
type Configuracion struct {
	ServidorDireccion string
	ServidorURL       string
	FastAPIURL        string
	AuthTimeoutSeg    int
	Almacenamiento    string
	DatosRuta         string
	ClaveCifrado      string
	GUIDireccion      string
	GUICertificado    string
	GUIClave          string
}

// Cargar lee .env y devuelve la configuración unificada.
func Cargar() Configuracion {
	cargarArchivoEnv(".env")
	cargarArchivoEnv(filepath.Join("..", ".env"))
	if exe, err := os.Executable(); err == nil {
		cargarArchivoEnv(filepath.Join(filepath.Dir(exe), ".env"))
	}

	timeout := 3
	if v := valor("AUTH_TIMEOUT_SEG", ""); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			timeout = parsed
		}
	}

	return Configuracion{
		ServidorDireccion: primerValor("0.0.0.0:8080", "SERVER_ADDR", "SERVIDOR_DIRECCION"),
		ServidorURL:       strings.TrimRight(primerValor("http://127.0.0.1:8080", "CLIENT_SERVER_URL", "SERVIDOR_URL"), "/"),
		FastAPIURL:        strings.TrimRight(primerValor("http://127.0.0.1:8000", "AUTH_URL", "FASTAPI_URL"), "/"),
		AuthTimeoutSeg:    timeout,
		Almacenamiento:    strings.ToLower(valor("ALMACENAMIENTO", "archivo")),
		DatosRuta:         primerValor(filepath.Join("data", "correos.json"), "DATA_FILE", "DATOS_RUTA"),
		ClaveCifrado:      valor("DATA_ENCRYPTION_KEY", "CLAVE_POR_DEFECTO_32_BYTES_2026!"),
		GUIDireccion:      primerValor("127.0.0.1:9090", "GUI_ADDR", "GUI_DIRECCION"),
		GUICertificado:    valor("GUI_TLS_CERT", ""),
		GUIClave:          valor("GUI_TLS_KEY", ""),
	}
}

func primerValor(porDefecto string, claves ...string) string {
	for _, k := range claves {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return porDefecto
}

func valor(clave, porDefecto string) string {
	if v := strings.TrimSpace(os.Getenv(clave)); v != "" {
		return v
	}
	return porDefecto
}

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
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, existe := os.LookupEnv(k); !existe && k != "" {
			_ = os.Setenv(k, v)
		}
	}
}