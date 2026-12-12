package main

import (
	"log"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/almacenamiento"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/config"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/negocio"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/red/servidor"
	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/seguridad"
)

func main() {
	cfg := config.Cargar()

	var repo almacenamiento.RepositorioCorreo
	if cfg.Almacenamiento == "memoria" {
		repo = almacenamiento.NuevoRepositorioMemoria()
	} else {
		repoArchivo, err := almacenamiento.NuevoRepositorioArchivo(cfg.DatosRuta)
		if err != nil {
			log.Fatalf("[ERROR] No se pudo inicializar el repositorio en %s: %v", cfg.DatosRuta, err)
		}
		repo = repoArchivo
	}

	auth := seguridad.NuevoClienteFastAPI(cfg.FastAPIURL)
	servicio := negocio.NuevoServicioCorreo(repo, auth)
	srv := servidor.NuevoServidorCorreo(cfg.ServidorDireccion, servicio)

	log.Printf("[INFO] Servidor de Correos escuchando en %s | FastAPI en %s | Almacenamiento (%s): %s",
		cfg.ServidorDireccion, cfg.FastAPIURL, cfg.Almacenamiento, cfg.DatosRuta)
	log.Fatal(srv.Iniciar())
}