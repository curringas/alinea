// Package actualizacion comprueba, cuando hay internet, si hay una versión de Alinea más nueva
// publicada en la web. Sin internet no hace nada; nunca descarga ni instala nada por sí misma.
package actualizacion

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// URLPorDefecto: archivo que publica scripts/publicar-web.sh con la versión de las descargas.
const URLPorDefecto = "https://alinea.palabrea.com/descargas/version.json"

// Comprobador guarda la última versión publicada si es más nueva que la de la app.
type Comprobador struct {
	url, actual string
	cliente     *http.Client
	mu          sync.Mutex
	nueva       string
}

// Nuevo crea un comprobador para la versión actual de la app.
func Nuevo(url, actual string) *Comprobador {
	return &Comprobador{url: url, actual: actual, cliente: &http.Client{Timeout: 10 * time.Second}}
}

// Nueva devuelve la versión publicada más nueva que la actual, o "".
func (c *Comprobador) Nueva() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nueva
}

// Comprobar consulta la web una vez.
func (c *Comprobador) Comprobar(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return err
	}
	resp, err := c.cliente.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var d struct {
		Version string   `json:"version"`
		Faltan  []string `json:"faltan"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&d); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(d.Faltan) == 0 && Mayor(d.Version, c.actual) {
		c.nueva = d.Version
	} else {
		c.nueva = ""
	}
	return nil
}

// Vigilar comprueba al arrancar y luego cada cada intervalo, hasta que se cancele ctx.
func (c *Comprobador) Vigilar(ctx context.Context, intervalo time.Duration) {
	for {
		_ = c.Comprobar(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(intervalo):
		}
	}
}

// numeros convierte "0.12.3-dev+abc" en [0 12 3].
func numeros(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// Mayor dice si la versión a es más nueva que b (comparando los números: 0.10.0 > 0.9.5).
// Si alguna no es un número de versión válido, devuelve false.
func Mayor(a, b string) bool {
	na, nb := numeros(a), numeros(b)
	if na == nil || nb == nil {
		return false
	}
	for i := 0; i < len(na) || i < len(nb); i++ {
		x, y := 0, 0
		if i < len(na) {
			x = na[i]
		}
		if i < len(nb) {
			y = nb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}
