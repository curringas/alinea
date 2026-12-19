package actualizacion

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Actualizar con un clic. La web publica descargas/actualizacion.json, firmado con la misma
// clave que el catálogo (actualizacion.json.sig), con la versión y la huella SHA-256 de cada
// descarga. La app solo instala un archivo cuya huella coincide con la del JSON firmado.

// Publicacion es el contenido de actualizacion.json.
type Publicacion struct {
	Version string              `json:"version"`
	Fecha   string              `json:"fecha"`
	Por     map[string]*Archivo `json:"sistemas"` // "darwin" | "windows"
}

// Archivo descargable para un sistema.
type Archivo struct {
	Nombre string `json:"archivo"` // relativo a la carpeta de descargas
	SHA256 string `json:"sha256"`
	Tam    int64  `json:"tam"`
}

// Fases que ve la interfaz.
const (
	FaseNada        = ""
	FaseDescargando = "descargando"
	FaseInstalando  = "instalando" // la app se va a cerrar y abrir sola
	FaseError       = "error"
)

// Estado de la actualización en curso.
type Estado struct {
	Fase     string `json:"fase"`
	Progreso int    `json:"progreso"` // 0..100
	Version  string `json:"version,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Instalador descarga, comprueba e instala la versión nueva.
type Instalador struct {
	url, actual string
	clave       ed25519.PublicKey
	cliente     *http.Client
	// instalar sustituye la app por la descargada (según el sistema). Cambiable en pruebas.
	instalar func(archivo string) error
	puede    func() error // si este sistema e instalación permiten actualizar
	sistema  string

	mu     sync.Mutex
	estado Estado
}

// NuevoInstalador: url es la de actualizacion.json; claveB64 la pública (ed25519, base64).
func NuevoInstalador(url, actual, claveB64 string) *Instalador {
	k, _ := base64.StdEncoding.DecodeString(claveB64)
	return &Instalador{url: url, actual: actual, clave: ed25519.PublicKey(k),
		cliente: &http.Client{Timeout: 10 * time.Minute}, instalar: instalarDescarga, puede: puedeInstalar, sistema: runtime.GOOS}
}

// URLDesdeVersion deduce la URL de actualizacion.json a partir de la de version.json.
func URLDesdeVersion(u string) string {
	if i := strings.LastIndex(u, "/"); i >= 0 {
		return u[:i+1] + "actualizacion.json"
	}
	return ""
}

// Disponible dice si en este sistema y con esta instalación se puede actualizar con un clic.
func (in *Instalador) Disponible() bool {
	return in != nil && in.url != "" && len(in.clave) == ed25519.PublicKeySize && in.puede() == nil
}

// Estado devuelve el estado actual.
func (in *Instalador) Estado() Estado {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.estado
}

func (in *Instalador) fijar(e Estado) {
	in.mu.Lock()
	in.estado = e
	in.mu.Unlock()
}

// Empezar lanza la actualización en segundo plano (si no hay otra en marcha).
func (in *Instalador) Empezar() bool {
	in.mu.Lock()
	if in.estado.Fase == FaseDescargando || in.estado.Fase == FaseInstalando {
		in.mu.Unlock()
		return false
	}
	in.estado = Estado{Fase: FaseDescargando}
	in.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		if err := in.Actualizar(ctx); err != nil {
			in.fijar(Estado{Fase: FaseError, Error: err.Error()})
		}
	}()
	return true
}

// Actualizar hace todo el proceso: publicación firmada, descarga comprobada e instalación.
func (in *Instalador) Actualizar(ctx context.Context) error {
	if err := in.puede(); err != nil {
		return err
	}
	pub, err := in.Publicacion(ctx)
	if err != nil {
		return err
	}
	if !Mayor(pub.Version, in.actual) {
		return errors.New("ya tienes la versión más nueva")
	}
	a := pub.Por[in.sistema]
	if a == nil || a.Nombre == "" || strings.ContainsAny(a.Nombre, `/\`) {
		return errors.New("no hay actualización automática para este sistema")
	}
	in.fijar(Estado{Fase: FaseDescargando, Version: pub.Version})
	ruta, err := in.descargar(ctx, a, pub.Version)
	if err != nil {
		return err
	}
	in.fijar(Estado{Fase: FaseInstalando, Progreso: 100, Version: pub.Version})
	if err := in.instalar(ruta); err != nil {
		return err
	}
	return nil
}

// Publicacion descarga actualizacion.json y su firma, y la comprueba.
func (in *Instalador) Publicacion(ctx context.Context) (*Publicacion, error) {
	datos, err := in.traer(ctx, in.url, 64<<10)
	if err != nil {
		return nil, err
	}
	firma, err := in.traer(ctx, in.url+".sig", 4096)
	if err != nil {
		return nil, err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(firma)))
	if err != nil || len(in.clave) != ed25519.PublicKeySize || !ed25519.Verify(in.clave, datos, sig) {
		return nil, errors.New("la firma de la actualización no es válida: no la instalo")
	}
	var p Publicacion
	if err := json.Unmarshal(datos, &p); err != nil {
		return nil, errors.New("la información de la actualización no es válida")
	}
	return &p, nil
}

func (in *Instalador) traer(ctx context.Context, u string, max int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := in.cliente.Do(req)
	if err != nil {
		return nil, errors.New("sin conexión a internet")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la web de Alinea no responde bien (%d)", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}

// descargar baja el archivo a una carpeta temporal comprobando tamaño y huella.
func (in *Instalador) descargar(ctx context.Context, a *Archivo, version string) (string, error) {
	base := in.url[:strings.LastIndex(in.url, "/")+1]
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+a.Nombre, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Alinea/"+in.actual) // el servidor cuenta aparte las actualizaciones
	resp, err := in.cliente.Do(req)
	if err != nil {
		return "", errors.New("sin conexión a internet")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no se pudo descargar la versión nueva (%d)", resp.StatusCode)
	}
	dir, err := os.MkdirTemp("", "alinea-actualizacion-")
	if err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, a.Nombre)
	f, err := os.Create(ruta)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	var leido int64
	buf := make([]byte, 64<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return "", err
			}
			h.Write(buf[:n])
			leido += int64(n)
			if a.Tam > 0 && leido > a.Tam {
				f.Close()
				return "", errors.New("la descarga no coincide con la publicada: no la instalo")
			}
			if a.Tam > 0 {
				in.fijar(Estado{Fase: FaseDescargando, Version: version, Progreso: int(leido * 99 / a.Tam)})
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", errors.New("la descarga se ha cortado; vuelve a intentarlo")
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), a.SHA256) || (a.Tam > 0 && leido != a.Tam) {
		os.RemoveAll(dir)
		return "", errors.New("la descarga no coincide con la publicada: no la instalo")
	}
	return ruta, nil
}

// dentroDe dice si la ruta está dentro de alguna de las carpetas (sin distinguir mayúsculas ni el
// tipo de barra, como en Windows). Sirve para distinguir la instalación de la versión portable.
func dentroDe(ruta string, carpetas ...string) bool {
	norm := func(s string) string { return strings.TrimRight(strings.ToLower(strings.ReplaceAll(s, "/", `\`)), `\`) }
	r := norm(ruta)
	for _, c := range carpetas {
		if c = norm(c); c != "" && strings.HasPrefix(r, c+`\`) {
			return true
		}
	}
	return false
}
