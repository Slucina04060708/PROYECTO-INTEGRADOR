package almacenamiento

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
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
	correos     map[string]dominio.Correo
	claveAES    []byte
}

func obtenerClaveCifrado() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("CORREOS_CLAVE_CIFRADO"))
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("DATA_ENCRYPTION_KEY"))
	}
	raw = strings.Trim(raw, `"'`)
	if raw == "" {
		return nil, errors.New("falta definir CORREOS_CLAVE_CIFRADO (o DATA_ENCRYPTION_KEY) en el entorno/.env")
	}
	// Derivamos siempre 32 bytes exactos (AES-256) a partir de la clave configurada
	hash := sha256.Sum256([]byte(raw))
	return hash[:], nil
}

func NuevoRepositorioArchivo(rutaArchivo string) (*RepositorioArchivo, error) {
	clave, err := obtenerClaveCifrado()
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(rutaArchivo), 0755); err != nil {
		return nil, err
	}

	repo := &RepositorioArchivo{
		rutaArchivo: rutaArchivo,
		correos:     make(map[string]dominio.Correo),
		claveAES:    clave,
	}

	if err := repo.cargarDesdeDisco(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *RepositorioArchivo) cifrar(textoPlano []byte) ([]byte, error) {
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
	cifrado := gcm.Seal(nonce, nonce, textoPlano, nil)
	codificado := make([]byte, base64.StdEncoding.EncodedLen(len(cifrado)))
	base64.StdEncoding.Encode(codificado, cifrado)
	return codificado, nil
}

func (r *RepositorioArchivo) descifrar(datosCodificados []byte) ([]byte, error) {
	cifrado := make([]byte, base64.StdEncoding.DecodedLen(len(datosCodificados)))
	n, err := base64.StdEncoding.Decode(cifrado, datosCodificados)
	if err != nil {
		return nil, err
	}
	cifrado = cifrado[:n]

	bloque, err := aes.NewCipher(r.claveAES)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	tamNonce := gcm.NonceSize()
	if len(cifrado) < tamNonce {
		return nil, errors.New("datos cifrados corruptos o incompletos")
	}
	nonce, textoCifrado := cifrado[:tamNonce], cifrado[tamNonce:]
	return gcm.Open(nil, nonce, textoCifrado, nil)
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
	jsonPlano, err := r.descifrar(datos)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonPlano, &r.correos)
}

func (r *RepositorioArchivo) guardarEnDisco() error {
	datos, err := json.MarshalIndent(r.correos, "", "  ")
	if err != nil {
		return err
	}
	cifrado, err := r.cifrar(datos)
	if err != nil {
		return err
	}
	tmp := r.rutaArchivo + ".tmp"
	if err := os.WriteFile(tmp, cifrado, 0644); err != nil {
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