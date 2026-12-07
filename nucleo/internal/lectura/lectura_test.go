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
