package descubrimiento

import (
	"context"
	"testing"

	"alinea/internal/recetas"
)

func recetasPrueba() map[string]*recetas.Receta {
	return map[string]*recetas.Receta{
		"gargoyle": {ID: "gargoyle", Nombre: "Todaair / Gargoyle", RolAlEscanear: true, Rol: &recetas.ConsultaRol{}},
		"airos":    {ID: "airos", Nombre: "Ubiquiti airOS / airMAX"},
	}
}

func señal(v int) *int { return &v }

func TestAnalizarEnlaceTodaair(t *testing.T) {
	rs := recetasPrueba()
	info := func(_ context.Context, _ *recetas.Receta, ip string) (string, *int) {
		if ip == "10.0.0.49" {
			return recetas.RolEstacion, señal(-64)
		}
		return recetas.RolAP, nil
	}
	enc := []*Antena{
		{IP: "10.0.0.49", Firmware: "gargoyle", Name: "Todaair / Gargoyle", Verified: true},
		{IP: "10.0.0.68", Firmware: "gargoyle", Name: "Todaair / Gargoyle", Verified: true},
	}
	a := Analizar(context.Background(), enc, func(id string) *recetas.Receta { return rs[id] }, info)
	if len(a.Links) != 1 || len(a.Singles) != 0 {
		t.Fatalf("enlaces=%d sueltas=%d", len(a.Links), len(a.Singles))
	}
	e := a.Links[0]
	if e.MeasureIP == nil || *e.MeasureIP != "10.0.0.49" || !e.Active || e.Signal == nil || *e.Signal != -64 || e.Unknown {
		t.Fatalf("enlace: %+v", e)
	}
	if enc[1].Mode != "ap" || enc[1].Measures {
		t.Fatalf("AP: %+v", enc[1])
	}
}

func TestAnalizarSueltaYPuntoMultipunto(t *testing.T) {
	rs := recetasPrueba()
	nada := func(context.Context, *recetas.Receta, string) (string, *int) { return "", nil }
	enc := []*Antena{
		{IP: "10.0.0.20", Firmware: "airos"},
		{IP: "10.0.0.21", Firmware: "gargoyle"},
		{IP: "10.0.0.22", Firmware: "gargoyle"},
		{IP: "10.0.0.23", Firmware: "gargoyle"},
	}
	a := Analizar(context.Background(), enc, func(id string) *recetas.Receta { return rs[id] }, nada)
	if len(a.Singles) != 1 || a.Singles[0].IP != "10.0.0.20" || a.Singles[0].Measures {
		t.Fatalf("sueltas: %+v", a.Singles)
	}
	if len(a.Links) != 1 || !a.Links[0].Ptmp || len(a.Links[0].Antennas) != 3 || a.Links[0].MeasureIP != nil {
		t.Fatalf("ptmp: %+v", a.Links)
	}
}

func TestHosts(t *testing.T) {
	h := Hosts("10.1.2.77")
	if len(h) != 254 || h[0] != "10.1.2.1" || h[253] != "10.1.2.254" {
		t.Fatalf("hosts: %d %s %s", len(h), h[0], h[253])
	}
}
