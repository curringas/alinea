package lectura

import (
	"math"
	"math/rand/v2"
	"time"

	"alinea/internal/recetas"
)

// Modo demostración: una antena simulada para probar la app sin antenas (y para que la puedan
// probar quienes revisan las apps en las tiendas). La señal sube y baja despacio, como al girar
// una antena alrededor de su mejor punto (unos -54 dBm), con un poco de ruido.

// IDDemo es la marca de la antena simulada.
const IDDemo = "demo"

// RecetaDemo describe la antena simulada (no está en el catálogo).
var RecetaDemo = &recetas.Receta{ID: IDDemo, Nombre: "Antena de demostración", Verificada: true}

var inicioDemo = time.Now()

func lecturaDemo() *int {
	t := time.Since(inicioDemo).Seconds()
	v := -61 + 7*math.Cos(2*math.Pi*t/36) + 1.5*math.Sin(2*math.Pi*t/7) + rand.Float64() - 0.5
	n := int(math.Round(v))
	return &n
}

// ConectarDemo deja activa la antena simulada.
func (m *Medidor) ConectarDemo() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pararLocked()
	m.receta, m.ip, m.usuario, m.clave, m.sesion = RecetaDemo, "", "", "", &recetas.Sesion{}
	m.valor, m.cuando, m.relogin = nil, time.Time{}, time.Time{}
	m.fallos, m.aviso = 0, ""
	m.otra, m.otraVisto, m.otraMirada = "", false, time.Time{}
	m.reiniciarLocked()
	m.generacion++
}

// EsDemo dice si la antena activa es la simulada.
func (m *Medidor) EsDemo() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.receta != nil && m.receta.ID == IDDemo
}
