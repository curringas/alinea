// Package servidor expone la API local y las páginas. Mantiene las mismas rutas y
// respuestas JSON que el prototipo en Python para que la interfaz funcione igual.
package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"alinea/internal/actualizacion"
	"alinea/internal/catalogo"
	"alinea/internal/descubrimiento"
	"alinea/internal/idioma"
	"alinea/internal/informe"
	"alinea/internal/lectura"
	"alinea/internal/recetas"
	"alinea/internal/sistema"
	"alinea/web"
)

// Config del servidor.
type Config struct {
	Puerto      int
	Version     string
	ArchivoSSID string
	Catalogo    *catalogo.Gestor
	Sistema     sistema.Sistema
	Reiniciar   func() // reinicia el proceso (botón ↻ desde un navegador)
	// Para pruebas: hosts a escanear (si nil, la /24 de la IP local) e InfoRol.
	Hosts   func() []string
	InfoRol descubrimiento.InfoRol
	IPLocal func() string
	// Informes: URL base del receptor (vacía = la de Alinea).
	URLInformes string
	// Carpeta de datos del usuario (preferencias). Vacía = sin informes automáticos.
	Carpeta string
	// Actualizacion dice si hay una versión nueva publicada ("" si no, o si no se sabe).
	Actualizacion interface{ Nueva() string }
	// Instalador actualiza la app con un clic (nil = no disponible).
	Instalador Instalador
	// SoloMovil: la app del móvil (Android, iOS). Un solo aparato busca, mide y pita: sin QR ni
	// Wi-Fi propia, y /medir lleva directamente al medidor (/movil).
	SoloMovil bool
}

// Instalador: lo que el servidor necesita de actualizacion.Instalador.
type Instalador interface {
	Disponible() bool
	Empezar() bool
	Estado() actualizacion.Estado
}

// Servidor HTTP.
type Servidor struct {
	cfg      Config
	medidor  *lectura.Medidor
	medir    map[string]*template.Template // por idioma
	registro *informe.Registro
	movilMu  sync.Mutex
	movilVis time.Time // última vez que el móvil pidió la señal
	captura  *informe.Captura
	enviador *informe.Enviador
	auto     informesAuto
	// analizando: una búsqueda cada vez. Dos a la vez (p. ej. el ordenador y el móvil, o la
	// ventana al abrirse y otra pantalla) entran a la vez en la misma antena y algunas marcas
	// invalidan la primera sesión: una de las dos salía vacía.
	analizando sync.Mutex
}

// Nuevo crea el servidor.
func Nuevo(cfg Config) (*Servidor, error) {
	if cfg.IPLocal == nil {
		cfg.IPLocal = sistema.IPLocal
	}
	if cfg.Hosts == nil {
		cfg.Hosts = func() []string { return descubrimiento.Hosts(cfg.IPLocal()) }
	}
	if cfg.InfoRol == nil {
		cfg.InfoRol = func(ctx context.Context, r *recetas.Receta, ip string) (string, *int, bool) {
			// la contraseña guardada para esa antena (si la hay) antes que la de fábrica
			var guardada []descubrimiento.Credencial
			if c, err := cfg.Sistema.LeerCredencial(ip); err == nil && c != nil && c.Firmware == r.ID {
				guardada = append(guardada, descubrimiento.Credencial{Usuario: c.User, Clave: c.Pw})
			}
			return descubrimiento.RolConCredenciales(ctx, r, ip, guardada)
		}
	}
	fuente, err := web.Archivos.ReadFile("medir.html")
	if err != nil {
		return nil, err
	}
	medir := map[string]*template.Template{}
	for _, l := range []string{idioma.ES, idioma.EN} {
		t, err := template.New("medir.html").Parse(string(idioma.Pagina(l, "medir.html", fuente)))
		if err != nil {
			return nil, err
		}
		medir[l] = t
	}
	if cfg.URLInformes == "" {
		cfg.URLInformes = informe.URLPorDefecto
	}
	reg := informe.NuevoRegistro(60)
	recetas.Observador = reg.Añadir
	return &Servidor{cfg: cfg, medidor: lectura.Nuevo(), medir: medir, registro: reg,
		captura: informe.NuevaCaptura(), enviador: informe.NuevoEnviador(cfg.URLInformes)}, nil
}

// Handler devuelve el manejador HTTP.
func (s *Servidor) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /signal", s.signal)
	m.HandleFunc("GET /ssid", s.ssid)
	m.HandleFunc("GET /scan", s.scan)
	m.HandleFunc("GET /analyze", s.analyze)
	m.HandleFunc("GET /catalog", s.catalog)
	m.HandleFunc("GET /validate", s.validate)
	m.HandleFunc("GET /netstatus", s.netstatus)
	m.HandleFunc("GET /version", s.version)
	m.HandleFunc("POST /actualizar", s.actualizar)
	m.HandleFunc("GET /actualizar/estado", s.actualizarEstado)
	m.HandleFunc("GET /medir", s.paginaMedir)
	m.HandleFunc("GET /plataforma.js", s.plataforma)
	m.HandleFunc("GET /movil", s.archivo("movil.html", "text/html; charset=utf-8"))
	m.HandleFunc("GET /meter", s.archivo("movil.html", "text/html; charset=utf-8"))
	m.HandleFunc("GET /icono.svg", s.archivo("icono.svg", "image/svg+xml"))
	m.HandleFunc("GET /qrcode.min.js", s.archivo("qrcode.min.js", "application/javascript"))
	m.HandleFunc("GET /informe.js", s.archivo("informe.js", "application/javascript"))
	m.HandleFunc("GET /medicion.js", s.archivo("medicion.js", "application/javascript"))
	m.HandleFunc("GET /estilo.css", s.archivo("estilo.css", "text/css; charset=utf-8"))
	m.HandleFunc("GET /iconos.svg", s.archivo("iconos.svg", "image/svg+xml"))
	m.HandleFunc("GET /fuentes/{f}", func(w http.ResponseWriter, r *http.Request) {
		f := r.PathValue("f")
		if !strings.HasSuffix(f, ".woff2") || strings.ContainsAny(f, "/\\") {
			http.NotFound(w, r)
			return
		}
		s.archivo("fuentes/"+f, "font/woff2")(w, r)
	})
	m.HandleFunc("POST /captura/cancelar", func(w http.ResponseWriter, _ *http.Request) {
		s.captura.Terminar()
		s.ok(w, map[string]any{"ok": true})
	})
	m.HandleFunc("GET /", s.archivo("asistente.html", "text/html; charset=utf-8"))
	m.HandleFunc("POST /connect", s.connect)
	m.HandleFunc("GET /leer", s.leerEstacion)
	m.HandleFunc("GET /hotspot", soloLocal(s.hotspot))
	m.HandleFunc("POST /hotspot/activar", soloLocal(s.hotspotActivar))
	// Pausa y reinicio de la medición: valen para todas las pantallas (ordenador y móvil).
	m.HandleFunc("POST /medicion/pausa", func(w http.ResponseWriter, r *http.Request) {
		s.medidor.Pausar(r.URL.Query().Get("pausado") == "1")
		s.ok(w, map[string]any{"ok": true})
	})
	m.HandleFunc("POST /medicion/reiniciar", func(w http.ResponseWriter, _ *http.Request) {
		s.medidor.Reiniciar()
		s.medidor.Ultimo() // volver a medir ya
		s.ok(w, map[string]any{"ok": true})
	})
	m.HandleFunc("POST /parar", func(w http.ResponseWriter, _ *http.Request) { s.Reiniciar(); s.ok(w, map[string]any{"ok": true}) })
	m.HandleFunc("POST /open-sharing", s.openSharing)
	m.HandleFunc("POST /restart", s.restart)
	m.HandleFunc("POST /catalogo/actualizar", s.actualizarCatalogo)
	m.HandleFunc("POST /informe/preparar", s.informePreparar)
	m.HandleFunc("POST /informe/enviar", s.informeEnviar)
	m.HandleFunc("GET /informe/auto", s.informeAutoEstado)
	m.HandleFunc("POST /informe/auto", s.informeAutoFijar)
	m.HandleFunc("POST /captura/iniciar", s.capturaIniciar)
	m.HandleFunc("GET /captura/estado", s.capturaEstado)
	m.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
		s.json(w, map[string]any{"ok": false, "error": "ruta desconocida"}, http.StatusNotFound)
	})
	return cabeceras(m)
}

func cabeceras(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Add("Vary", "Accept-Language, Cookie")
		if idioma.Detectar(r) == idioma.EN { // los mensajes del núcleo en las respuestas JSON, en inglés
			t := &traductor{ResponseWriter: w, code: http.StatusOK}
			h.ServeHTTP(t, r)
			t.terminar()
			return
		}
		h.ServeHTTP(w, r)
	})
}

// traductor guarda las respuestas JSON para traducir sus mensajes antes de enviarlas; el resto
// (páginas, que ya se sirven traducidas, imágenes, fuentes) pasa sin tocar.
type traductor struct {
	http.ResponseWriter
	code     int
	decidido bool
	json     bool
	buf      bytes.Buffer
}

func (t *traductor) decidir() {
	if !t.decidido {
		t.decidido = true
		t.json = strings.HasPrefix(t.Header().Get("Content-Type"), "application/json")
		if !t.json {
			t.ResponseWriter.WriteHeader(t.code)
		}
	}
}

func (t *traductor) WriteHeader(code int) { t.code = code; t.decidir() }

func (t *traductor) Write(b []byte) (int, error) {
	t.decidir()
	if t.json {
		return t.buf.Write(b)
	}
	return t.ResponseWriter.Write(b)
}

func (t *traductor) terminar() {
	t.decidir()
	if t.json {
		t.Header().Del("Content-Length")
		t.ResponseWriter.WriteHeader(t.code)
		_, _ = t.ResponseWriter.Write(idioma.Mensajes(idioma.EN, t.buf.Bytes()))
	}
}

func (s *Servidor) json(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Servidor) ok(w http.ResponseWriter, v any) { s.json(w, v, http.StatusOK) }

func (s *Servidor) archivo(nombre, tipo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := web.Archivos.ReadFile(nombre)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", tipo)
		if strings.HasSuffix(nombre, ".html") || strings.HasSuffix(nombre, ".js") {
			b = idioma.Pagina(idioma.Detectar(r), nombre, b)
		}
		if nombre == "icono.svg" || nombre == "qrcode.min.js" || strings.HasPrefix(nombre, "fuentes/") { // no cambian entre versiones
			w.Header().Set("Cache-Control", "max-age=3600")
		} // el resto (páginas y scripts de la app) se revalida siempre: no-store del middleware
		_, _ = w.Write(b)
	}
}

// --------------------------------------------------------------------------- red

type estadoRed struct {
	Lan     string  `json:"lan"`
	Kind    string  `json:"kind"`
	SSID    *string `json:"ssid"`
	Sharing bool    `json:"sharing"`
	Hot     string  `json:"hot"`
}

func (s *Servidor) estadoRed() estadoRed {
	lan := s.cfg.IPLocal()
	kind := s.cfg.Sistema.TipoConexion(lan)
	if kind == "" {
		kind = "red"
	}
	// Dirección del ordenador en su propia Wi-Fi: fija en cada sistema (Mac: Compartir
	// Internet; Windows: Zona con cobertura inalámbrica móvil).
	hot := "192.168.2.1"
	if s.cfg.Sistema.Nombre() == "windows" {
		hot = "192.168.137.1"
	}
	e := estadoRed{Lan: lan, Kind: kind, Hot: hot}
	if v := s.ssidActual(); v != "" {
		e.SSID = &v
	}
	if h := s.cfg.Sistema.IPHotspot(); h != "" {
		e.Sharing, e.Hot = true, h
	}
	return e
}

func (s *Servidor) netstatus(w http.ResponseWriter, _ *http.Request) { s.ok(w, s.estadoRed()) }

// ssidActual: el nombre de la Wi-Fi lo da la ventana de Mac (archivo) o el propio sistema (Windows).
func (s *Servidor) ssidActual() string {
	if v := sistema.LeerSSID(s.cfg.ArchivoSSID); v != "" {
		return v
	}
	return s.cfg.Sistema.SSID()
}

func (s *Servidor) ssid(w http.ResponseWriter, _ *http.Request) {
	var v *string
	if x := s.ssidActual(); x != "" {
		v = &x
	}
	s.ok(w, map[string]any{"ssid": v})
}

func (s *Servidor) version(w http.ResponseWriter, _ *http.Request) {
	var nueva any
	if s.cfg.Actualizacion != nil {
		if v := s.cfg.Actualizacion.Nueva(); v != "" {
			nueva = v
		}
	}
	actualizable := nueva != nil && s.cfg.Instalador != nil && s.cfg.Instalador.Disponible()
	s.ok(w, map[string]any{"nucleo": s.cfg.Version, "catalogo": s.cfg.Catalogo.Estado(),
		"sistema": s.cfg.Sistema.Nombre(), "nueva": nueva, "actualizable": actualizable,
		"web": "https://alinea.palabrea.com/"})
}

// actualizar empieza a descargar e instalar la versión nueva; el progreso, en /actualizar/estado.
func (s *Servidor) actualizar(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.Instalador == nil || !s.cfg.Instalador.Disponible() {
		s.ok(w, map[string]any{"ok": false, "error": "En este ordenador no se puede actualizar con un clic: descárgala desde la web."})
		return
	}
	s.cfg.Instalador.Empezar()
	s.ok(w, map[string]any{"ok": true})
}

func (s *Servidor) actualizarEstado(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.Instalador == nil {
		s.ok(w, actualizacion.Estado{})
		return
	}
	s.ok(w, s.cfg.Instalador.Estado())
}

func (s *Servidor) openSharing(w http.ResponseWriter, _ *http.Request) {
	err := s.cfg.Sistema.AbrirAjustesCompartir()
	s.ok(w, map[string]any{"ok": err == nil})
}

func (s *Servidor) restart(w http.ResponseWriter, _ *http.Request) {
	s.ok(w, map[string]any{"ok": true})
	if s.cfg.Reiniciar != nil {
		go func() { time.Sleep(300 * time.Millisecond); s.cfg.Reiniciar() }()
	}
}

func (s *Servidor) actualizarCatalogo(w http.ResponseWriter, r *http.Request) {
	nuevo, err := s.cfg.Catalogo.ActualizarSiToca(r.Context(), true)
	res := map[string]any{"ok": err == nil, "nuevo": nuevo, "catalogo": s.cfg.Catalogo.Estado()}
	if err != nil {
		res["error"] = err.Error()
	}
	s.ok(w, res)
}

// --------------------------------------------------------------------------- catálogo y escaneo

// catalog devuelve las marcas en el orden del catálogo (la interfaz lo usa en el desplegable).
func (s *Servidor) catalog(w http.ResponseWriter, _ *http.Request) {
	c := s.cfg.Catalogo.Actual()
	var b bytes.Buffer
	b.WriteByte('{')
	for i, r := range c.Marcas {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(r.ID)
		ips := r.Fabrica.IPs
		if ips == nil {
			ips = []string{}
		}
		v, _ := json.Marshal(map[string]any{
			"name": r.Nombre, "verified": r.Verificada, "only_pw": r.Fabrica.SoloClave,
			"user": r.Fabrica.Usuario, "pw": r.Fabrica.Clave, "ips": ips, "models": r.Modelos,
			"ready": r.Lista(),
		})
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b.Bytes())
}

// escanear busca las antenas y devuelve también cuántos equipos de la red tienen panel web.
// Si no responde ninguno (ni el router), repite una vez tras una pausa: en el iPhone la
// primera búsqueda sale vacía mientras se acepta el permiso de Red local, y la WiFi puede
// estar despertando.
func (s *Servidor) escanear(ctx context.Context) ([]*descubrimiento.Antena, int, int) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	hosts := s.cfg.Hosts()
	marcas := s.cfg.Catalogo.Actual().Marcas
	found, vivos := descubrimiento.Escanear(ctx, hosts, marcas)
	if vivos == 0 && len(hosts) > 0 {
		select {
		case <-time.After(esperaReintentoBusqueda):
			found, vivos = descubrimiento.Escanear(ctx, hosts, marcas)
		case <-ctx.Done():
		}
	}
	return found, vivos, len(hosts)
}

// esperaReintentoBusqueda: pausa antes de repetir una búsqueda en la que no respondió nadie.
var esperaReintentoBusqueda = 3 * time.Second

func (s *Servidor) scan(w http.ResponseWriter, r *http.Request) {
	found, _, _ := s.escanear(r.Context())
	if found == nil {
		found = []*descubrimiento.Antena{}
	}
	s.ok(w, map[string]any{"found": found})
}

func (s *Servidor) analyze(w http.ResponseWriter, r *http.Request) {
	s.analizando.Lock()
	defer s.analizando.Unlock()
	found, vivos, probadas := s.escanear(r.Context())
	interceptada, sinRed := false, probadas == 0
	if len(found) == 0 {
		resumen := "sin red local en la que buscar (ni Wi-Fi ni cable)"
		if !sinRed {
			interceptada = descubrimiento.Interceptada(r.Context())
			resumen = fmt.Sprintf("%d equipos con panel web de %d direcciones probadas", vivos, probadas)
			if interceptada {
				resumen += "; red interceptada (contestan direcciones que no existen: datos móviles, VPN o proxy)"
			}
		}
		s.informeAuto("No encuentra antenas al buscar", peticionPreparar{Error: resumen})
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res := descubrimiento.Analizar(ctx, found, s.cfg.Catalogo.Receta, s.cfg.InfoRol)
	res.Interceptada, res.SinRed = interceptada, sinRed
	s.ok(w, res)
}

func ipValida(ip string) bool {
	p := net.ParseIP(ip)
	return p != nil && p.To4() != nil
}

func (s *Servidor) validate(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	res := map[string]any{"ip": ip, "firmware": nil, "name": nil, "verified": false}
	if ipValida(ip) {
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		if rc := recetas.Huella(ctx, ip, s.cfg.Catalogo.Actual().Marcas); rc != nil {
			res["firmware"], res["name"], res["verified"] = rc.ID, rc.Nombre, rc.Verificada
		} else {
			s.informeAuto("Marca no reconocida al poner la IP a mano", peticionPreparar{IP: ip})
		}
	}
	s.ok(w, res)
}

// --------------------------------------------------------------------------- conexión y señal

type peticionConectar struct {
	IP       string  `json:"ip"`
	Firmware string  `json:"firmware"`
	User     *string `json:"user"`
	Pw       *string `json:"pw"`
	Force    bool    `json:"force"`
	Otra     string  `json:"otra"` // la otra punta del enlace, si se conoce
}

func (s *Servidor) connect(w http.ResponseWriter, r *http.Request) {
	var p peticionConectar
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	_ = json.Unmarshal(body, &p)
	if p.Firmware == lectura.IDDemo { // modo demostración: antena simulada, sin red
		s.medidor.ConectarDemo()
		s.medidor.Ultimo()
		s.ok(w, map[string]any{"ok": true, "demo": true})
		return
	}
	rc := s.cfg.Catalogo.Receta(p.Firmware)
	if !ipValida(p.IP) || rc == nil {
		s.ok(w, map[string]any{"ok": false, "error": "Datos incompletos"})
		return
	}
	panel := fmt.Sprintf("http://%s", p.IP)
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	user, pw := "", ""
	responder := func(res map[string]any) {
		if res["ok"] == true && ipValida(p.Otra) && p.Otra != p.IP {
			s.medidor.FijarOtra(p.Otra)
		}
		s.ok(w, res)
		s.informeTrasConectar(rc.ID, p.IP, pw, res)
	}

	if p.User == nil && p.Pw == nil {
		if c, err := s.cfg.Sistema.LeerCredencial(p.IP); err == nil && c != nil {
			user, pw = c.User, c.Pw
			if c.Firmware != "" {
				if r2 := s.cfg.Catalogo.Receta(c.Firmware); r2 != nil {
					rc = r2
				}
			}
		} else {
			// probar las credenciales de fábrica automáticamente
			res, err := s.conectar(ctx, rc, p.IP, rc.Fabrica.Usuario, rc.Fabrica.Clave, p.Force)
			switch {
			case errors.Is(err, recetas.ErrNoLista):
				responder(map[string]any{"ok": false, "notready": true, "panel": panel})
			case err != nil:
				responder(map[string]any{"ok": false, "needcreds": true})
			default:
				responder(res)
			}
			return
		}
	} else {
		if p.User != nil {
			user = *p.User
		}
		if p.Pw != nil {
			pw = *p.Pw
		}
	}
	res, err := s.conectar(ctx, rc, p.IP, user, pw, p.Force)
	switch {
	case errors.Is(err, recetas.ErrNoLista):
		responder(map[string]any{"ok": false, "notready": true, "panel": panel})
	case err != nil:
		msg := "No pude conectar"
		var ea *recetas.ErrAcceso
		if errors.As(err, &ea) && ea.Mensaje != "" {
			msg = ea.Mensaje
		}
		responder(map[string]any{"ok": false, "error": msg})
	default:
		responder(res)
	}
}

// conectar entra y deja la antena activa; si es el AP devuelve {"ap": true}.
func (s *Servidor) conectar(ctx context.Context, rc *recetas.Receta, ip, user, pw string, force bool) (map[string]any, error) {
	err := s.medidor.Conectar(ctx, rc, ip, user, pw, force)
	if err == nil || errors.Is(err, lectura.ErrEsAP) {
		if e := s.cfg.Sistema.GuardarCredencial(ip, sistema.Credencial{User: user, Pw: pw, Firmware: rc.ID}); e != nil &&
			!errors.Is(e, sistema.ErrNoDisponible) {
			log.Printf("no pude guardar la credencial: %v", e)
		}
	}
	if errors.Is(err, lectura.ErrEsAP) {
		return map[string]any{"ok": false, "ap": true}, nil
	}
	if err != nil {
		return nil, err
	}
	s.medidor.Ultimo() // empezar a leer ya: la primera cifra llega antes al móvil
	return map[string]any{"ok": true}, nil
}

func (s *Servidor) signal(w http.ResponseWriter, r *http.Request) {
	v, edad, activa := s.medidor.Ultimo()
	s.movilMu.Lock()
	if r.URL.Query().Get("origen") != "ordenador" {
		s.movilVis = time.Now() // la pide el medidor del móvil
	}
	movil := time.Since(s.movilVis) < 3*time.Second
	s.movilMu.Unlock()
	res := map[string]any{"dbm": v, "movil": movil}
	if !activa {
		res["parado"] = true // no hay antena activa (se pulsó Parar o aún no se ha conectado)
	}
	if v != nil {
		res["edad_ms"] = edad.Milliseconds()
	} else if a := s.medidor.Aviso(); a != "" && activa {
		res["aviso"] = a // sin_enlace / sin_respuesta: la pantalla explica qué comprobar
	}
	if activa && s.medidor.EsDemo() {
		res["demo"] = true // la pantalla avisa de que la señal es simulada
	}
	if activa {
		e := s.medidor.Estado() // lo mismo en el ordenador y en el móvil
		res["pausado"], res["mejor"], res["comprobaciones"], res["historial"] = e.Pausado, e.Mejor, e.Comprobaciones, e.Historial
	}
	s.ok(w, res)
}

// --------------------------------------------------------------------------- página /medir

type datosMedir struct {
	Sit, OptaSub, OptbSub  template.HTML
	LanURL, HotURL, RedLan string
	Sharing                bool
	HotDetecta             bool // el sistema sabe detectar si la Wi-Fi propia está activa (Mac)
	Windows                bool
	ST0                    map[string]any
}

// plataforma dice a las páginas dónde se están viendo: en la app del móvil (un solo aparato) o
// con un ordenador. Va antes que el resto de scripts para que las páginas ajusten sus textos.
func (s *Servidor) plataforma(w http.ResponseWriter, r *http.Request) {
	lang := idioma.Detectar(r)
	voz := map[string]string{idioma.ES: "es-ES", idioma.EN: "en-US"}[lang]
	b, _ := json.Marshal(map[string]any{"movil": s.cfg.SoloMovil, "sistema": s.cfg.Sistema.Nombre(), "idioma": lang, "voz": voz})
	w.Header().Set("Content-Type", "application/javascript")
	_, _ = w.Write([]byte("window.ALINEA=" + string(b) + ";\n" +
		// App de Android: sus mensajes (abrir enlaces, reiniciar) van por el objeto AlineaAndroid.
		"if(window.AlineaAndroid&&!window.alineaApp)window.alineaApp=function(m){window.AlineaAndroid.mensaje(String(m));};\n" +
		// Su WebView no trae síntesis de voz: se imita la parte que usa el medidor con la voz del sistema.
		// La app de Android habla en el idioma de la interfaz (idioma() puede faltar en versiones antiguas).
		"if(window.AlineaAndroid&&window.AlineaAndroid.idioma)window.AlineaAndroid.idioma(window.ALINEA.idioma);\n" +
		"if(window.AlineaAndroid&&!window.speechSynthesis){window.SpeechSynthesisUtterance=function(t){this.text=t;this.lang=window.ALINEA.voz;this.rate=1;};" +
		"window.speechSynthesis={speak:function(u){window.AlineaAndroid.hablar(String(u.text),+u.rate||1);},cancel:function(){window.AlineaAndroid.callar();}};}\n"))
}

func (s *Servidor) paginaMedir(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SoloMovil {
		http.Redirect(w, r, "/movil", http.StatusFound)
		return
	}
	e := s.estadoRed()
	lang := idioma.Detectar(r)
	T := func(s string) string { return idioma.T(lang, s) }
	ssid := ""
	if e.SSID != nil {
		ssid = *e.SSID
	}
	conn := map[string]string{"cable": T("por cable"), "wifi": T("por Wi-Fi")}[e.Kind]
	redtxt := T("tu red")
	if ssid != "" {
		redtxt = fmt.Sprintf(T("la red %s"), "<b>“"+html.EscapeString(ssid)+"”</b>")
	}
	sit := fmt.Sprintf(T("Tu ordenador está conectado %s a %s (%s)."), conn, redtxt, "<b>"+html.EscapeString(e.Lan)+"</b>")
	if conn == "" {
		sit = fmt.Sprintf(T("Tu ordenador está conectado a %s (%s)."), redtxt, "<b>"+html.EscapeString(e.Lan)+"</b>")
	}
	if e.Sharing {
		sit += " &nbsp;·&nbsp; " + T("Además está <b>compartiendo su propia Wi-Fi</b>.")
	} else if s.cfg.Sistema.Nombre() == "mac" {
		sit += " &nbsp;·&nbsp; " + T("No está compartiendo ninguna Wi-Fi propia.")
	}
	reda := T("la Wi-Fi de tu router (la misma red del ordenador)")
	if ssid != "" {
		reda = fmt.Sprintf(T("la Wi-Fi %s"), "“"+ssid+"”")
	}
	optb := T("Para sitios sin Wi-Fi. Te digo cómo activarla.")
	if e.Sharing {
		optb = T("Tu ordenador ya la comparte: entra en esa red.")
	}
	d := datosMedir{
		Sit:     template.HTML(sit), //nolint:gosec // construido arriba con valores escapados
		OptaSub: template.HTML(html.EscapeString(fmt.Sprintf(T("El móvil debe entrar en %s. Suele llegar más lejos."), reda))),
		OptbSub: template.HTML(html.EscapeString(optb)),
		LanURL:  fmt.Sprintf("http://%s:%d/movil", e.Lan, s.cfg.Puerto),
		HotURL:  fmt.Sprintf("http://%s:%d/movil", e.Hot, s.cfg.Puerto),
		RedLan:  html.EscapeString(reda),
		Sharing: e.Sharing, HotDetecta: s.cfg.Sistema.Nombre() != "otro", Windows: s.cfg.Sistema.Nombre() == "windows",
		ST0: map[string]any{"lan": e.Lan, "kind": e.Kind, "sharing": e.Sharing},
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.medir[lang].Execute(w, d); err != nil {
		log.Printf("plantilla medir: %v", err)
	}
}

// Reiniciar vuelve al estado inicial sin relanzar el proceso (ventana propia en Windows).
func (s *Servidor) Reiniciar() {
	s.medidor.Parar()
	s.captura.Terminar()
	s.registro.Vaciar()
}

// leerEstacion lee la señal de una estación (para el diagrama del inicio cuando el escaneo no
// pudo leerla a la primera). Usa la credencial guardada o la de fábrica. No toca la antena
// activa. Solo lee si la receta dice que la antena es la estación.
func (s *Servidor) leerEstacion(w http.ResponseWriter, r *http.Request) {
	ip, fw := r.URL.Query().Get("ip"), r.URL.Query().Get("firmware")
	rc := s.cfg.Catalogo.Receta(fw)
	if !ipValida(ip) || rc == nil || !rc.Lista() {
		s.ok(w, map[string]any{"dbm": nil, "enlace": false})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	user, pw := rc.Fabrica.Usuario, rc.Fabrica.Clave
	if c, err := s.cfg.Sistema.LeerCredencial(ip); err == nil && c != nil && c.Firmware == fw {
		user, pw = c.User, c.Pw
	}
	ses, err := recetas.Entrar(ctx, rc, ip, user, pw)
	if err != nil || (rc.Rol != nil && recetas.Rol(ctx, rc, ses) != recetas.RolEstacion) {
		s.ok(w, map[string]any{"dbm": nil})
		return
	}
	v, enlace := descubrimiento.LeerConPaciencia(ctx, rc, ses, ip, user, pw)
	s.ok(w, map[string]any{"dbm": v, "enlace": enlace})
}

// soloLocal: rutas que solo puede usar el propio ordenador (p. ej. la contraseña de su Wi-Fi), no
// el móvil ni nadie de la red.
func soloLocal(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			http.Error(w, "solo desde este ordenador", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func (s *Servidor) respuestaHotspot(w http.ResponseWriter, h *sistema.Hotspot, err error) {
	if errors.Is(err, sistema.ErrNoDisponible) {
		s.ok(w, map[string]any{"disponible": false})
		return
	}
	if err != nil {
		s.ok(w, map[string]any{"disponible": true, "error": err.Error()})
		return
	}
	res := map[string]any{"disponible": true, "activo": h.Activo, "ssid": h.SSID, "clave": h.Clave}
	if h.SSID != "" {
		res["qr_wifi"] = sistema.QRWifi(h.SSID, h.Clave)
	}
	s.ok(w, res)
}

// hotspot: estado de la Wi-Fi propia del ordenador (Windows), con nombre y contraseña.
func (s *Servidor) hotspot(w http.ResponseWriter, _ *http.Request) {
	h, err := s.cfg.Sistema.Hotspot()
	s.respuestaHotspot(w, h, err)
}

// hotspotActivar enciende o apaga la Wi-Fi propia del ordenador (Windows).
func (s *Servidor) hotspotActivar(w http.ResponseWriter, r *http.Request) {
	var p struct {
		Encender bool `json:"encender"`
	}
	leerJSON(r, &p)
	h, err := s.cfg.Sistema.ActivarHotspot(p.Encender)
	s.respuestaHotspot(w, h, err)
}
