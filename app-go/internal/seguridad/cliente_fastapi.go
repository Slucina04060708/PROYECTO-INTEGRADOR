package seguridad

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
)

type ValidadorAuth interface {
	Autenticar(usuario, clave string) (string, string, int, string)
	ValidarToken(token string) (dominio.Usuario, error)
	ExisteUsuario(usuario string) bool
}

type ClienteFastAPI struct {
	urlBase string
	cliente *http.Client
}

func NuevoClienteFastAPI(urlBase string) *ClienteFastAPI {
	timeoutSeg := 3
	if val := os.Getenv("AUTH_TIMEOUT_SEG"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 {
			timeoutSeg = parsed
		}
	}
	return &ClienteFastAPI{
		urlBase: urlBase,
		cliente: &http.Client{Timeout: time.Duration(timeoutSeg) * time.Second},
	}
}

func (c *ClienteFastAPI) Autenticar(usuario, clave string) (token string, rol string, codigo int, mensaje string) {
	defer func() {
		if r := recover(); r != nil {
			token, rol, codigo, mensaje = "", "", 503, "Error interno recuperado en servicio de autenticación"
		}
	}()

	body, err := json.Marshal(map[string]string{"usuario": usuario, "password": clave})
	if err != nil {
		return "", "", 500, "Error interno al serializar credenciales"
	}

	resp, err := c.cliente.Post(c.urlBase+"/login", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", "", 503, "Servicio FastAPI no disponible"
	}
	defer resp.Body.Close()

	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", "", 502, "Respuesta inválida del servicio de autenticación"
	}

	if resp.StatusCode != 200 {
		detalle, _ := res["detail"].(string)
		if detalle == "" {
			detalle = "Credenciales inválidas"
		}
		return "", "", resp.StatusCode, detalle
	}

	t, okToken := res["token"].(string)
	r, _ := res["rol"].(string)
	if !okToken || t == "" {
		return "", "", 502, "FastAPI no devolvió un token válido"
	}
	return t, r, 200, "Autenticación exitosa"
}

func (c *ClienteFastAPI) ValidarToken(token string) (usr dominio.Usuario, err error) {
	defer func() {
		if r := recover(); r != nil {
			usr = dominio.Usuario{}
			err = errors.New("503: fallo interno recuperado en validación de sesión")
		}
	}()

	if token == "" {
		return dominio.Usuario{}, errors.New("401: token vacío")
	}
	body, err := json.Marshal(map[string]string{"token": token})
	if err != nil {
		return dominio.Usuario{}, errors.New("500: error al serializar token")
	}

	resp, err := c.cliente.Post(c.urlBase+"/validar-token", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return dominio.Usuario{}, errors.New("503: servicio de autenticación no disponible")
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return dominio.Usuario{}, errors.New("401: token inválido o expirado")
	}

	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return dominio.Usuario{}, errors.New("502: respuesta inválida de FastAPI")
	}

	usuarioID, _ := res["usuario"].(string)
	rol, _ := res["rol"].(string)
	if usuarioID == "" {
		return dominio.Usuario{}, errors.New("401: sesión sin usuario asociado")
	}

	return dominio.Usuario{
		ID:  usuarioID,
		Rol: rol,
	}, nil
}

func (c *ClienteFastAPI) ExisteUsuario(usuario string) (existe bool) {
	defer func() {
		if r := recover(); r != nil {
			existe = false
		}
	}()

	if usuario == "" {
		return false
	}
	resp, err := c.cliente.Get(fmt.Sprintf("%s/existe-usuario/%s", c.urlBase, usuario))
	if err != nil || resp.StatusCode != 200 {
		return false
	}
	defer resp.Body.Close()

	var res map[string]bool
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return false
	}
	return res["existe"]
}