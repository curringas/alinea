package recetas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func receta(leer Peticion) *Receta {
	return &Receta{
		ID: "t", Nombre: "T", Esquemas: []string{"http"},
		Huella: []ReglaHuella{{CuerpoContiene: []string{"t"}}},
		Entrar: []Alternativa{{Pasos: []Paso{{Peticion: Peticion{Ruta: "/login"}}}}},
		Leer:   &Lectura{Peticion: leer, Valor: Extractor{Regex: []string{`(-?\d+)`}}},
	}
}

func TestBloqueaRedireccionAOtroEquipo(t *testing.T) {
	otro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "-40") }))
	defer otro.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			fmt.Fprint(w, "ok")
			return
		}
		http.Redirect(w, r, otro.URL+"/x", http.StatusFound)
	}))
	defer srv.Close()
	r := receta(Peticion{Ruta: "/s"})
	ctx := context.Background()
	s, err := Entrar(ctx, r, strings.TrimPrefix(srv.URL, "http://"), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := Leer(ctx, r, s); err == nil {
		t.Fatalf("siguió la redirección a otro equipo: %v", *v)
	}
}

func TestRutaNoPuedeCambiarDeEquipo(t *testing.T) {
	for _, ruta := range []string{"//otro.equipo/x", "http://otro/x", "x"} {
		_, err := hacer(context.Background(), nuevoCliente("127.0.0.1:1", time.Second), "http", "127.0.0.1:1",
			Peticion{Ruta: ruta}, map[string]string{})
		if err == nil || !strings.Contains(err.Error(), "ruta no válida") {
			t.Fatalf("ruta %q: %v", ruta, err)
		}
	}
	// Una variable no puede inyectar otro equipo.
	_, err := hacer(context.Background(), nuevoCliente("127.0.0.1:1", time.Second), "http", "127.0.0.1:1",
		Peticion{Ruta: "${r}"}, map[string]string{"r": "//malo/x"})
	if err == nil || !strings.Contains(err.Error(), "ruta no válida") {
		t.Fatalf("variable: %v", err)
	}
}

func TestRutaJSON(t *testing.T) {
	r := &respuesta{cuerpo: `{"a":{"b":[{"c":-61}],"s":"-65dBm@MCS15"},"z":[]}`}
	for ruta, quiero := range map[string]string{"a.b[0].c": "-61", "a.s": "-65dBm@MCS15"} {
		if v, ok := extraer(Extractor{JSON: []string{ruta}}, r); !ok || v != quiero {
			t.Errorf("%s = %q %v", ruta, v, ok)
		}
	}
	if _, ok := extraer(Extractor{JSON: []string{"z[0].x", "a.nada"}}, r); ok {
		t.Error("ruta inexistente dio valor")
	}
	arr := &respuesta{cuerpo: `[{"signal":-59}]`}
	if v, ok := extraer(Extractor{JSON: []string{"[0].signal"}}, arr); !ok || v != "-59" {
		t.Errorf("[0].signal = %q", v)
	}
}

func TestLecturaDivisorYRango(t *testing.T) {
	cuerpo := "-623"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, cuerpo) }))
	defer srv.Close()
	r := receta(Peticion{Ruta: "/s"})
	r.Leer.Divisor = 10
	r.Leer.Rango = []int{-95, -25}
	ctx := context.Background()
	s, err := Entrar(ctx, r, strings.TrimPrefix(srv.URL, "http://"), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := Leer(ctx, r, s); v == nil || *v != -62 {
		t.Fatalf("divisor: %v", v)
	}
	cuerpo = "-12"
	r.Leer.Divisor = 0
	if v, _ := Leer(ctx, r, s); v != nil {
		t.Fatalf("fuera de rango aceptado: %d", *v)
	}
}

func TestCabeceraVaciaNoSeEnvia(t *testing.T) {
	var vista []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vista = r.Header.Values("X-CSRF-ID")
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()
	obj := strings.TrimPrefix(srv.URL, "http://")
	_, err := hacer(context.Background(), nuevoCliente(obj, time.Second), "http", obj,
		Peticion{Ruta: "/", Cabeceras: map[string]string{"X-CSRF-ID": "${csrf}"}}, map[string]string{})
	if err != nil || len(vista) != 0 {
		t.Fatalf("cabecera vacía enviada: %v %v", vista, err)
	}
}

func TestCalcular(t *testing.T) {
	vars := map[string]string{"clave": "admin", "nonce": "N", "u": `a"b`}
	err := calcular([]Calculo{
		{Var: "h1", Texto: "${clave}", Op: "md5_mayus"},
		{Var: "h2", Texto: "${h1}:${nonce}", Op: "md5"},
		{Var: "b", Texto: "${clave}", Op: "base64"},
		{Var: "j", Texto: "${u}", Op: "json"},
		{Var: "q", Texto: "a&b c", Op: "url"},
		{Var: "nl", Texto: "${clave}\n", Op: "md5"},
	}, vars)
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]string{
		"h1": "21232F297A57A5A743894A0E4A801FC3", "b": "YWRtaW4=", "j": `a\"b`, "q": "a%26b+c",
		"nl": "456b7016a916a4b178dd72b947c152b7", // md5("admin\n"), según el firmware EnGenius
	}
	for k, v := range quiero {
		if vars[k] != v {
			t.Errorf("%s = %q, quería %q", k, vars[k], v)
		}
	}
	if err := calcular([]Calculo{{Var: "x", Op: "sh"}}, vars); err == nil {
		t.Error("operación desconocida aceptada")
	}
}
