package catalogo

// Pruebas de cada receta del catálogo embebido contra un simulador de su panel web.
// Las de Todaair reproducen lo que hace el prototipo probado con equipo real; las demás
// siguen docs/FIRMWARES.md (marcas «no verificadas»).

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"alinea/internal/descubrimiento"
	"alinea/internal/recetas"
)

func catalogoEmbebido(t *testing.T) *Gestor {
	t.Helper()
	g, err := Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func objetivo(srv *httptest.Server) string { return strings.TrimPrefix(srv.URL, "http://") }

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

// --------------------------------------------------------------- Todaair / Gargoyle

func simGargoyle(rol string, señal string) *httptest.Server {
	return simGargoyleClave(rol, señal, "password")
}

func simGargoyleClave(rol, señal, clave string) *httptest.Server {
	const hash = "0A1B2C3D4E5F"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "httpd_gargoyle/1.0")
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, "<html>Gargoyle Router Management Utility</html>")
		case "/utility/get_password_cookie.sh":
			_ = r.ParseForm()
			if r.PostForm.Get("password") != clave {
				fmt.Fprint(w, "invalid")
				return
			}
			// Como la antena real: la cookie va en las cabeceras y también en el cuerpo.
			http.SetCookie(w, &http.Cookie{Name: "hash", Value: hash, Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "exp", Value: "1999999999", Path: "/"})
			fmt.Fprintf(w, "Set-Cookie: hash=%s; path=/\nSet-Cookie: exp=1999999999; path=/\n", hash)
		case "/utility/run_commands.sh":
			_ = r.ParseForm()
			// La antena real invalida la sesión si recibe la cookie duplicada (lo vimos con
			// equipo real): devuelve su página HTML en vez del resultado.
			ck := r.Header.Get("Cookie")
			if r.PostForm.Get("hash") != hash || strings.Count(ck, "hash=") != 1 {
				fmt.Fprint(w, "<!DOCTYPE html>\n<html><title>Wireless Bridge Management Utility</title>xhtml11 1</html>")
				return
			}
			switch {
			case strings.Contains(r.PostForm.Get("commands"), "uci get wireless"):
				fmt.Fprintf(w, "%s\nSuccess", rol)
			case strings.Contains(r.PostForm.Get("commands"), "update_strength"):
				// señal: o bien una cifra (firmware sin «iw»: solo responde update_strength.sh),
				// o bien la salida completa de los comandos «iw» (ver gargoyleEstacion…).
				fmt.Fprintf(w, "%s\nSuccess", señal)
			default:
				http.Error(w, "?", 400)
			}
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestGargoyleEstacion(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := simGargoyle("sta", "-63")
	defer srv.Close()
	r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
	if r == nil || r.ID != "gargoyle" {
		t.Fatalf("huella: %v", r)
	}
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), r.Fabrica.Usuario, r.Fabrica.Clave)
	if err != nil {
		t.Fatal(err)
	}
	if rol := recetas.Rol(ctx(t), r, s); rol != recetas.RolEstacion {
		t.Fatalf("rol = %q", rol)
	}
	for i := 0; i < 5; i++ { // varias lecturas seguidas con la misma sesión
		v, err := recetas.Leer(ctx(t), r, s)
		if err != nil || v == nil || *v != -63 {
			t.Fatalf("lectura %d = %v, %v", i, v, err)
		}
	}
}

func TestGargoyleAPyClaveMala(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := simGargoyle("ap", "-6")
	defer srv.Close()
	r := g.Receta("gargoyle")
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "", "password")
	if err != nil {
		t.Fatal(err)
	}
	if rol := recetas.Rol(ctx(t), r, s); rol != recetas.RolAP {
		t.Fatalf("rol = %q", rol)
	}
	_, err = recetas.Entrar(ctx(t), r, objetivo(srv), "", "mala")
	var ea *recetas.ErrAcceso
	if !errors.As(err, &ea) || ea.Mensaje != "Contraseña incorrecta" {
		t.Fatalf("clave mala: %v", err)
	}
}

// Respuestas reales de una estación TD63 (chip QCA, Gargoyle) con el enlace funcionando
// (2026-12-20): «signal» del station dump da basura positiva casi siempre (26 [22, 26, 6, 6]),
// mientras «beacon signal avg» da el valor real; «iw dev wlan0 link» dice «Connected to».
// update_strength.sh, al final, devuelve también basura positiva (25).
const gargoyleEstacionBasura = `Station 74:96:37:12:81:e4 (on wlan0)
	inactive time:	20 ms
	rx bytes:	9165231
	rx packets:	31477
	tx bytes:	3307456
	tx packets:	14982
	signal:  	26 [22, 26, 6, 6] dBm
	signal avg:	93 dBm
	beacon signal avg:	-67 dBm
	tx bitrate:	45.0 MBit/s MCS 2
	rx bitrate:	45.0 MBit/s MCS 2
Connected to 74:96:37:12:81:e4 (on wlan0)
	SSID: enlace
	freq: 5745
	signal: 26 dBm
	tx bitrate: 45.0 MBit/s MCS 2
25`

// La misma estación en una de las lecturas buenas.
const gargoyleEstacionBuena = `Station 74:96:37:12:81:e4 (on wlan0)
	signal:  	-67 [-73, -68, -95, -95] dBm
	signal avg:	-68 dBm
	beacon signal avg:	-67 dBm
Connected to 74:96:37:12:81:e4 (on wlan0)
	signal: -67 dBm
-66`

// Enlazada, pero sin ninguna cifra válida (ni beacon signal avg).
const gargoyleEstacionSinCifra = `Station 74:96:37:12:81:e4 (on wlan0)
	signal:  	26 [22, 26, 6, 6] dBm
	signal avg:	93 dBm
Connected to 74:96:37:12:81:e4 (on wlan0)
	signal: 26 dBm
27`

// Sin enlace: la estación no está asociada.
const gargoyleEstacionSinEnlace = "Not connected.\n27"

func TestGargoyleLecturasReales(t *testing.T) {
	g := catalogoEmbebido(t)
	for _, c := range []struct {
		nombre, salida string
		dbm            int // 0 = sin cifra
		err            error
	}{
		{"signal negativo", gargoyleEstacionBuena, -67, nil},
		{"signal basura: beacon signal avg", gargoyleEstacionBasura, -67, nil},
		{"enlazada sin cifra válida", gargoyleEstacionSinCifra, 0, recetas.ErrLecturaNoValida},
		{"sin enlace", gargoyleEstacionSinEnlace, 0, nil},
		{"firmware sin iw: solo update_strength", "-63", -63, nil},
		{"firmware sin iw y cifra basura", "25", 0, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			srv := simGargoyle("sta", c.salida)
			defer srv.Close()
			r := g.Receta("gargoyle")
			s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "", "password")
			if err != nil {
				t.Fatal(err)
			}
			v, err := recetas.Leer(ctx(t), r, s)
			if !errors.Is(err, c.err) && !(err == nil && c.err == nil) {
				t.Fatalf("error = %v, quiero %v", err, c.err)
			}
			switch {
			case c.dbm == 0 && v != nil:
				t.Fatalf("no debía dar cifra: %d", *v)
			case c.dbm != 0 && (v == nil || *v != c.dbm):
				t.Fatalf("cifra = %v, quiero %d", v, c.dbm)
			}
		})
	}
}

// Al escanear, una estación enlazada sin cifra válida cuenta como enlazada (no «no oye a la otra»).
func TestGargoyleEscaneoEnlazadaSinCifra(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := simGargoyle("sta", gargoyleEstacionSinCifra)
	defer srv.Close()
	rol, v, enlace := descubrimiento.RolConCredenciales(ctx(t), g.Receta("gargoyle"), objetivo(srv), nil)
	if rol != recetas.RolEstacion || v != nil || !enlace {
		t.Fatalf("rol=%q v=%v enlace=%v", rol, v, enlace)
	}
}

func TestGargoyleSesionCaducada(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := simGargoyle("sta", "-63")
	defer srv.Close()
	r := g.Receta("gargoyle")
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "", "password")
	if err != nil {
		t.Fatal(err)
	}
	s.Vars["hash"] = "CADUCADO"
	if _, err := recetas.Leer(ctx(t), r, s); !errors.Is(err, recetas.ErrSesionCaducada) {
		t.Fatalf("esperaba sesión caducada, %v", err)
	}
}

// --------------------------------------------------------------- Ubiquiti airOS

func simAirOS(v8 bool) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			fmt.Fprint(w, `<html><title>airOS</title></html>`)
		case r.URL.Path == "/login.cgi" && !v8:
			if r.Method == http.MethodPost {
				_ = r.ParseForm()
				if r.PostForm.Get("username") != "ubnt" || r.PostForm.Get("password") != "ubnt" {
					fmt.Fprint(w, "login") // airOS devuelve la página de login otra vez
					return
				}
			}
			http.SetCookie(w, &http.Cookie{Name: "AIROS_SESSIONID", Value: "s1", Path: "/"})
			fmt.Fprint(w, "ok")
		case r.URL.Path == "/api/auth" && v8 && r.Method == http.MethodPost:
			_ = r.ParseForm()
			if r.PostForm.Get("password") != "ubnt" {
				http.Error(w, "no", 401)
				return
			}
			w.Header().Set("X-CSRF-ID", "csrf9")
			http.SetCookie(w, &http.Cookie{Name: "AIROS_SESSIONID", Value: "s2", Path: "/"})
			fmt.Fprint(w, "{}")
		case r.URL.Path == "/status.cgi":
			c, err := r.Cookie("AIROS_SESSIONID")
			if err != nil || (v8 && r.Header.Get("X-CSRF-ID") != "csrf9") {
				http.Error(w, "no", 401)
				return
			}
			_ = c
			if v8 {
				fmt.Fprint(w, `{"wireless":{"mode":"sta-ptp","sta":[{"signal":-58,"remote":{"signal":-60}}]}}`)
			} else {
				fmt.Fprint(w, `{"wireless":{"mode":"sta","signal":-61,"rssi":35}}`)
			}
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestAirOS(t *testing.T) {
	g := catalogoEmbebido(t)
	for _, caso := range []struct {
		nombre string
		v8     bool
		dbm    int
	}{{"v6 login clásico", false, -61}, {"v8.5 api/auth", true, -58}} {
		t.Run(caso.nombre, func(t *testing.T) {
			srv := simAirOS(caso.v8)
			defer srv.Close()
			r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
			if r == nil || r.ID != "airos" {
				t.Fatalf("huella: %v", r)
			}
			s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "ubnt", "ubnt")
			if err != nil {
				t.Fatal(err)
			}
			if rol := recetas.Rol(ctx(t), r, s); rol != recetas.RolEstacion {
				t.Fatalf("rol = %q", rol)
			}
			v, err := recetas.Leer(ctx(t), r, s)
			if err != nil || v == nil || *v != caso.dbm {
				t.Fatalf("leer = %v, %v", v, err)
			}
		})
	}
}

// --------------------------------------------------------------- MikroTik

func simMikroTik(paquete, cuerpo string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Server", "MikroTik")
			fmt.Fprint(w, "<html>RouterOS router configuration page</html>")
			return
		}
		u, p, ok := r.BasicAuth()
		if !ok || u != "admin" || p != "" {
			http.Error(w, `{"error":401}`, 401)
			return
		}
		if r.URL.Path == "/rest/interface/"+paquete+"/registration-table" {
			fmt.Fprint(w, cuerpo)
			return
		}
		http.Error(w, `{"error":400,"message":"no such command"}`, 400)
	}))
}

func TestMikroTik(t *testing.T) {
	g := catalogoEmbebido(t)
	for _, caso := range []struct {
		paquete, cuerpo string
		dbm             int
	}{
		{"wireless", `[{"signal-strength":"-65dBm@MCS15","tx-ccq":"90%"}]`, -65},
		{"wifi", `[{"signal":-59}]`, -59},
	} {
		t.Run(caso.paquete, func(t *testing.T) {
			srv := simMikroTik(caso.paquete, caso.cuerpo)
			defer srv.Close()
			r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
			if r == nil || r.ID != "mikrotik" {
				t.Fatalf("huella: %v", r)
			}
			s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "")
			if err != nil {
				t.Fatal(err)
			}
			v, err := recetas.Leer(ctx(t), r, s)
			if err != nil || v == nil || *v != caso.dbm {
				t.Fatalf("leer = %v, %v", v, err)
			}
		})
	}
	srv := simMikroTik("wifi", `[]`)
	defer srv.Close()
	_, err := recetas.Entrar(ctx(t), g.Receta("mikrotik"), objetivo(srv), "admin", "mala")
	var ea *recetas.ErrAcceso
	if !errors.As(err, &ea) || !strings.Contains(ea.Mensaje, "incorrectos") {
		t.Fatalf("clave mala: %v", err)
	}
}

// --------------------------------------------------------------- Cambium ePMP

func TestCambium(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			fmt.Fprint(w, "<html>ePMP 1000</html>")
		case r.URL.Path == "/cgi-bin/luci" && r.Method == http.MethodPost:
			_ = r.ParseForm()
			if r.PostForm.Get("username") == "dashboard" {
				fmt.Fprint(w, `{"sess":"abc123def"}`)
				return
			}
			if r.PostForm.Get("password") != "admin" {
				fmt.Fprint(w, `{"msg":"auth_failed"}`)
				return
			}
			fmt.Fprint(w, `{"stok":"tok42"}`)
		case strings.HasPrefix(r.URL.Path, "/cgi-bin/luci/;stok=tok42/admin/get_ealign"):
			fmt.Fprint(w, `{"rssi":"-64 dBm"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
	if r == nil || r.ID != "cambium" {
		t.Fatalf("huella: %v", r)
	}
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "admin")
	if err != nil {
		t.Fatal(err)
	}
	v, err := recetas.Leer(ctx(t), r, s)
	if err != nil || v == nil || *v != -64 {
		t.Fatalf("leer = %v, %v", v, err)
	}
	if _, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "x"); err == nil {
		t.Fatal("clave mala aceptada")
	}
}

// --------------------------------------------------------------- marcas solo detectadas

func TestMarcasSoloDetectadas(t *testing.T) {
	g := catalogoEmbebido(t)
	casos := map[string]string{
		"tenda": "<html>Tenda O3</html>",
	}
	for id, html := range casos {
		t.Run(id, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, html) }))
			defer srv.Close()
			r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
			if r == nil || r.ID != id {
				t.Fatalf("huella = %v", r)
			}
			if _, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "admin"); !errors.Is(err, recetas.ErrNoLista) {
				t.Fatalf("esperaba ErrNoLista, %v", err)
			}
		})
	}
}

func TestPanelDesconocido(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html>Impresora</html>") }))
	defer srv.Close()
	if r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas); r != nil {
		t.Fatalf("no debía reconocer: %v", r.ID)
	}
}

// --------------------------------------------------------------- TP-Link Pharos (según firmware 2.2.4/2.3.2)

func md5Mayus(t string) string { return strings.ToUpper(fmt.Sprintf("%x", md5.Sum([]byte(t)))) }

func TestPharos(t *testing.T) {
	g := catalogoEmbebido(t)
	const nonce = "N0NCE123"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "COOKIE", Value: nonce, Path: "/"})
			fmt.Fprint(w, "<html>TP-LINK PharOS CPE510</html>")
		case "/data/version.json":
			if r.Method == http.MethodPost {
				_ = r.ParseForm()
				quiero := "admin:" + md5Mayus(md5Mayus("admin")+":"+nonce)
				if r.PostForm.Get("encoded") != quiero || r.PostForm.Get("nonce") != nonce {
					fmt.Fprint(w, `{"status": 1, "failedCount": 1}`)
					return
				}
				fmt.Fprint(w, `{"status": 0}`)
				return
			}
			fmt.Fprint(w, `{"success":true,"data":{"mode":"client","devInfo":"CPE510"}}`)
		case "/data/antennaAlignment.json":
			fmt.Fprint(w, `{"success":true,"data":{"signalStrength":-58,"noiseStrength":-95}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
	if r == nil || r.ID != "pharos" {
		t.Fatalf("huella: %v", r)
	}
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if rol := recetas.Rol(ctx(t), r, s); rol != recetas.RolEstacion {
		t.Fatalf("rol = %q", rol)
	}
	if v, err := recetas.Leer(ctx(t), r, s); err != nil || v == nil || *v != -58 {
		t.Fatalf("leer = %v, %v", v, err)
	}
	_, err = recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "mala")
	var ea *recetas.ErrAcceso
	if !errors.As(err, &ea) || !strings.Contains(ea.Mensaje, "incorrectos") {
		t.Fatalf("clave mala: %v", err)
	}
}

// --------------------------------------------------------------- EnGenius LuCI (según firmware 3.9.3.2)

func TestEnGenius(t *testing.T) {
	g := catalogoEmbebido(t)
	const stok = "0123456789abcdef0123456789abcdef"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			fmt.Fprint(w, "<html>EnGenius EnStation5-AC</html>")
		case r.URL.Path == "/cgi-bin/luci" && r.Method == http.MethodPost:
			_ = r.ParseForm()
			if r.PostForm.Get("password") != fmt.Sprintf("%x", md5.Sum([]byte("admin\n"))) {
				w.WriteHeader(403)
				fmt.Fprint(w, "<html>login sysauth</html>")
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "sysauth", Value: "abc", Path: "/"})
			http.Redirect(w, r, "/cgi-bin/luci/;stok="+stok+"/admin/status/overview/", http.StatusFound)
		case strings.HasPrefix(r.URL.Path, "/cgi-bin/luci/;stok="+stok+"/admin/status/overview"):
			if r.URL.Query().Get("status") == "1" {
				fmt.Fprint(w, `{"wifinets":[{"networks":[{"ifname":"ath1","signal":-61,"noise":-96}]}]}`)
				return
			}
			fmt.Fprint(w, "<html>overview</html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
	if r == nil || r.ID != "engenius" {
		t.Fatalf("huella: %v", r)
	}
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if s.Vars["stok"] != stok {
		t.Fatalf("stok = %q", s.Vars["stok"])
	}
	if v, err := recetas.Leer(ctx(t), r, s); err != nil || v == nil || *v != -61 {
		t.Fatalf("leer = %v, %v", v, err)
	}
}

// --------------------------------------------------------------- LigoWave (según NetXMS / ONEKEY)

func TestLigoWave(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, "<html>LigoWave LigoDLB</html>")
		case "/cgi-bin/main.cgi/login":
			var b struct{ Username, Password string }
			if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&b) != nil ||
				b.Username != "admin" || b.Password != `ad"min01` {
				fmt.Fprint(w, `{"message":"Incorrect username or password","status":false}`)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "token", Value: "t1", Path: "/"})
			fmt.Fprint(w, `{"status":true}`)
		case "/cgi-bin/main.cgi/status":
			if c, err := r.Cookie("token"); err != nil || c.Value != "t1" {
				http.Error(w, "no", 401)
				return
			}
			fmt.Fprint(w, `{"wirelessInformation":{"peers":[{"mac":"aa","signal":[-57,-59]}]},"remoteInformation":[{"wireless":{"signal":[-60,-62]}}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r := recetas.Huella(ctx(t), objetivo(srv), g.Actual().Marcas)
	if r == nil || r.ID != "ligowave" {
		t.Fatalf("huella: %v", r)
	}
	// contraseña con comillas: comprueba el escapado JSON
	s, err := recetas.Entrar(ctx(t), r, objetivo(srv), "admin", `ad"min01`)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := recetas.Leer(ctx(t), r, s); err != nil || v == nil || *v != -57 {
		t.Fatalf("leer = %v, %v", v, err)
	}
	_, err = recetas.Entrar(ctx(t), r, objetivo(srv), "admin", "x")
	var ea *recetas.ErrAcceso
	if !errors.As(err, &ea) || !strings.Contains(ea.Mensaje, "incorrectos") {
		t.Fatalf("clave mala: %v", err)
	}
}

// --------------------------------------------------------------- Mimosa (API REST del manual oficial)

func TestMimosa(t *testing.T) {
	g := catalogoEmbebido(t)
	rest := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprint(w, "<html>Mimosa B5</html>")
			return
		}
		if !rest {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if q.Get("username") != "api" || q.Get("password") != "p&ss" {
			http.Error(w, "no", 401)
			return
		}
		switch r.URL.Path {
		case "/core/api/service/device-info":
			fmt.Fprint(w, "<DeviceInfo><DeviceMode>Station</DeviceMode></DeviceInfo>")
		case "/core/api/service/status":
			fmt.Fprint(w, "<Status><SignalStrength>-58.0753</SignalStrength><Noise>-88.627</Noise></Status>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	r := g.Receta("mimosa")
	r2 := *r
	r2.Esquemas = []string{"http"} // el simulador no tiene HTTPS
	s, err := recetas.Entrar(ctx(t), &r2, objetivo(srv), "api", "p&ss")
	if err != nil {
		t.Fatal(err)
	}
	if rol := recetas.Rol(ctx(t), &r2, s); rol != recetas.RolEstacion {
		t.Fatalf("rol = %q", rol)
	}
	if v, err := recetas.Leer(ctx(t), &r2, s); err != nil || v == nil || *v != -58 {
		t.Fatalf("leer = %v, %v", v, err)
	}
	rest = false
	_, err = recetas.Entrar(ctx(t), &r2, objetivo(srv), "api", "p&ss")
	var ea *recetas.ErrAcceso
	if !errors.As(err, &ea) || !strings.Contains(ea.Mensaje, "REST Management") {
		t.Fatalf("sin REST: %v", err)
	}
}

// Una Todaair con contraseña propia: el escaneo solo sabe la estación y la señal si prueba la
// contraseña guardada (antes solo probaba la de fábrica).
func TestEscaneoConContraseñaGuardada(t *testing.T) {
	g := catalogoEmbebido(t)
	srv := simGargoyleClave("sta", "-64", "mi-clave")
	defer srv.Close()
	r := g.Receta("gargoyle")
	if rol, v, _ := descubrimiento.RolConCredenciales(ctx(t), r, objetivo(srv), nil); rol != "" || v != nil {
		t.Fatalf("solo con la de fábrica no debía entrar: %q %v", rol, v)
	}
	rol, v, _ := descubrimiento.RolConCredenciales(ctx(t), r, objetivo(srv), []descubrimiento.Credencial{{Usuario: "", Clave: "mi-clave"}})
	if rol != recetas.RolEstacion || v == nil || *v != -64 {
		t.Fatalf("con la guardada: %q %v", rol, v)
	}
}
