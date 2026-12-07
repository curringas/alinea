// Package catalogo gestiona el catálogo de recetas: el que viaja dentro de la app, el
// descargado (solo si está firmado) y la actualización cuando hay internet.
package catalogo

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"alinea/internal/recetas"
)

//go:embed catalogo.json
var embebido []byte

// ClavePublica comprueba la firma de los catálogos descargados (ed25519, base64).
// La privada está fuera del repositorio (ver docs del catálogo).
const ClavePublica = "uRsJSL6L82Q8Xm+eDbZU4eKZ/spyDQ+MZn+jyxavFPI="

// URLPorDefecto: de dónde descargar el catálogo. Vacía = no se intenta descargar.
// Se publica con scripts/publicar-web.sh.
const URLPorDefecto = "https://alinea.palabrea.com/catalogo/catalogo.json"

const cadaCuanto = 24 * time.Hour

// Estado describe el catálogo en uso.
type Estado struct {
	Version int    `json:"version"`
	Fecha   string `json:"fecha"`
	Origen  string `json:"origen"` // "embebido" | "descargado"
	Marcas  int    `json:"marcas"`
}

// Gestor mantiene el catálogo activo.
type Gestor struct {
	mu      sync.RWMutex
	cat     *recetas.Catalogo
	origen  string
	carpeta string // donde se guarda el descargado
	url     string
	clave   ed25519.PublicKey
}

// Nuevo carga el catálogo embebido y, si hay uno descargado válido y más nuevo, ese.
func Nuevo(carpeta, url string) (*Gestor, error) {
	clave, err := base64.StdEncoding.DecodeString(ClavePublica)
	if err != nil || len(clave) != ed25519.PublicKeySize {
		return nil, errors.New("clave pública del catálogo no válida")
	}
	cat, err := Analizar(embebido)
	if err != nil {
		return nil, fmt.Errorf("catálogo embebido: %w", err)
	}
	g := &Gestor{cat: cat, origen: "embebido", carpeta: carpeta, url: url, clave: clave}
	if carpeta != "" {
		datos, err1 := os.ReadFile(filepath.Join(carpeta, "catalogo.json"))
		firma, err2 := os.ReadFile(filepath.Join(carpeta, "catalogo.json.sig"))
		if err1 == nil && err2 == nil {
			if c, err := Verificar(datos, firma, clave); err == nil && c.Version > cat.Version {
				g.cat, g.origen = c, "descargado"
			} else if err != nil {
				log.Printf("catálogo guardado descartado: %v", err)
			}
		}
	}
	return g, nil
}

// Actual devuelve el catálogo en uso (no modificar).
func (g *Gestor) Actual() *recetas.Catalogo {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cat
}

// Receta busca una receta por id.
func (g *Gestor) Receta(id string) *recetas.Receta {
	c := g.Actual()
	for i := range c.Marcas {
		if c.Marcas[i].ID == id {
			return &c.Marcas[i]
		}
	}
	return nil
}

// Estado del catálogo en uso.
func (g *Gestor) Estado() Estado {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return Estado{Version: g.cat.Version, Fecha: g.cat.Fecha, Origen: g.origen, Marcas: len(g.cat.Marcas)}
}

// Analizar lee y valida un catálogo. Las recetas de un formato mayor se ignoran.
func Analizar(datos []byte) (*recetas.Catalogo, error) {
	var c recetas.Catalogo
	if err := json.Unmarshal(datos, &c); err != nil {
		return nil, fmt.Errorf("JSON no válido: %w", err)
	}
	if c.Formato > recetas.FormatoActual {
		return nil, fmt.Errorf("formato %d más nuevo que el de la app (%d)", c.Formato, recetas.FormatoActual)
	}
	if c.Version <= 0 {
		return nil, errors.New("falta la versión")
	}
	var vale []recetas.Receta
	vistos := map[string]bool{}
	for _, r := range c.Marcas {
		if r.Formato > recetas.FormatoActual {
			log.Printf("receta %q ignorada: formato %d", r.ID, r.Formato)
			continue
		}
		if err := Validar(r); err != nil {
			return nil, fmt.Errorf("receta %q: %w", r.ID, err)
		}
		if vistos[r.ID] {
			return nil, fmt.Errorf("receta %q repetida", r.ID)
		}
		vistos[r.ID] = true
		vale = append(vale, r)
	}
	c.Marcas = vale
	return &c, nil
}

// Validar comprueba que una receta es coherente.
func Validar(r recetas.Receta) error {
	if r.ID == "" || r.Nombre == "" {
		return errors.New("falta id o nombre")
	}
	if len(r.Huella) == 0 {
		return errors.New("sin reglas de huella")
	}
	for _, h := range r.Huella {
		if h.Cabecera == "" && len(h.CuerpoContiene) == 0 {
			return errors.New("regla de huella vacía")
		}
	}
	rutas := []string{}
	for _, a := range r.Entrar {
		if len(a.Pasos) == 0 {
			return errors.New("alternativa de entrada sin pasos")
		}
		for _, p := range a.Pasos {
			rutas = append(rutas, p.Peticion.Ruta)
		}
	}
	if r.Rol != nil {
		rutas = append(rutas, r.Rol.Peticion.Ruta)
	}
	if r.Leer != nil {
		rutas = append(rutas, r.Leer.Peticion.Ruta)
		if len(r.Entrar) == 0 {
			return errors.New("tiene lectura pero no forma de entrar")
		}
		if len(r.Leer.Rango) != 0 && len(r.Leer.Rango) != 2 {
			return errors.New("el rango debe ser [min, max]")
		}
	}
	ops := map[string]bool{"": true, "md5": true, "md5_mayus": true, "base64": true, "json": true, "url": true}
	for _, a := range r.Entrar {
		for _, p := range a.Pasos {
			for _, c := range p.Calcular {
				if c.Var == "" || !ops[c.Op] {
					return fmt.Errorf("cálculo no válido (%q, %q)", c.Var, c.Op)
				}
			}
		}
	}
	for _, ruta := range rutas {
		if !strings.HasPrefix(ruta, "/") && !strings.HasPrefix(ruta, "${") {
			return fmt.Errorf("ruta %q: debe empezar por /", ruta)
		}
	}
	return nil
}

// Verificar comprueba la firma y analiza el catálogo.
func Verificar(datos, firma []byte, clave ed25519.PublicKey) (*recetas.Catalogo, error) {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(firma)))
	if err != nil {
		return nil, errors.New("firma ilegible")
	}
	if !ed25519.Verify(clave, datos, sig) {
		return nil, errors.New("firma no válida")
	}
	return Analizar(datos)
}

// Firmar devuelve la firma (base64) de unos datos.
func Firmar(datos []byte, privada ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(privada, datos))
}

// ActualizarSiToca descarga el catálogo si hay URL y ha pasado un día desde la última
// comprobación (o si forzar). Nunca rompe nada: ante cualquier fallo sigue el actual.
func (g *Gestor) ActualizarSiToca(ctx context.Context, forzar bool) (bool, error) {
	if g.url == "" {
		return false, nil
	}
	marca := filepath.Join(g.carpeta, "ultima-comprobacion")
	if !forzar {
		if st, err := os.Stat(marca); err == nil && time.Since(st.ModTime()) < cadaCuanto {
			return false, nil
		}
	}
	datos, err := descargar(ctx, g.url)
	if err != nil {
		return false, err
	}
	firma, err := descargar(ctx, g.url+".sig")
	if err != nil {
		return false, err
	}
	_ = os.MkdirAll(g.carpeta, 0o755)
	_ = os.WriteFile(marca, []byte(time.Now().Format(time.RFC3339)), 0o644)
	c, err := Verificar(datos, firma, g.clave)
	if err != nil {
		return false, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if c.Version <= g.cat.Version {
		return false, nil
	}
	if err := os.WriteFile(filepath.Join(g.carpeta, "catalogo.json"), datos, 0o644); err != nil {
		return false, err
	}
	if err := os.WriteFile(filepath.Join(g.carpeta, "catalogo.json.sig"), firma, 0o644); err != nil {
		return false, err
	}
	g.cat, g.origen = c, "descargado"
	return true, nil
}

func descargar(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("descarga: respuesta %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}
