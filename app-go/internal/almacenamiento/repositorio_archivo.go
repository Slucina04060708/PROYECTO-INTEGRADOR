package almacenamiento

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/Slucina04060708/PROYECTO-INTEGRADOR/app-go/internal/dominio"
)

type RepositorioArchivo struct {
	mu          sync.RWMutex
	rutaArchivo string
	claveAES    []byte
	correos     map[string]dominio.Correo
}

func derivarClaveAES(claveTexto string) []byte {
	if strings.TrimSpace(claveTexto) == "" {
		claveTexto = "CLAVE_POR_DEFECTO_32_BYTES_2026!"
	}
	hash := sha256.Sum256([]byte(claveTexto))
	return hash[:]
}

func NuevoRepositorioArchivo(rutaArchivo string, claveOpcional ...string) (*RepositorioArchivo, error) {
	if err := os.MkdirAll(filepath.Dir(rutaArchivo), 0755); err != nil {
		return nil, err
	}

	clave := os.Getenv("DATA_ENCRYPTION_KEY")
	if len(claveOpcional) > 0 && strings.TrimSpace(claveOpcional[0]) != "" {
		clave = claveOpcional[0]
	}

	repo := &RepositorioArchivo{
		rutaArchivo: rutaArchivo,
		claveAES:    derivarClaveAES(clave),
		correos:     make(map[string]dominio.Correo),
	}

	if err := repo.cargarDesdeDisco(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *RepositorioArchivo) cifrarDatos(plano []byte) ([]byte, error) {
	bloque, err := aes.NewCipher(r.claveAES)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plano, nil), nil
}

func (r *RepositorioArchivo) descifrarDatos(cifrado []byte) ([]byte, error) {
	bloque, err := aes.NewCipher(r.claveAES)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	if len(cifrado) < gcm.NonceSize() {
		return nil, errors.New("archivo cifrado corrupto o incompleto")
	}
	nonce, textoCifrado := cifrado[:gcm.NonceSize()], cifrado[gcm.NonceSize():]
	return gcm.Open(nil, nonce, textoCifrado, nil)
}

func (r *RepositorioArchivo) cargarDesdeDisco() error {
	datosCifrados, err := os.ReadFile(r.rutaArchivo)
	if err != nil {
		if os.IsNotExist(err) {
			return r.guardarEnDisco()
		}
		return err
	}
	if len(datosCifrados) == 0 {
		return nil
	}
	// Compatibilidad si existía un JSON plano previo antes de activar cifrado
	if datosCifrados[0] == '{' {
		if err := json.Unmarshal(datosCifrados, &r.correos); err != nil {
			return err
		}
		return r.guardarEnDisco()
	}
	plano, err := r.descifrarDatos(datosCifrados)
	if err != nil {
		return err
	}
	return json.Unmarshal(plano, &r.correos)
}

func (r *RepositorioArchivo) guardarEnDisco() error {
	plano, err := json.MarshalIndent(r.correos, "", "  ")
	if err != nil {
		return err
	}
	cifrado, err := r.cifrarDatos(plano)
	if err != nil {
		return err
	}
	tmp := r.rutaArchivo + ".tmp"
	if err := os.WriteFile(tmp, cifrado, 0600); err != nil {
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