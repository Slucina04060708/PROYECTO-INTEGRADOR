package almacenamiento

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
)

type RepositorioArchivo struct {
	mu          sync.RWMutex
	rutaArchivo string
	correos     map[string]dominio.Correo
}

func NuevoRepositorioArchivo(rutaArchivo string) (*RepositorioArchivo, error) {
	if err := os.MkdirAll(filepath.Dir(rutaArchivo), 0755); err != nil {
		return nil, err
	}

	repo := &RepositorioArchivo{
		rutaArchivo: rutaArchivo,
		correos:     make(map[string]dominio.Correo),
	}

	if err := repo.cargarDesdeDisco(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *RepositorioArchivo) cargarDesdeDisco() error {
	datos, err := os.ReadFile(r.rutaArchivo)
	if err != nil {
		if os.IsNotExist(err) {
			return r.guardarEnDisco()
		}
		return err
	}
	if len(datos) == 0 {
		return nil
	}
	return json.Unmarshal(datos, &r.correos)
}

func (r *RepositorioArchivo) guardarEnDisco() error {
	datos, err := json.MarshalIndent(r.correos, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.rutaArchivo + ".tmp"
	if err := os.WriteFile(tmp, datos, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, r.rutaArchivo)
}

func (r *RepositorioArchivo) Guardar(c dominio.Correo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.correos[c.ID] = c
	return r.guardarEnDisco()
}

func (r *RepositorioArchivo) BuscarPorID(id string) (dominio.Correo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.correos[id]
	if !ok || c.Eliminado {
		return dominio.Correo{}, errors.New("mensaje no encontrado")
	}
	return c, nil
}

func (r *RepositorioArchivo) ListarBandejaEntrada(usuario string) []dominio.Correo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var lista []dominio.Correo
	for _, c := range r.correos {
		if c.Destinatario == usuario && !c.Eliminado {
			lista = append(lista, c)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

func (r *RepositorioArchivo) ListarBandejaSalida(usuario string) []dominio.Correo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var lista []dominio.Correo
	for _, c := range r.correos {
		if c.Remitente == usuario && !c.Eliminado {
			lista = append(lista, c)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

func (r *RepositorioArchivo) ActualizarEstadoLeido(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.correos[id]
	if !ok || c.Eliminado {
		return errors.New("mensaje no encontrado")
	}
	c.Leido = true
	r.correos[id] = c
	return r.guardarEnDisco()
}

func (r *RepositorioArchivo) EliminarLogico(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.correos[id]
	if !ok || c.Eliminado {
		return errors.New("mensaje no encontrado")
	}
	c.Eliminado = true
	r.correos[id] = c
	return r.guardarEnDisco()
}

func (r *RepositorioArchivo) TotalCorreos() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.correos)
}