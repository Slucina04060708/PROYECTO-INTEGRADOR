// Interfaz gráfica de "Correos Internos (Go)".
//
// Las cuentas NO se crean desde esta interfaz: la gestión de cuentas y credenciales
// es exclusiva del servicio de autenticación FastAPI (exclusión del alcance, Fase 2/3 POO).
//
// Este programa NO reemplaza al cliente de consola (cmd/client): es una
// entrada adicional que reutiliza el mismo paquete internal/red/cliente, por
// lo que el token, el control de inactividad (C-02), los roles y todas las
// reglas del servidor se siguen aplicando exactamente igual.
//
// La interfaz (HTML/CSS/JS) va embebida en el ejecutable y se sirve solo en
// 127.0.0.1, de modo que no se instala nada adicional.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/red/cliente"
)

//go:embed web
var contenidoWeb embed.FS

// accionesPermitidas es la lista blanca de acciones que la interfaz puede
// reenviar al servidor de correo.
var accionesPermitidas = map[string]bool{
	"login": true, "enviar": true, "entrada": true, "salida": true,
	"leer": true, "eliminar": true, "ver_auditoria": true,
}

// respuestaGUI es lo que recibe el navegador. Nunca incluye el token de sesión,
// que permanece únicamente en memoria del proceso Go.
// versionGUI se imprime al arrancar para saber con certeza qué compilación está corriendo.
const versionGUI = "4 (sin registro de cuentas, comprobación de servicios al iniciar)"

type respuestaGUI struct {
	dominio.RespuestaServidor
	Autenticado bool   `json:"autenticado"`
	Usuario     string `json:"usuario"`
	RolActivo   string `json:"rol_activo"`
}

type pasarela struct {
	mu          sync.Mutex // el cliente no es seguro para uso concurrente
	cli         *cliente.ClienteCorreo
	hostPermiso string
}

func (p *pasarela) estado() respuestaGUI {
	return respuestaGUI{
		Autenticado: p.cli.TokenSesion != "",
		Usuario:     p.cli.UsuarioActivo,
		RolActivo:   p.cli.RolActivo,
	}
}

func escribirJSON(w http.ResponseWriter, estado int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(v)
}

// protegido valida Host/Origin y el tipo de contenido para que ninguna otra
// página abierta en el navegador pueda usar esta sesión local.
func (p *pasarela) protegido(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Sin caché: el navegador siempre carga la interfaz de la versión que está corriendo.
		w.Header().Set("Cache-Control", "no-store")
		hostNombre, _, errHost := net.SplitHostPort(r.Host)
		if errHost != nil {
			hostNombre = r.Host
		}
		if r.Host != p.hostPermiso &&
			!strings.HasSuffix(hostNombre, ".app.github.dev") &&
			!strings.HasSuffix(hostNombre, ".github.dev") {
			http.Error(w, "host no permitido", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			if origen := r.Header.Get("Origin"); origen != "" {
				u, err := url.Parse(origen)
				origNombre, _, errOrig := net.SplitHostPort(u.Host)
				if errOrig != nil {
					origNombre = u.Host
				}
				if err != nil || (u.Host != p.hostPermiso &&
					!strings.HasSuffix(origNombre, ".app.github.dev") &&
					!strings.HasSuffix(origNombre, ".github.dev")) {
					http.Error(w, "origen no permitido", http.StatusForbidden)
					return
				}
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				http.Error(w, "se requiere application/json", http.StatusUnsupportedMediaType)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		h(w, r)
	}
}

func (p *pasarela) manejarEstado(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e := p.estado()
	e.Exito, e.Codigo = true, 200
	escribirJSON(w, 200, e)
}

func (p *pasarela) manejarAPI(w http.ResponseWriter, r *http.Request) {
	var req dominio.SolicitudCorreo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, 400, respuestaGUI{RespuestaServidor: dominio.RespuestaServidor{Codigo: 400, Mensaje: "Solicitud no válida."}})
		return
	}
	if !accionesPermitidas[req.Accion] {
		escribirJSON(w, 400, respuestaGUI{RespuestaServidor: dominio.RespuestaServidor{Codigo: 400, Mensaje: "Acción no reconocida."}})
		return
	}
	// El token nunca viene del navegador: lo agrega el cliente Go desde memoria.
	req.Token = ""

	p.mu.Lock()
	defer p.mu.Unlock()
	res := p.cli.EnviarSolicitud(req)
	res.Token = ""
	if res.Codigo == 503 {
		// Detalle técnico solo para quien administra el equipo (la pantalla muestra un texto sencillo).
		log.Printf("[503] acción %q: %s (servidor de correo esperado en %s)", req.Accion, res.Mensaje, p.cli.URLServidor)
	}
	// Token vencido, revocado (sesión única, C-02) o inactividad: se cierra la sesión local
	// para que la interfaz vuelva al inicio de sesión, como indica el flujo de Fase 3.
	if req.Accion != "login" && res.Codigo == 401 {
		p.cli.TokenSesion, p.cli.UsuarioActivo, p.cli.RolActivo = "", "", ""
	}
	salida := respuestaGUI{RespuestaServidor: res}
	e := p.estado()
	salida.Autenticado, salida.Usuario, salida.RolActivo = e.Autenticado, e.Usuario, e.RolActivo
	escribirJSON(w, 200, salida)
}

func (p *pasarela) manejarSalir(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// Igual que la opción [0] del cliente de consola.
	p.cli.TokenSesion = ""
	p.cli.UsuarioActivo = ""
	p.cli.RolActivo = ""
	e := p.estado()
	e.Exito, e.Codigo, e.Mensaje = true, 200, "Sesión cerrada."
	escribirJSON(w, 200, e)
}

// comprobarServicio intenta abrir una conexión TCP y le dice a quien administra el equipo
// qué servicio falta, antes de que el usuario vea un error en pantalla.
func comprobarServicio(nombre, direccion, comoEncender string) {
	u, err := url.Parse(direccion)
	if err != nil || u.Host == "" {
		fmt.Printf("[AVISO] %s: la dirección %q no es válida.\n", nombre, direccion)
		return
	}
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "80")
	}
	conn, err := net.DialTimeout("tcp", host, 2*time.Second)
	if err != nil {
		fmt.Printf("[ERROR] %s NO responde en %s.\n        Enciéndalo con: %s\n", nombre, direccion, comoEncender)
		return
	}
	conn.Close()
	fmt.Printf("[OK] %s responde en %s\n", nombre, direccion)
}

func abrirNavegador(direccion string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", direccion)
	case "darwin":
		cmd = exec.Command("open", direccion)
	default:
		cmd = exec.Command("xdg-open", direccion)
	}
	if err := cmd.Start(); err != nil {
		log.Println("Abra manualmente esta dirección en su navegador:", direccion)
	}
}

func main() {
	dir := flag.String("dir", "127.0.0.1:9090", "dirección local donde se muestra la interfaz")
	srv := flag.String("servidor", "http://127.0.0.1:8080", "URL del servidor de correo (cmd/server)")
	auth := flag.String("auth", "http://127.0.0.1:8000", "URL del servicio de autenticación FastAPI (solo se usa para comprobar que esté encendido)")
	sinNavegador := flag.Bool("sin-navegador", false, "no abrir el navegador automáticamente")
	flag.Parse()

	host, _, err := net.SplitHostPort(*dir)
	if err != nil || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
		log.Fatal("Por seguridad, la interfaz solo puede escucharse en 127.0.0.1 / localhost")
	}

	p := &pasarela{cli: cliente.NuevoClienteCorreo(*srv), hostPermiso: *dir}

	estaticos, err := fs.Sub(contenidoWeb, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", p.protegido(http.FileServer(http.FS(estaticos)).ServeHTTP))
	mux.HandleFunc("/gui/estado", p.protegido(p.manejarEstado))
	mux.HandleFunc("/gui/api", p.protegido(p.manejarAPI))
	mux.HandleFunc("/gui/salir", p.protegido(p.manejarSalir))

	ln, err := net.Listen("tcp", *dir)
	if err != nil {
		log.Fatalf("No se pudo abrir %s: %v", *dir, err)
	}
	direccion := "http://" + *dir
	fmt.Println("Correos Internos (Go) - interfaz gráfica, versión", versionGUI)
	fmt.Println("Dirección:", direccion)
	fmt.Println("Servidor de correo:", *srv)
	comprobarServicio("Servicio de autenticación", *auth, "en la carpeta auth-service:  python -m uvicorn app.main:app --port 8000")
	comprobarServicio("Servidor de correo", *srv, "en la carpeta app-go:  go run ./cmd/server")
	fmt.Println("Presione Ctrl+C para cerrar.")
	if !*sinNavegador {
		go func() { time.Sleep(300 * time.Millisecond); abrirNavegador(direccion) }()
	}
	log.Fatal((&http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}).Serve(ln))
}
