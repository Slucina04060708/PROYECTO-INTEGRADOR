package negocio

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/almacenamiento"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/seguridad"
)

type ServicioCorreo struct {
	repo     almacenamiento.RepositorioCorreo
	auth     seguridad.ValidadorAuth
	contador uint64
	mu       sync.Mutex // protege logs: Procesar se ejecuta en varias goroutines a la vez
	logs     []string
}

// conSecuencia la implementan los repositorios persistentes: informan el mayor número de
// ID (MSG-nnn) ya usado, para que tras un reinicio los correos nuevos no sobrescriban a los guardados.
type conSecuencia interface{ MaximoSecuencial() uint64 }

func NuevoServicioCorreo(repo almacenamiento.RepositorioCorreo, auth seguridad.ValidadorAuth) *ServicioCorreo {
	s := &ServicioCorreo{repo: repo, auth: auth}
	if r, ok := repo.(conSecuencia); ok {
		s.contador = r.MaximoSecuencial()
	}
	return s
}

func (s *ServicioCorreo) registrarAuditoria(evento string) {
	linea := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), evento)
	s.mu.Lock()
	s.logs = append(s.logs, linea)
	s.mu.Unlock()
	log.Println(linea)
}

func (s *ServicioCorreo) Procesar(req dominio.SolicitudCorreo) dominio.RespuestaServidor {
	if req.Accion == "login" {
		token, rol, code, msg := s.auth.Autenticar(req.Usuario, req.Password)
		s.registrarAuditoria(fmt.Sprintf("LOGIN usuario=%s codigo=%d msg=%s", req.Usuario, code, msg))
		return dominio.RespuestaServidor{Exito: code == 200, Codigo: code, Mensaje: msg, Token: token, Rol: rol}
	}

	usr, err := s.auth.ValidarToken(req.Token)
	if err != nil {
		s.registrarAuditoria(fmt.Sprintf("ACCESO_DENEGADO accion=%s motivo=%s", req.Accion, err.Error()))
		// Si FastAPI no responde, el motivo es de disponibilidad (503), no de sesión (401):
		// así los clientes no cierran la sesión del usuario por una caída temporal (CP-23).
		codigo := 401
		if strings.HasPrefix(err.Error(), "503") {
			codigo = 503
		}
		return dominio.RespuestaServidor{Exito: false, Codigo: codigo, Mensaje: err.Error()}
	}

	switch req.Accion {
	case "enviar":
		if usr.Rol == "supervisor" {
			s.registrarAuditoria(fmt.Sprintf("403_FORBIDDEN usuario=%s rol=%s intento=enviar", usr.ID, usr.Rol))
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado: el rol supervisor no puede enviar correos operativos."}
		}
		// CP-09: destinatario, asunto y cuerpo son obligatorios; el mensaje dice cuál falta.
		var faltan []string
		if strings.TrimSpace(req.Correo.Destinatario) == "" {
			faltan = append(faltan, "el destinatario")
		}
		if strings.TrimSpace(req.Correo.Asunto) == "" {
			faltan = append(faltan, "el asunto")
		}
		if strings.TrimSpace(req.Correo.Cuerpo) == "" {
			faltan = append(faltan, "el mensaje")
		}
		if len(faltan) > 0 {
			return dominio.RespuestaServidor{Exito: false, Codigo: 400, Mensaje: "Complete " + strings.Join(faltan, ", ") + " para enviar el correo."}
		}
		if !s.auth.ExisteUsuario(req.Correo.Destinatario) {
			return dominio.RespuestaServidor{Exito: false, Codigo: 404, Mensaje: "Destinatario no existe."}
		}
		id := fmt.Sprintf("MSG-%03d", atomic.AddUint64(&s.contador, 1))
		req.Correo.ID = id
		req.Correo.Remitente = usr.ID
		req.Correo.FechaEnvio = time.Now()
		if err := s.repo.Guardar(req.Correo); err != nil {
			s.registrarAuditoria(fmt.Sprintf("ERROR_ALMACENAMIENTO accion=enviar id=%s detalle=%s", id, err.Error()))
			return dominio.RespuestaServidor{Exito: false, Codigo: 500, Mensaje: "No se pudo guardar el correo. Inténtelo de nuevo o avise al área de sistemas."}
		}
		s.registrarAuditoria(fmt.Sprintf("CORREO_ENVIADO id=%s de=%s para=%s", id, usr.ID, req.Correo.Destinatario))
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: "Correo enviado con ID " + id}

	case "entrada":
		if usr.Rol == "supervisor" {
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado: supervisor no accede a buzones personales."}
		}
		lista := s.repo.ListarBandejaEntrada(usr.ID)
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: "Bandeja de entrada", Correos: lista}

	case "salida":
		if usr.Rol == "supervisor" {
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado: supervisor no accede a buzones personales."}
		}
		lista := s.repo.ListarBandejaSalida(usr.ID)
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: "Bandeja de salida", Correos: lista}

	case "leer":
		correo, err := s.repo.BuscarPorID(req.IDCorreo)
		if err != nil {
			return dominio.RespuestaServidor{Exito: false, Codigo: 404, Mensaje: "Mensaje no encontrado."}
		}
		if correo.Remitente != usr.ID && correo.Destinatario != usr.ID {
			s.registrarAuditoria(fmt.Sprintf("403_FORBIDDEN usuario=%s intento leer correo ajeno %s", usr.ID, req.IDCorreo))
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado (403 Forbidden): este correo pertenece a otro colaborador."}
		}
		if correo.Destinatario == usr.ID {
			if err := s.repo.ActualizarEstadoLeido(req.IDCorreo); err != nil {
				s.registrarAuditoria(fmt.Sprintf("ERROR_ALMACENAMIENTO accion=leer id=%s detalle=%s", req.IDCorreo, err.Error()))
			}
			correo.Leido = true
		}
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: "Mensaje recuperado", Correo: &correo}

	case "eliminar":
		correo, err := s.repo.BuscarPorID(req.IDCorreo)
		if err != nil {
			return dominio.RespuestaServidor{Exito: false, Codigo: 404, Mensaje: "Mensaje no encontrado."}
		}
		if correo.Remitente != usr.ID && correo.Destinatario != usr.ID {
			s.registrarAuditoria(fmt.Sprintf("403_FORBIDDEN usuario=%s intento eliminar correo ajeno %s", usr.ID, req.IDCorreo))
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado (403 Forbidden): no puede eliminar correos ajenos."}
		}
		if err := s.repo.EliminarLogico(req.IDCorreo); err != nil {
			s.registrarAuditoria(fmt.Sprintf("ERROR_ALMACENAMIENTO accion=eliminar id=%s detalle=%s", req.IDCorreo, err.Error()))
			return dominio.RespuestaServidor{Exito: false, Codigo: 500, Mensaje: "No se pudo eliminar el correo. Inténtelo de nuevo o avise al área de sistemas."}
		}
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: "Mensaje eliminado lógicamente"}

	case "ver_auditoria":
		if usr.Rol != "supervisor" {
			s.registrarAuditoria(fmt.Sprintf("403_FORBIDDEN usuario=%s rol=%s intento=ver_auditoria", usr.ID, usr.Rol))
			return dominio.RespuestaServidor{Exito: false, Codigo: 403, Mensaje: "[C-04] Acceso denegado (403 Forbidden): módulo exclusivo para Supervisor Técnico."}
		}
		s.mu.Lock()
		registros := append([]string(nil), s.logs...) // copia: la bitácora sigue creciendo en otras goroutines
		s.mu.Unlock()
		return dominio.RespuestaServidor{Exito: true, Codigo: 200, Mensaje: fmt.Sprintf("Registros de auditoría (%d eventos)", len(registros)), Registros: registros}
	}

	return dominio.RespuestaServidor{Exito: false, Codigo: 400, Mensaje: "Acción no reconocida"}
}