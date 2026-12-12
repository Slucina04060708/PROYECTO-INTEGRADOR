package servidor

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/negocio"
)

type ServidorCorreo struct {
	direccion string
	servicio  *negocio.ServicioCorreo
}

func NuevoServidorCorreo(direccion string, servicio *negocio.ServicioCorreo) *ServidorCorreo {
	return &ServidorCorreo{direccion: direccion, servicio: servicio}
}

func (s *ServidorCorreo) Iniciar() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api", s.manejarPeticion)

	log.Println("Servidor Go listo y escuchando peticiones en", s.direccion)
	return http.ListenAndServe(s.direccion, mux)
}

func (s *ServidorCorreo) manejarPeticion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("[ERROR CRÍTICO RECUPERADO] Pánico en goroutine de cliente: %v", rec)
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(dominio.RespuestaServidor{
				Exito:   false,
				Codigo:  500,
				Mensaje: "Error interno controlado en el servidor",
			})
		}
	}()

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(dominio.RespuestaServidor{
			Exito:   false,
			Codigo:  405,
			Mensaje: "Método no permitido, use POST",
		})
		return
	}

	defer r.Body.Close()

	var req dominio.SolicitudCorreo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(dominio.RespuestaServidor{
			Exito:   false,
			Codigo:  400,
			Mensaje: "JSON inválido",
		})
		return
	}

	resp := s.servicio.Procesar(req)
	if resp.Codigo <= 0 {
		resp.Codigo = http.StatusOK
	}
	w.WriteHeader(resp.Codigo)
	_ = json.NewEncoder(w).Encode(resp)
}