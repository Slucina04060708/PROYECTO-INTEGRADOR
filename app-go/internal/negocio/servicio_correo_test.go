package negocio

import (
	"errors"
	"sync"
	"testing"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
)

// --- Mocks en memoria para pruebas aisladas ---

type repoMemoriaMock struct {
	mu      sync.Mutex
	correos map[string]dominio.Correo
}

func nuevoRepoMemoriaMock() *repoMemoriaMock {
	return &repoMemoriaMock{
		correos: make(map[string]dominio.Correo),
	}
}

func (r *repoMemoriaMock) Guardar(c dominio.Correo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.correos[c.ID] = c
	return nil
}

func (r *repoMemoriaMock) ListarBandejaEntrada(usuarioID string) []dominio.Correo {
	r.mu.Lock()
	defer r.mu.Unlock()
	var res []dominio.Correo
	for _, c := range r.correos {
		if c.Destinatario == usuarioID && !c.Eliminado {
			res = append(res, c)
		}
	}
	return res
}

func (r *repoMemoriaMock) ListarBandejaSalida(usuarioID string) []dominio.Correo {
	r.mu.Lock()
	defer r.mu.Unlock()
	var res []dominio.Correo
	for _, c := range r.correos {
		if c.Remitente == usuarioID && !c.Eliminado {
			res = append(res, c)
		}
	}
	return res
}

func (r *repoMemoriaMock) BuscarPorID(id string) (dominio.Correo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.correos[id]
	if !ok || c.Eliminado {
		return dominio.Correo{}, errors.New("no encontrado")
	}
	return c, nil
}

func (r *repoMemoriaMock) ActualizarEstadoLeido(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.correos[id]
	if !ok {
		return errors.New("no encontrado")
	}
	c.Leido = true
	r.correos[id] = c
	return nil
}

func (r *repoMemoriaMock) EliminarLogico(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.correos[id]
	if !ok {
		return errors.New("no encontrado")
	}
	c.Eliminado = true
	r.correos[id] = c
	return nil
}

func (r *repoMemoriaMock) TotalCorreos() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.correos)
}

type authMock struct{}

func (a *authMock) Autenticar(usuario, password string) (string, string, int, string) {
	if usuario == "Camila.Paucar.01" && password == "1234" {
		return "tok-camila", "operativo", 200, "Autenticación exitosa"
	}
	if usuario == "Supervisor.Tecnico.00" && password == "admin" {
		return "tok-sup", "supervisor", 200, "Autenticación exitosa"
	}
	return "", "", 401, "Credenciales inválidas"
}

func (a *authMock) ValidarToken(token string) (dominio.Usuario, error) {
	switch token {
	case "tok-camila":
		return dominio.Usuario{ID: "Camila.Paucar.01", Rol: "operativo"}, nil
	case "tok-santiago":
		return dominio.Usuario{ID: "Santiago.Lucina.08", Rol: "operativo"}, nil
	case "tok-sup":
		return dominio.Usuario{ID: "Supervisor.Tecnico.00", Rol: "supervisor"}, nil
	default:
		return dominio.Usuario{}, errors.New("token inválido o expirado")
	}
}

func (a *authMock) ExisteUsuario(usuarioID string) bool {
	return usuarioID == "Camila.Paucar.01" || usuarioID == "Santiago.Lucina.08"
}

// --- Pruebas Unitarias RF-SW-01 y RF-SW-02 ---

func TestLoginValidoEInvalido(t *testing.T) {
	srv := NuevoServicioCorreo(nuevoRepoMemoriaMock(), &authMock{})

	respOK := srv.Procesar(dominio.SolicitudCorreo{
		Accion:   "login",
		Usuario:  "Camila.Paucar.01",
		Password: "1234",
	})
	if !respOK.Exito || respOK.Codigo != 200 || respOK.Token != "tok-camila" {
		t.Fatalf("esperado login 200 con token, obtenido: %+v", respOK)
	}

	respFail := srv.Procesar(dominio.SolicitudCorreo{
		Accion:   "login",
		Usuario:  "Camila.Paucar.01",
		Password: "mal",
	})
	if respFail.Exito || respFail.Codigo != 401 {
		t.Fatalf("esperado rechazo 401, obtenido: %+v", respFail)
	}

	respFormato := srv.Procesar(dominio.SolicitudCorreo{
		Accion:   "login",
		Usuario:  "camila@uide.edu.ec",
		Password: "1234",
	})
	if respFormato.Exito || respFormato.Codigo != 400 {
		t.Fatalf("esperado rechazo 400 por formato inválido, obtenido: %+v", respFormato)
	}
}

func TestFlujoCompletoCorreo(t *testing.T) {
	srv := NuevoServicioCorreo(nuevoRepoMemoriaMock(), &authMock{})

	// 1. Envío válido (CP-03)
	respEnvio := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "enviar",
		Token:  "tok-camila",
		Correo: dominio.Correo{
			Destinatario: "Santiago.Lucina.08",
			Asunto:       "Prueba Fase 4",
			Cuerpo:       "Mensaje de verificación",
		},
	})
	if !respEnvio.Exito || respEnvio.Codigo != 200 {
		t.Fatalf("falló envío válido: %+v", respEnvio)
	}

	// 2. Consulta bandeja de entrada (CP-05)
	respEntrada := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "entrada",
		Token:  "tok-santiago",
	})
	if !respEntrada.Exito || len(respEntrada.Correos) != 1 || respEntrada.Correos[0].ID != "MSG-001" {
		t.Fatalf("bandeja de entrada incorrecta: %+v", respEntrada)
	}

	// 3. Lectura y marcado como leído (CP-06)
	respLeer := srv.Procesar(dominio.SolicitudCorreo{
		Accion:   "leer",
		Token:    "tok-santiago",
		IDCorreo: "MSG-001",
	})
	if !respLeer.Exito || respLeer.Correo == nil || !respLeer.Correo.Leido {
		t.Fatalf("lectura no marcó Leido=true: %+v", respLeer)
	}

	// 4. Eliminación lógica (CP-07)
	respEliminar := srv.Procesar(dominio.SolicitudCorreo{
		Accion:   "eliminar",
		Token:    "tok-santiago",
		IDCorreo: "MSG-001",
	})
	if !respEliminar.Exito || respEliminar.Codigo != 200 {
		t.Fatalf("falló eliminación lógica: %+v", respEliminar)
	}

	respEntradaVacia := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "entrada",
		Token:  "tok-santiago",
	})
	if len(respEntradaVacia.Correos) != 0 {
		t.Fatalf("el correo eliminado sigue apareciendo en entrada: %+v", respEntradaVacia.Correos)
	}
}

func TestValidacionesYControlDeRoles(t *testing.T) {
	srv := NuevoServicioCorreo(nuevoRepoMemoriaMock(), &authMock{})

	// Cuerpo vacío -> 400 (CP-04)
	respVacio := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "enviar",
		Token:  "tok-camila",
		Correo: dominio.Correo{
			Destinatario: "Santiago.Lucina.08",
			Asunto:       "Sin cuerpo",
			Cuerpo:       "   ",
		},
	})
	if respVacio.Exito || respVacio.Codigo != 400 {
		t.Fatalf("esperado 400 por cuerpo vacío, obtenido: %+v", respVacio)
	}

	// Destinatario inexistente con formato válido -> 404
	resp404 := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "enviar",
		Token:  "tok-camila",
		Correo: dominio.Correo{
			Destinatario: "Usuario.Inexistente.99",
			Asunto:       "Hola",
			Cuerpo:       "Contenido",
		},
	})
	if resp404.Exito || resp404.Codigo != 404 {
		t.Fatalf("esperado 404 por destinatario inexistente, obtenido: %+v", resp404)
	}

	// Supervisor intentando enviar -> 403, pero sí puede ver auditoría -> 200
	respSupEnvio := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "enviar",
		Token:  "tok-sup",
		Correo: dominio.Correo{
			Destinatario: "Camila.Paucar.01",
			Asunto:       "Test",
			Cuerpo:       "Test",
		},
	})
	if respSupEnvio.Exito || respSupEnvio.Codigo != 403 {
		t.Fatalf("esperado 403 para supervisor enviando correo, obtenido: %+v", respSupEnvio)
	}

	respAud := srv.Procesar(dominio.SolicitudCorreo{
		Accion: "ver_auditoria",
		Token:  "tok-sup",
	})
	if !respAud.Exito || respAud.Codigo != 200 {
		t.Fatalf("esperado 200 en ver_auditoria para supervisor, obtenido: %+v", respAud)
	}
}
