// Interfaz gráfica web de "Correos Internos (Go)".
//
// Es un tercer programa (junto a cmd/server y cmd/client) que sirve la interfaz HTML/CSS/JS
// embebida en el ejecutable y la conecta con el servidor de correo usando el mismo paquete
// internal/red/cliente. Cada navegador que se conecta recibe su propia sesión (cookie
// HttpOnly), de modo que varias personas pueden usarla a la vez desde distintos equipos
// abriendo un enlace http(s)://IP:puerto. El token de FastAPI nunca llega al navegador.
//
// Igual que el cliente de consola (cmd/client), permite iniciar sesión y registrar usuarios nuevos.
// Las cuentas y sus contraseñas las sigue guardando únicamente el servicio FastAPI (política C-01
// y hash bcrypt): esta interfaz solo reenvía la solicitud a su ruta /register y no guarda nada.
package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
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

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/config"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/red/cliente"
)

//go:embed web
var contenidoWeb embed.FS

// versionGUI se imprime al arrancar para saber con certeza qué compilación está corriendo.
const versionGUI = "7 (v6 + registro de usuarios, cierre por inactividad real, bitácora de auditoría)"

const (
	nombreCookie     = "correos_sid"
	maxSesiones      = 1000
	sesionInactivaMx = 30 * time.Minute
	// inactividadSesion es el límite C-02 (el mismo que usa internal/red/cliente): pasado este
	// tiempo sin acciones del usuario, la sesión ya no se puede prolongar y debe iniciarse otra.
	inactividadSesion = 10 * time.Minute
)

// rolesRegistro son los roles que el cliente de consola ofrece al registrar (y que FastAPI recibe).
var rolesRegistro = map[string]bool{"operativo": true, "administrativo": true, "supervisor": true}

// clienteFastAPI tiene tiempo de espera para que un FastAPI caído no deje colgada la pantalla.
var clienteFastAPI = &http.Client{Timeout: 5 * time.Second}

// accionesPermitidas es la lista blanca de acciones que la interfaz puede reenviar al servidor.
var accionesPermitidas = map[string]bool{
	"login": true, "enviar": true, "entrada": true, "salida": true,
	"leer": true, "eliminar": true, "ver_auditoria": true,
}

// respuestaGUI es lo que recibe el navegador. Nunca incluye el token de sesión.
type respuestaGUI struct {
	dominio.RespuestaServidor
	Autenticado bool   `json:"autenticado"`
	Usuario     string `json:"usuario"`
	RolActivo   string `json:"rol_activo"`
}

// sesion es el estado de UN navegador: su propio cliente (token, usuario, inactividad).
type sesion struct {
	mu        sync.Mutex // el cliente no es seguro para uso concurrente
	cli       *cliente.ClienteCorreo
	ultimoUso time.Time
}

func (s *sesion) estado() respuestaGUI {
	return respuestaGUI{Autenticado: s.cli.TokenSesion != "", Usuario: s.cli.UsuarioActivo, RolActivo: s.cli.RolActivo}
}

type pasarela struct {
	mu          sync.Mutex
	sesiones    map[string]*sesion
	urlServidor string
	urlFastAPI  string // para registrar usuarios (POST /register)
	seguro      bool   // true si se sirve por HTTPS (cookie Secure)
}

func nuevoID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // sin aleatoriedad segura no se debe continuar
	}
	return hex.EncodeToString(b)
}

// sesionDe devuelve la sesión del navegador que hace la petición, creándola si es nueva.
func (p *pasarela) sesionDe(w http.ResponseWriter, r *http.Request) (*sesion, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, err := r.Cookie(nombreCookie); err == nil {
		if s, ok := p.sesiones[c.Value]; ok {
			s.ultimoUso = time.Now()
			return s, true
		}
	}
	if len(p.sesiones) >= maxSesiones {
		p.purgarLocked()
		if len(p.sesiones) >= maxSesiones {
			return nil, false
		}
	}
	id := nuevoID()
	s := &sesion{cli: cliente.NuevoClienteCorreo(p.urlServidor), ultimoUso: time.Now()}
	p.sesiones[id] = s
	http.SetCookie(w, &http.Cookie{Name: nombreCookie, Value: id, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: p.seguro})
	return s, true
}

func (p *pasarela) purgarLocked() {
	for id, s := range p.sesiones {
		if time.Since(s.ultimoUso) > sesionInactivaMx {
			delete(p.sesiones, id)
		}
	}
}

func (p *pasarela) limpiadora() {
	for range time.Tick(time.Minute) {
		p.mu.Lock()
		p.purgarLocked()
		p.mu.Unlock()
	}
}

func escribirJSON(w http.ResponseWriter, estado int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(v)
}

func errorGUI(w http.ResponseWriter, codigo int, msg string) {
	escribirJSON(w, 200, respuestaGUI{RespuestaServidor: dominio.RespuestaServidor{Codigo: codigo, Mensaje: msg}})
}

// protegido aplica cabeceras de seguridad y valida que las peticiones POST vengan de esta
// misma página (Origin = Host) y sean JSON, para que otra web no pueda usar la sesión.
func (p *pasarela) protegido(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cab := w.Header()
		cab.Set("Cache-Control", "no-store")
		cab.Set("X-Content-Type-Options", "nosniff")
		cab.Set("Referrer-Policy", "no-referrer")
		cab.Set("X-Frame-Options", "DENY")
		cab.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if r.Method == http.MethodPost {
			if origen := r.Header.Get("Origin"); origen != "" {
				u, err := url.Parse(origen)
				// Detrás de un proxy o túnel (Codespaces, dev tunnels, nginx) el Host original llega en
				// X-Forwarded-Host. Un sitio ajeno no puede fijar esa cabecera desde el navegador sin
				// un permiso previo (CORS), que esta interfaz nunca concede.
				if err != nil || (u.Host != r.Host && u.Host != r.Header.Get("X-Forwarded-Host")) {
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
	s, ok := p.sesionDe(w, r)
	if !ok {
		errorGUI(w, 503, "Hay demasiados usuarios conectados. Intente nuevamente en unos minutos.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.estado()
	e.Exito, e.Codigo = true, 200
	escribirJSON(w, 200, e)
}

func (p *pasarela) manejarAPI(w http.ResponseWriter, r *http.Request) {
	var req dominio.SolicitudCorreo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorGUI(w, 400, "Solicitud no válida.")
		return
	}
	if !accionesPermitidas[req.Accion] {
		errorGUI(w, 400, "Acción no reconocida.")
		return
	}
	s, ok := p.sesionDe(w, r)
	if !ok {
		errorGUI(w, 503, "Hay demasiados usuarios conectados. Intente nuevamente en unos minutos.")
		return
	}
	req.Token = "" // el token nunca viene del navegador: lo agrega el cliente Go desde memoria

	s.mu.Lock()
	defer s.mu.Unlock()
	res := s.cli.EnviarSolicitud(req)
	res.Token = ""
	if res.Codigo == 503 {
		// Detalle técnico solo para quien administra el equipo (la pantalla muestra un texto sencillo).
		log.Printf("[503] acción %q: %s (servidor de correo esperado en %s)", req.Accion, res.Mensaje, p.urlServidor)
	}
	// Token vencido, revocado (sesión única, C-02) o inactividad: se cierra la sesión local
	// para que la interfaz vuelva al inicio de sesión, como indica el flujo de Fase 3.
	if req.Accion != "login" && res.Codigo == 401 {
		s.cli.TokenSesion, s.cli.UsuarioActivo, s.cli.RolActivo = "", "", ""
	}
	salida := respuestaGUI{RespuestaServidor: res}
	e := s.estado()
	salida.Autenticado, salida.Usuario, salida.RolActivo = e.Autenticado, e.Usuario, e.RolActivo
	escribirJSON(w, 200, salida)
}

func (p *pasarela) manejarSalir(w http.ResponseWriter, r *http.Request) {
	s, ok := p.sesionDe(w, r)
	if !ok {
		errorGUI(w, 503, "Hay demasiados usuarios conectados. Intente nuevamente en unos minutos.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Igual que la opción [0] del cliente de consola.
	s.cli.TokenSesion, s.cli.UsuarioActivo, s.cli.RolActivo = "", "", ""
	e := s.estado()
	e.Exito, e.Codigo, e.Mensaje = true, 200, "Sesión cerrada."
	escribirJSON(w, 200, e)
}

// manejarActividad prolonga la sesión SOLO cuando el navegador avisa de una acción real del
// usuario (teclado, clic, desplazamiento). No es una actualización automática: si pasaron más de
// 10 minutos sin acciones la sesión no se revive (la siguiente petición devolverá 401, C-02).
func (p *pasarela) manejarActividad(w http.ResponseWriter, r *http.Request) {
	s, ok := p.sesionDe(w, r)
	if !ok {
		errorGUI(w, 503, "Hay demasiados usuarios conectados. Intente nuevamente en unos minutos.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cli.TokenSesion != "" && time.Since(s.cli.UltimaActividad) <= inactividadSesion {
		s.cli.UltimaActividad = time.Now()
	}
	e := s.estado()
	e.Exito, e.Codigo = true, 200
	escribirJSON(w, 200, e)
}

// manejarRegistro equivale a la opción [2] "Registrar nuevo usuario" del cliente de consola:
// reenvía usuario, contraseña y rol a FastAPI (/register), que aplica la política C-01 y guarda
// el hash. Esta interfaz no conserva la contraseña ni crea sesión: después hay que iniciar sesión.
func (p *pasarela) manejarRegistro(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Usuario  string `json:"usuario"`
		Password string `json:"password"`
		Rol      string `json:"rol"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorGUI(w, 400, "Solicitud no válida.")
		return
	}
	req.Usuario = strings.TrimSpace(req.Usuario)
	if req.Usuario == "" || req.Password == "" {
		errorGUI(w, 400, "Complete el usuario y la contraseña.")
		return
	}
	if !rolesRegistro[req.Rol] {
		errorGUI(w, 400, "Elija un rol válido (operativo, administrativo o supervisor).")
		return
	}
	cuerpo, _ := json.Marshal(map[string]string{"usuario": req.Usuario, "password": req.Password, "rol": req.Rol})
	resp, err := clienteFastAPI.Post(p.urlFastAPI+"/register", "application/json", bytes.NewReader(cuerpo))
	if err != nil {
		log.Printf("[503] registro de %q: %v (FastAPI esperado en %s)", req.Usuario, err, p.urlFastAPI)
		errorGUI(w, 503, "Servicio FastAPI no disponible")
		return
	}
	defer resp.Body.Close()
	var res map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&res)
	if resp.StatusCode == http.StatusOK {
		mensaje, _ := res["mensaje"].(string)
		rol, _ := res["rol"].(string)
		escribirJSON(w, 200, respuestaGUI{RespuestaServidor: dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: mensaje, Rol: rol}})
		return
	}
	detalle, _ := res["detail"].(string)
	if detalle == "" {
		detalle = "No se pudo crear la cuenta."
	}
	errorGUI(w, resp.StatusCode, detalle)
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

// direccionesDeRed lista las IP de este equipo para que otros puedan abrir el enlace.
func direccionesDeRed() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
			ips = append(ips, ipn.IP.String())
		}
	}
	return ips
}

func main() {
	cfg := config.Cargar()
	dir := flag.String("dir", cfg.GUIDireccion, "dirección donde se sirve la interfaz (variable GUI_DIRECCION). Use 0.0.0.0:9090 para abrirla desde otros equipos")
	srv := flag.String("servidor", cfg.ServidorURL, "URL del servidor de correo (variable SERVIDOR_URL)")
	auth := flag.String("auth", cfg.FastAPIURL, "URL de FastAPI (variable FASTAPI_URL; se usa para registrar usuarios y para comprobar que esté encendido)")
	sinNavegador := flag.Bool("sin-navegador", false, "no abrir el navegador automáticamente")
	flag.Parse()

	host, puerto, err := net.SplitHostPort(*dir)
	if err != nil {
		log.Fatalf("GUI_DIRECCION no es válida (%q): use el formato IP:puerto, por ejemplo 127.0.0.1:9090", *dir)
	}
	conTLS := cfg.GUICertificado != "" && cfg.GUIClave != ""
	esquema := "http"
	if conTLS {
		esquema = "https"
	}

	p := &pasarela{sesiones: map[string]*sesion{}, urlServidor: *srv, urlFastAPI: strings.TrimRight(*auth, "/"), seguro: conTLS}
	go p.limpiadora()

	estaticos, err := fs.Sub(contenidoWeb, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", p.protegido(http.FileServer(http.FS(estaticos)).ServeHTTP))
	mux.HandleFunc("/gui/estado", p.protegido(p.manejarEstado))
	mux.HandleFunc("/gui/api", p.protegido(p.manejarAPI))
	mux.HandleFunc("/gui/salir", p.protegido(p.manejarSalir))
	mux.HandleFunc("/gui/registrar", p.protegido(p.manejarRegistro))
	mux.HandleFunc("/gui/actividad", p.protegido(p.manejarActividad))

	ln, err := net.Listen("tcp", *dir)
	if err != nil {
		log.Fatalf("No se pudo abrir %s: %v\n"+
			"Si dice que el puerto ya está en uso, probablemente la interfaz ya está corriendo en otra ventana: ciérrela (Ctrl+C) o cambie GUI_DIRECCION.", *dir, err)
	}

	escuchaEnTodas := host == "" || host == "0.0.0.0" || host == "::" || host == "[::]"
	soloEsteEquipo := host == "127.0.0.1" || host == "localhost" || host == "::1"
	fmt.Println("Correos Internos (Go) - interfaz gráfica, versión", versionGUI)
	fmt.Printf("Abra en este equipo: %s://localhost:%s\n", esquema, puerto)
	if escuchaEnTodas {
		for _, ip := range direccionesDeRed() {
			fmt.Printf("Desde otros equipos de la red: %s://%s:%s\n", esquema, ip, puerto)
		}
	}
	if !soloEsteEquipo && !conTLS {
		fmt.Println("[AVISO] La interfaz es accesible desde la red SIN HTTPS: la contraseña viaja sin cifrar.")
		fmt.Println("        Úsela solo en una red de confianza o configure GUI_TLS_CERT y GUI_TLS_KEY.")
	}
	fmt.Println("Servidor de correo:", *srv)
	comprobarServicio("Servicio de autenticación", *auth, "en la carpeta auth-service:  python -m uvicorn app.main:app --port 8000")
	comprobarServicio("Servidor de correo", *srv, "en la carpeta app-go:  go run ./cmd/server   (o bin\\servidor.exe)")
	fmt.Println("Presione Ctrl+C para cerrar.")
	if !*sinNavegador {
		go func() {
			time.Sleep(300 * time.Millisecond)
			abrirNavegador(fmt.Sprintf("%s://localhost:%s", esquema, puerto))
		}()
	}

	servidor := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if conTLS {
		err = servidor.ServeTLS(ln, cfg.GUICertificado, cfg.GUIClave)
	} else {
		err = servidor.Serve(ln)
	}
	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
