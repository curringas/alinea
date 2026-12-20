package lectura

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"alinea/internal/recetas"
)

func TestBucleLeeYReentraConLimite(t *testing.T) {
	var lecturas, entradas atomic.Int32
	m := &Medidor{
		entrar: func(context.Context, *recetas.Receta, string, string, string) (*recetas.Sesion, error) {
			entradas.Add(1)
			return &recetas.Sesion{}, nil
		},
		leer: func(context.Context, *recetas.Receta, *recetas.Sesion) (*int, error) {
			n := lecturas.Add(1)
			if n >= 3 {
				return nil, recetas.ErrSesionCaducada // a partir de la 3.ª, siempre caducada
			}
			v := -60 - int(n)
			return &v, nil
		},
		rol: func(context.Context, *recetas.Receta, *recetas.Sesion) string { return recetas.RolEstacion },
	}
	r := &recetas.Receta{ID: "t", IntervaloMinMs: 0, Leer: &recetas.Lectura{SoloEn: recetas.RolEstacion}, Rol: &recetas.ConsultaRol{}}
	if err := m.Conectar(context.Background(), r, "10.0.0.1", "u", "c", false); err != nil {
		t.Fatal(err)
	}
	m.Ultimo()
	time.Sleep(2500 * time.Millisecond)
	v, _, ok := m.Ultimo()
	if !ok || v == nil || *v != -62 {
		t.Fatalf("último = %v", v)
	}
	// 1 entrada al conectar + como mucho 1 re-login en 15 s
	if e := entradas.Load(); e != 2 {
		t.Fatalf("entradas = %d, quería 2 (límite de re-login)", e)
	}
}

func TestConectarAlAPAvisa(t *testing.T) {
	m := &Medidor{
		entrar: func(context.Context, *recetas.Receta, string, string, string) (*recetas.Sesion, error) {
			return &recetas.Sesion{}, nil
		},
		rol: func(context.Context, *recetas.Receta, *recetas.Sesion) string { return recetas.RolAP },
	}
	r := &recetas.Receta{Leer: &recetas.Lectura{SoloEn: recetas.RolEstacion}, Rol: &recetas.ConsultaRol{}}
	if err := m.Conectar(context.Background(), r, "ip", "", "", false); !errors.Is(err, ErrEsAP) {
		t.Fatalf("esperaba ErrEsAP: %v", err)
	}
	if err := m.Conectar(context.Background(), r, "ip", "", "", true); err != nil {
		t.Fatalf("forzado: %v", err)
	}
}

func TestAvisoSinEnlaceYSinRespuesta(t *testing.T) {
	var modo atomic.Int32 // 0 = responde sin cifra, 1 = no responde, 2 = cifra
	m := &Medidor{
		entrar: func(context.Context, *recetas.Receta, string, string, string) (*recetas.Sesion, error) {
			if modo.Load() == 1 {
				return nil, errors.New("no responde")
			}
			return &recetas.Sesion{}, nil
		},
		leer: func(context.Context, *recetas.Receta, *recetas.Sesion) (*int, error) {
			switch modo.Load() {
			case 1:
				return nil, errors.New("no responde")
			case 2:
				v := -60
				return &v, nil
			}
			return nil, nil
		},
	}
	r := &recetas.Receta{ID: "t", Leer: &recetas.Lectura{}}
	if err := m.Conectar(context.Background(), r, "10.0.0.1", "u", "c", false); err != nil {
		t.Fatal(err)
	}
	m.Ultimo()
	if a := m.Aviso(); a != "" {
		t.Fatalf("aviso antes de leer = %q", a)
	}
	time.Sleep(3500 * time.Millisecond)
	m.Ultimo()
	if a := m.Aviso(); a != AvisoSinEnlace {
		t.Fatalf("aviso = %q, quería %q", a, AvisoSinEnlace)
	}
	modo.Store(2)
	time.Sleep(1500 * time.Millisecond)
	if v, _, _ := m.Ultimo(); v == nil || m.Aviso() != "" {
		t.Fatalf("con cifra: v=%v aviso=%q", v, m.Aviso())
	}
	modo.Store(1)
	time.Sleep(3500 * time.Millisecond)
	m.Ultimo()
	if a := m.Aviso(); a != AvisoSinRespuesta {
		t.Fatalf("aviso = %q, quería %q", a, AvisoSinRespuesta)
	}
}

func TestEstadoCompartidoPausaYReinicio(t *testing.T) {
	var n atomic.Int32
	m := &Medidor{
		entrar: func(context.Context, *recetas.Receta, string, string, string) (*recetas.Sesion, error) {
			return &recetas.Sesion{}, nil
		},
		leer: func(context.Context, *recetas.Receta, *recetas.Sesion) (*int, error) {
			v := -70 + int(n.Add(1)) // -69, -68, ...
			return &v, nil
		},
	}
	r := &recetas.Receta{ID: "t", Leer: &recetas.Lectura{}}
	if err := m.Conectar(context.Background(), r, "10.0.0.1", "u", "c", false); err != nil {
		t.Fatal(err)
	}
	m.Ultimo()
	time.Sleep(2500 * time.Millisecond)
	e := m.Estado()
	if len(e.Historial) < 2 || e.Mejor == nil || *e.Mejor != *e.Historial[len(e.Historial)-1].Dbm {
		t.Fatalf("historial/mejor: %+v", e)
	}
	m.Pausar(true)
	lecturas := n.Load()
	time.Sleep(1500 * time.Millisecond)
	m.Ultimo() // pedir la señal en pausa no debe volver a leer
	time.Sleep(1200 * time.Millisecond)
	if !m.Estado().Pausado || n.Load() > lecturas+1 {
		t.Fatalf("en pausa siguió leyendo: %d → %d", lecturas, n.Load())
	}
	m.Reiniciar()
	e = m.Estado()
	if e.Pausado || e.Mejor != nil || len(e.Historial) != 0 {
		t.Fatalf("tras reiniciar: %+v", e)
	}
	m.Ultimo()
	time.Sleep(1500 * time.Millisecond)
	if len(m.Estado().Historial) == 0 {
		t.Fatal("tras reiniciar no volvió a medir")
	}
}

func TestDemo(t *testing.T) {
	m := Nuevo()
	m.ConectarDemo()
	if !m.EsDemo() {
		t.Fatal("debería estar en demostración")
	}
	var v *int
	for i := 0; i < 50 && v == nil; i++ {
		v, _, _ = m.Ultimo()
		time.Sleep(50 * time.Millisecond)
	}
	if v == nil || *v > -50 || *v < -72 {
		t.Fatalf("lectura de demostración fuera de rango: %v", v)
	}
	m.Parar()
	if m.EsDemo() {
		t.Fatal("tras Parar no debería quedar la demostración")
	}
}
