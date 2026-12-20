// Package lectura mantiene la antena activa y la lee en segundo plano cada segundo,
// reutilizando la sesión. /signal devuelve el último valor sin esperar a la antena.
package lectura

import (
	"context"
	"errors"
	"sync"
	"time"

	"alinea/internal/recetas"
)

const (
	esperaRelogin = 15 * time.Second // como mucho un re-login cada 15 s (evita bloqueos de cuenta)
	sinUso        = 30 * time.Second // si nadie pide la señal en 30 s, se deja de leer
	intervaloBase = time.Second
	fallosAviso   = 3                // lecturas seguidas sin cifra antes de avisar
	ventanaHist   = 65 * time.Second // lo que guarda la gráfica compartida (muestra 60 s)
)

// Avisos cuando no hay cifra: la antena contesta pero no está enlazada con la otra, o no contesta.
const (
	AvisoSinEnlace    = "sin_enlace"
	AvisoSinRespuesta = "sin_respuesta"
)

// Medidor lleva la antena activa.
type Medidor struct {
	mu         sync.Mutex
	receta     *recetas.Receta
	ip         string
	usuario    string
	clave      string
	sesion     *recetas.Sesion
	valor      *int
	cuando     time.Time
	pedido     time.Time
	relogin    time.Time
	cancelar   context.CancelFunc
	generacion int
	fallos     int    // lecturas seguidas sin cifra
	aviso      string // AvisoSinEnlace / AvisoSinRespuesta tras fallosAviso lecturas sin cifra

	// Estado compartido por todas las pantallas (ordenador y móvil).
	pausado bool
	mejor   *int
	hist    []punto

	// Para pruebas: funciones del intérprete.
	entrar func(ctx context.Context, r *recetas.Receta, ip, u, c string) (*recetas.Sesion, error)
	leer   func(ctx context.Context, r *recetas.Receta, s *recetas.Sesion) (*int, error)
	rol    func(ctx context.Context, r *recetas.Receta, s *recetas.Sesion) string
}

type punto struct {
	t time.Time
	v *int // nil = comprobación sin señal
}

// Punto de la gráfica: hace cuánto se leyó y la señal (nil = sin señal).
type Punto struct {
	EdadMs int64 `json:"a"`
	Dbm    *int  `json:"v"`
}

// Estado es lo que ven todas las pantallas a la vez.
type Estado struct {
	Pausado        bool    `json:"pausado"`
	Mejor          *int    `json:"mejor"`
	Comprobaciones int     `json:"comprobaciones"` // lecturas seguidas sin cifra
	Historial      []Punto `json:"historial"`
}

// Nuevo crea un medidor que usa el intérprete de recetas.
func Nuevo() *Medidor {
	return &Medidor{entrar: recetas.Entrar, leer: recetas.Leer, rol: recetas.Rol}
}

// ErrEsAP: la IP es el punto de acceso del enlace (no la estación que mide).
var ErrEsAP = recetas.ErrEsAP

// Conectar entra en la antena y la deja activa. Si la receta solo permite leer en la
// estación y la IP es el AP, devuelve ErrEsAP (salvo forzar).
func (m *Medidor) Conectar(ctx context.Context, r *recetas.Receta, ip, usuario, clave string, forzar bool) error {
	s, err := m.entrar(ctx, r, ip, usuario, clave)
	if err != nil {
		return err
	}
	if r.Leer != nil && r.Leer.SoloEn == recetas.RolEstacion && !forzar && r.Rol != nil {
		if m.rol(ctx, r, s) == recetas.RolAP {
			return ErrEsAP
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pararLocked()
	m.receta, m.ip, m.usuario, m.clave, m.sesion = r, ip, usuario, clave, s
	m.valor, m.cuando, m.relogin = nil, time.Time{}, time.Time{}
	m.fallos, m.aviso = 0, ""
	m.reiniciarLocked()
	m.generacion++
	return nil
}

func (m *Medidor) pararLocked() {
	if m.cancelar != nil {
		m.cancelar()
		m.cancelar = nil
	}
}

// Ultimo devuelve el último valor leído y su antigüedad, y mantiene vivo el bucle.
func (m *Medidor) Ultimo() (*int, time.Duration, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.receta == nil {
		return nil, 0, false
	}
	m.pedido = time.Now()
	if m.cancelar == nil && !m.pausado {
		ctx, cancel := context.WithCancel(context.Background())
		m.cancelar = cancel
		go m.bucle(ctx, m.generacion)
	}
	if m.valor == nil {
		return nil, 0, true
	}
	return m.valor, time.Since(m.cuando), true
}

func (m *Medidor) intervalo() time.Duration {
	if m.receta != nil && m.receta.IntervaloMinMs > 0 {
		if d := time.Duration(m.receta.IntervaloMinMs) * time.Millisecond; d > intervaloBase {
			return d
		}
	}
	return intervaloBase
}

func (m *Medidor) bucle(ctx context.Context, gen int) {
	for {
		m.mu.Lock()
		if m.generacion != gen || time.Since(m.pedido) > sinUso || m.pausado {
			if m.generacion == gen {
				m.cancelar = nil
			}
			m.mu.Unlock()
			return
		}
		r, ip, u, c, s := m.receta, m.ip, m.usuario, m.clave, m.sesion
		espera := m.intervalo()
		m.mu.Unlock()

		inicio := time.Now()
		v, err := m.leerUna(ctx, r, ip, u, c, s, gen)

		m.mu.Lock()
		if m.generacion == gen {
			if err == nil && v != nil {
				m.valor, m.cuando = v, time.Now()
				m.fallos, m.aviso = 0, ""
				m.apuntarLocked(v)
			} else {
				// sin valor ahora: se mantiene el último unos segundos y luego se borra
				if time.Since(m.cuando) > 5*time.Second {
					m.valor = nil
				}
				if m.fallos++; m.fallos >= fallosAviso {
					m.aviso = AvisoSinEnlace // contesta, pero no da cifra: no está enlazada
					if err != nil && !errors.Is(err, recetas.ErrNoLista) {
						m.aviso = AvisoSinRespuesta
					}
					m.apuntarLocked(nil)
				}
			}
		}
		m.mu.Unlock()

		resto := espera - time.Since(inicio)
		if resto < 100*time.Millisecond {
			resto = 100 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(resto):
		}
	}
}

func (m *Medidor) leerUna(ctx context.Context, r *recetas.Receta, ip, u, c string, s *recetas.Sesion, gen int) (*int, error) {
	if r.ID == IDDemo {
		return lecturaDemo(), nil
	}
	lctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	v, err := m.leer(lctx, r, s)
	if err == nil {
		return v, nil
	}
	if errors.Is(err, recetas.ErrNoLista) || ctx.Err() != nil {
		return nil, err
	}
	m.mu.Lock()
	if time.Since(m.relogin) < esperaRelogin {
		m.mu.Unlock()
		return nil, err
	}
	m.relogin = time.Now()
	m.mu.Unlock()
	s2, err2 := m.entrar(lctx, r, ip, u, c)
	if err2 != nil {
		return nil, err2
	}
	m.mu.Lock()
	if m.generacion == gen {
		m.sesion = s2
	}
	m.mu.Unlock()
	return m.leer(lctx, r, s2)
}

func (m *Medidor) apuntarLocked(v *int) {
	now := time.Now()
	m.hist = append(m.hist, punto{now, v})
	i := 0
	for i < len(m.hist) && now.Sub(m.hist[i].t) > ventanaHist {
		i++
	}
	m.hist = m.hist[i:]
	if v != nil && (m.mejor == nil || *v > *m.mejor) {
		c := *v
		m.mejor = &c
	}
}

func (m *Medidor) reiniciarLocked() {
	m.pausado, m.mejor, m.hist = false, nil, nil
}

// Estado devuelve el estado compartido (pausa, mejor, contador y gráfica).
func (m *Medidor) Estado() Estado {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	e := Estado{Pausado: m.pausado, Mejor: m.mejor, Historial: make([]Punto, 0, len(m.hist))}
	if m.aviso != "" {
		e.Comprobaciones = m.fallos
	}
	for _, p := range m.hist {
		e.Historial = append(e.Historial, Punto{EdadMs: now.Sub(p.t).Milliseconds(), Dbm: p.v})
	}
	return e
}

// Pausar deja de leer (true) o vuelve a leer (false) para todas las pantallas.
func (m *Medidor) Pausar(p bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pausado = p
	if p {
		m.pararLocked()
		m.generacion++ // el bucle en curso no apunta nada más
	}
}

// Reiniciar borra el mejor, la gráfica y el contador, y vuelve a medir desde cero.
func (m *Medidor) Reiniciar() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pararLocked()
	m.generacion++
	m.reiniciarLocked()
	m.valor, m.cuando, m.fallos, m.aviso = nil, time.Time{}, 0, ""
}

// Aviso explica por qué no hay cifra ("" si se está leyendo bien o aún no se sabe).
func (m *Medidor) Aviso() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.aviso
}

// Activa devuelve la antena activa y sus credenciales (para limpiarlas de los informes).
func (m *Medidor) Activa() (marca, ip, usuario, clave string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.receta == nil {
		return "", "", "", ""
	}
	return m.receta.ID, m.ip, m.usuario, m.clave
}

// Parar deja de leer y olvida la antena activa.
func (m *Medidor) Parar() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pararLocked()
	m.generacion++
	m.receta, m.sesion, m.valor, m.ip, m.usuario, m.clave = nil, nil, nil, "", "", ""
	m.fallos, m.aviso = 0, ""
	m.reiniciarLocked()
}
