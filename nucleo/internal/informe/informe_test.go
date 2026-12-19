package informe

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"alinea/internal/recetas"
)

const clave = "S3creta!x"

func TestLimpiadorQuitaSecretosYDiceComoViajan(t *testing.T) {
	l := NewLimpiadorPrueba()
	md5hex := fmt.Sprintf("%x", md5.Sum([]byte(clave)))
	md5n := fmt.Sprintf("%x", md5.Sum([]byte(clave+"\n")))
	b64 := base64.StdEncoding.EncodeToString([]byte(clave))
	entrada := strings.Join([]string{
		"password=" + url.QueryEscape(clave), "pw=" + md5hex, "p2=" + strings.ToUpper(md5hex),
		"luci=" + md5n, "b=" + b64, `{"password":"` + clave + `"}`,
		"antena 192.168.50.20 y 10.1.2.3, mac 02:11:22:33:44:55, máscara 255.255.255.0",
		"stok=0123456789abcdef0123456789abcdef",
	}, "\n")
	sal := l.Texto(entrada)
	for _, prohibido := range []string{clave, url.QueryEscape(clave), md5hex, strings.ToUpper(md5hex), md5n, b64,
		"192.168.50.20", "10.1.2.3", "02:11:22:33:44:55", "0123456789abcdef0123456789abcdef"} {
		if strings.Contains(sal, prohibido) {
			t.Errorf("se ha colado %q en:\n%s", prohibido, sal)
		}
	}
	for _, quiero := range []string{"<CLAVE en claro, escapada>", "<MD5(CLAVE)>", "<MD5_MAYUS(CLAVE)>",
		"<MD5(CLAVE+\\n)>", "<BASE64(CLAVE)>", "<CLAVE en claro>", "<ip-1>", "<mac-1>", "255.255.255.0"} {
		if !strings.Contains(sal, quiero) {
			t.Errorf("falta el marcador %q en:\n%s", quiero, sal)
		}
	}
}

func NewLimpiadorPrueba() *Limpiador { return NuevoLimpiador(map[string]string{"CLAVE": clave}) }

func TestLimpiadorCookiesYAutorizacion(t *testing.T) {
	l := NewLimpiadorPrueba()
	h := l.Cabeceras(map[string]string{
		"Cookie":        "hash=ABCDEF0123; O3V2.0_user=admin",
		"Set-Cookie":    "sysauth=zzz9; path=/; Domain=192.168.1.1",
		"Authorization": "Basic YWRtaW46eHg=",
	})
	if strings.Contains(h["Cookie"], "ABCDEF0123") || !strings.Contains(h["Cookie"], "hash=<cookie-") {
		t.Errorf("cookie: %s", h["Cookie"])
	}
	if strings.Contains(h["Set-Cookie"], "zzz9") || strings.Contains(h["Set-Cookie"], "192.168.1.1") || !strings.Contains(h["Set-Cookie"], "path=/") {
		t.Errorf("set-cookie: %s", h["Set-Cookie"])
	}
	if h["Authorization"] != "Basic <oculto>" {
		t.Errorf("authorization: %s", h["Authorization"])
	}
}

// Antena de prueba: login con la contraseña en Base64 y página de estado con la señal.
func antenaFalsa() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<html><form action="/goform/login" method="post"></form>Tenda</html>`)
		case "/goform/login":
			_ = r.ParseForm()
			if r.PostForm.Get("password") != base64.StdEncoding.EncodeToString([]byte(clave)) {
				w.WriteHeader(403)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "O3V2.0_user", Value: "admin", Path: "/", Domain: "127.0.0.1", Secure: true})
			http.Redirect(w, r, "/status.html", http.StatusFound)
		case "/goform/getStatus":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"wl_signal":"-61","wl_noise":"-95","mac":"aa:bb:cc:dd:ee:ff"}`)
		case "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte{0x89, 'P', 'N', 'G'})
		default:
			fmt.Fprint(w, "<html>estado</html>")
		}
	}))
}

func TestCapturaGrabaYSeLimpia(t *testing.T) {
	ant := antenaFalsa()
	defer ant.Close()
	host, puerto, _ := strings.Cut(strings.TrimPrefix(ant.URL, "http://"), ":")
	c := NuevaCaptura()
	// El proxy necesita la IP; en la prueba la antena escucha en otro puerto: lo apañamos con
	// un servidor de captura que apunte a host:puerto modificando la IP tras iniciar.
	u, err := c.iniciarHacia(host+":"+puerto, "http")
	if err != nil {
		t.Fatal(err)
	}
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	_, _ = cl.Get(u)
	resp, err := cl.PostForm(u+"goform/login", url.Values{"username": {"admin"}, "password": {base64.StdEncoding.EncodeToString([]byte(clave))}})
	if err != nil {
		t.Fatal(err)
	}
	if loc := resp.Header.Get("Location"); strings.Contains(loc, puerto) && !strings.HasPrefix(loc, "/") {
		t.Errorf("Location sin reescribir: %s", loc)
	}
	if sc := resp.Header.Get("Set-Cookie"); strings.Contains(strings.ToLower(sc), "domain=") || strings.Contains(strings.ToLower(sc), "secure") {
		t.Errorf("Set-Cookie sin adaptar: %s", sc)
	}
	_, _ = cl.Get(u + "goform/getStatus")
	_, _ = cl.Get(u + "logo.png")
	activa, _, n, _ := c.Estado()
	if !activa || n != 3 { // la imagen no se graba
		t.Fatalf("activa=%v peticiones=%d", activa, n)
	}
	grabado, _ := c.Terminar()
	limpio := Limpiar(NewLimpiadorPrueba(), grabado)
	todo, _ := json.Marshal(limpio)
	s := string(todo)
	if strings.Contains(s, base64.StdEncoding.EncodeToString([]byte(clave))) || strings.Contains(s, "aa:bb:cc:dd:ee:ff") {
		t.Fatalf("datos sensibles en la captura: %s", s)
	}
	for _, quiero := range []string{"BASE64(CLAVE)", "wl_signal", "-61"} {
		if !strings.Contains(s, quiero) {
			t.Errorf("falta %q en la captura", quiero)
		}
	}
	if a, _, _, _ := c.Estado(); a {
		t.Error("el proxy sigue activo tras terminar")
	}
}

func TestEnviarEsperaTokenYMandaJSON(t *testing.T) {
	var recibido map[string]any
	var emitido time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token.php":
			emitido = time.Now()
			fmt.Fprint(w, `{"ok":true,"token":"T1"}`)
		case "/informe.php":
			if time.Since(emitido) < 3*time.Second {
				fmt.Fprint(w, `{"ok":false,"error":"rapido","reintentar":true}`)
				return
			}
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &recibido)
			fmt.Fprint(w, `{"ok":true,"id":"X"}`)
		}
	}))
	defer srv.Close()
	e := NuevoEnviador(srv.URL)
	p := &Preparado{Tipo: "error", Marca: "gargoyle", Datos: map[string]any{"version": "t"}}
	if err := e.Preparar(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	r, err := e.Enviar(context.Background(), p.ID, "no conecta", "")
	if err != nil || !r.OK {
		t.Fatalf("enviar: %+v %v", r, err)
	}
	if recibido["token"] != "T1" || recibido["comentario"] != "no conecta" || recibido["tipo"] != "error" {
		t.Fatalf("recibido: %v", recibido)
	}
}

var _ = recetas.Intercambio{}

func TestLimpiadorNoRompeNombresNiTextoNormal(t *testing.T) {
	l := NuevoLimpiador(map[string]string{"CLAVE_GUARDADA": "password", "CLAVE_FABRICA": "password"})
	sal := l.Texto(`POST /utility/get_password_cookie.sh password=password {"password":"password"} Content-Type: application/x-www-form-urlencoded`)
	for _, quiero := range []string{"get_password_cookie.sh", "password=<CLAVE_FABRICA en claro>",
		`"password":"<CLAVE_FABRICA en claro>"`, "application/x-www-form-urlencoded"} {
		if !strings.Contains(sal, quiero) {
			t.Errorf("falta %q en: %s", quiero, sal)
		}
	}
	if strings.Contains(sal, "=password") || strings.Contains(sal, `:"password"`) {
		t.Errorf("se ha colado la contraseña: %s", sal)
	}
}

// Direcciones IPv6 abreviadas (con «::») y MAC sin separadores o con puntos también se quitan,
// sin tocar horas, versiones ni texto normal.
func TestLimpiadorIPv6AbreviadasYMACSinSeparadores(t *testing.T) {
	l := NuevoLimpiador(nil)
	ent := `gw 2a01:4f8::1 link fe80::1a2b:3c4d:5e6f:7a8b dns ::ffff:1 mac 001122AABBCC cisco 0011.22aa.bbcc ` +
		`hora 12:30:45 version 8.7.4 uptime 3d 12:00 std::string`
	sal := l.Texto(ent)
	for _, no := range []string{"2a01", "fe80", "1a2b", "ffff:1", "001122AABBCC", "0011.22aa"} {
		if strings.Contains(strings.ToLower(sal), strings.ToLower(no)) {
			t.Errorf("se ha colado %q: %s", no, sal)
		}
	}
	for _, si := range []string{"12:30:45", "8.7.4", "12:00", "std::string"} {
		if !strings.Contains(sal, si) {
			t.Errorf("ha roto %q: %s", si, sal)
		}
	}
}
