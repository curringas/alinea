package servidor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"alinea/internal/catalogo"
	"alinea/internal/sistema"
)

type sisFalso struct{ hot, nombre string }

func (s sisFalso) Nombre() string {
	if s.nombre != "" {
		return s.nombre
	}
	return "mac"
}
func (sisFalso) TipoConexion(string) string                         { return "cable" }
func (s sisFalso) IPHotspot() string                                { return s.hot }
func (sisFalso) GuardarCredencial(string, sistema.Credencial) error { return nil }
func (sisFalso) LeerCredencial(string) (*sistema.Credencial, error) {
	return nil, sistema.ErrNoDisponible
}
func (sisFalso) AbrirAjustesCompartir() error { return nil }
func (sisFalso) AbrirNavegador(string) error  { return nil }

func nuevo(t *testing.T, hot string) *httptest.Server { return nuevoCon(t, sisFalso{hot: hot}) }

func nuevoCon(t *testing.T, sis sisFalso) *httptest.Server {
	t.Helper()
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Puerto: 8101, Version: "test", Catalogo: cat, Sistema: sis,
		IPLocal: func() string { return "10.9.8.7" }, Hosts: func() []string { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url string) string {
	t.Helper()
	r, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func TestCatalogEnOrden(t *testing.T) {
	srv := nuevo(t, "")
	b := get(t, srv.URL+"/catalog")
	if !strings.HasPrefix(b, `{"gargoyle":`) || strings.Index(b, `"airos"`) > strings.Index(b, `"mikrotik"`) {
		t.Fatalf("orden: %.80s", b)
	}
	var m map[string]map[string]any
	if err := json.Unmarshal([]byte(b), &m); err != nil || m["gargoyle"]["pw"] != "password" || m["gargoyle"]["only_pw"] != true {
		t.Fatalf("catálogo: %v %v", err, m["gargoyle"])
	}
}

func TestPaginaMedir(t *testing.T) {
	srv := nuevo(t, "192.168.2.1")
	b := get(t, srv.URL+"/medir")
	for _, quiero := range []string{
		`var LANURL="http://10.9.8.7:8101/movil"`, `HOTURL="http://192.168.2.1:8101/movil"`,
		`/qrcode.min.js`, `compartiendo su propia Wi-Fi`, `por cable`,
	} {
		if !strings.Contains(b, quiero) {
			t.Errorf("falta %q", quiero)
		}
	}
	if !regexp.MustCompile(`SHARING=\s*true\s*;`).MatchString(b) {
		t.Error("SHARING no es true")
	}
	if strings.Contains(b, "cdnjs") {
		t.Error("la página sigue dependiendo de internet para el QR")
	}
}

func TestPaginasYEstado(t *testing.T) {
	srv := nuevo(t, "")
	if b := get(t, srv.URL+"/"); !strings.Contains(b, "Escaneando tu red") {
		t.Error("asistente")
	}
	if b := get(t, srv.URL+"/movil"); !strings.Contains(b, "Alinear antena") {
		t.Error("móvil")
	}
	if b := get(t, srv.URL+"/qrcode.min.js"); !strings.Contains(b, "QRCode") {
		t.Error("qr")
	}
	var st map[string]any
	_ = json.Unmarshal([]byte(get(t, srv.URL+"/netstatus")), &st)
	if st["lan"] != "10.9.8.7" || st["kind"] != "cable" || st["sharing"] != false {
		t.Errorf("netstatus: %v", st)
	}
	if b := get(t, srv.URL+"/signal?origen=ordenador"); strings.TrimSpace(b) != `{"dbm":null,"movil":false,"parado":true}` {
		t.Errorf("signal sin antena: %s", b)
	}
	get(t, srv.URL+"/signal") // el móvil pide la señal
	if b := get(t, srv.URL+"/signal?origen=ordenador"); !strings.Contains(b, `"movil":true`) {
		t.Errorf("no detecta el móvil: %s", b)
	}
	if b := get(t, srv.URL+"/version"); !strings.Contains(b, `"origen":"embebido"`) {
		t.Errorf("version: %s", b)
	}
}

func TestConnectValidaDatos(t *testing.T) {
	srv := nuevo(t, "")
	for _, cuerpo := range []string{`{"ip":"otro.equipo","firmware":"gargoyle"}`, `{"ip":"10.0.0.1","firmware":"nada"}`} {
		r, err := http.Post(srv.URL+"/connect", "application/json", strings.NewReader(cuerpo))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if !strings.Contains(string(b), "Datos incompletos") {
			t.Errorf("%s → %s", cuerpo, b)
		}
	}
}

func TestQRWifiPropia(t *testing.T) {
	mac := get(t, nuevo(t, "").URL+"/medir")
	if !strings.Contains(mac, `HOTURL="http://192.168.2.1:8101/movil"`) || !regexp.MustCompile(`HOTDETECTA=\s*true`).MatchString(mac) {
		t.Error("Mac: QR de la Wi-Fi propia")
	}
	win := get(t, nuevoCon(t, sisFalso{nombre: "windows"}).URL+"/medir")
	if !strings.Contains(win, `HOTURL="http://192.168.137.1:8101/movil"`) || !regexp.MustCompile(`HOTDETECTA=\s*true`).MatchString(win) {
		t.Error("Windows: el QR debe apuntar a la zona con cobertura (192.168.137.1)")
	}
	if !strings.Contains(win, "cortafuegos de Windows") || strings.Contains(mac, "cortafuegos de Windows") {
		t.Error("el aviso del cortafuegos solo debe salir en Windows")
	}
}

func TestHotspotSoloDesdeEsteOrdenador(t *testing.T) {
	win := nuevoCon(t, sisFalso{nombre: "windows"})
	b := get(t, win.URL+"/hotspot") // httptest llega desde 127.0.0.1
	if !strings.Contains(b, `"ssid":"PC-Prueba"`) || !strings.Contains(b, `"qr_wifi":"WIFI:T:WPA;S:PC-Prueba;P:clave123;;"`) {
		t.Fatalf("hotspot: %s", b)
	}
	if b := get(t, nuevo(t, "").URL+"/hotspot"); !strings.Contains(b, `"disponible":false`) {
		t.Fatalf("en Mac no está disponible: %s", b)
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/hotspot", nil)
	req.RemoteAddr = "192.168.1.30:51000" // el móvil u otro equipo de la red
	soloLocal(func(w http.ResponseWriter, r *http.Request) { t.Fatal("no debía llegar") })(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("desde la red: %d", rr.Code)
	}
}

func (sisFalso) SSID() string { return "" }
func (s sisFalso) Hotspot() (*sistema.Hotspot, error) {
	if s.nombre != "windows" {
		return nil, sistema.ErrNoDisponible
	}
	return &sistema.Hotspot{Activo: true, SSID: "PC-Prueba", Clave: "clave123"}, nil
}
func (s sisFalso) ActivarHotspot(bool) (*sistema.Hotspot, error) { return s.Hotspot() }

// En la app del móvil, /plataforma.js lo dice a las páginas y /medir lleva al medidor.
func TestSoloMovil(t *testing.T) {
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Puerto: 8101, Version: "test", Catalogo: cat, Sistema: sisFalso{nombre: "android"},
		IPLocal: func() string { return "10.9.8.7" }, Hosts: func() []string { return nil }, SoloMovil: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	if js := get(t, srv.URL+"/plataforma.js"); !strings.Contains(js, `"movil":true`) || !strings.Contains(js, `"sistema":"android"`) {
		t.Fatalf("plataforma.js = %q", js)
	}
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := c.Get(srv.URL + "/medir")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusFound || r.Header.Get("Location") != "/movil" {
		t.Fatalf("/medir: %d %q", r.StatusCode, r.Header.Get("Location"))
	}
	// Con ordenador, igual que siempre.
	if js := get(t, nuevo(t, "").URL+"/plataforma.js"); !strings.Contains(js, `"movil":false`) {
		t.Fatalf("plataforma.js (ordenador) = %q", js)
	}
}

// Si en la búsqueda no responde nadie (p. ej. el iPhone aún pide el permiso de Red local),
// se repite una vez tras una pausa.
func TestBusquedaVaciaSeRepiteUnaVez(t *testing.T) {
	antes := esperaReintentoBusqueda
	esperaReintentoBusqueda = 50 * time.Millisecond
	t.Cleanup(func() { esperaReintentoBusqueda = antes })
	llamadas := 0
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Puerto: 8101, Version: "test", Catalogo: cat, Sistema: sisFalso{},
		IPLocal: func() string { return "10.9.8.7" },
		Hosts:   func() []string { llamadas++; return []string{"127.0.0.1"} }})
	if err != nil {
		t.Fatal(err)
	}
	inicio := time.Now()
	found, vivos, probadas := s.escanear(context.Background())
	if len(found) != 0 || probadas != 1 || llamadas != 1 {
		t.Fatalf("found=%d probadas=%d llamadas=%d", len(found), probadas, llamadas)
	}
	if vivos == 0 && time.Since(inicio) < esperaReintentoBusqueda {
		t.Fatal("no ha esperado para repetir la búsqueda")
	}
}
