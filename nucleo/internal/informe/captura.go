package informe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"regexp"
	"strings"
	"sync"
	"time"

	"alinea/internal/recetas"
)

// Captura abre el panel web de una antena a través de un proxy local y graba las peticiones
// mientras el usuario entra y abre la página de la señal. Sirve para añadir marcas nuevas sin
// que el usuario tenga que saber nada técnico. Solo escucha en 127.0.0.1.
type Captura struct {
	mu       sync.Mutex
	ip       string
	esquema  string
	srv      *http.Server
	url      string
	registro *Registro
	inicio   time.Time
}

// NuevaCaptura crea el gestor de capturas.
func NuevaCaptura() *Captura { return &Captura{registro: NuevoRegistro(400)} }

var reDominio = regexp.MustCompile(`(?i);\s*domain=[^;]*`)
var reSecure = regexp.MustCompile(`(?i);\s*secure`)

func textual(ct string) bool {
	ct = strings.ToLower(ct)
	return ct == "" || strings.Contains(ct, "text") || strings.Contains(ct, "json") ||
		strings.Contains(ct, "javascript") || strings.Contains(ct, "xml")
}

// estatico: hojas de estilo, imágenes y fuentes no aportan nada para añadir una marca.
func estatico(ruta, ct string) bool {
	ct = strings.ToLower(ct)
	if strings.HasPrefix(ct, "image/") || strings.Contains(ct, "css") || strings.HasPrefix(ct, "font/") {
		return true
	}
	ruta = strings.ToLower(ruta)
	for _, ext := range []string{".css", ".png", ".gif", ".jpg", ".jpeg", ".ico", ".svg", ".woff", ".woff2", ".ttf"} {
		if strings.HasSuffix(ruta, ext) {
			return true
		}
	}
	return false
}

// Iniciar arranca el proxy hacia la antena y devuelve la URL que debe abrir el usuario.
func (c *Captura) Iniciar(ip string, puerto int) (string, error) {
	if net.ParseIP(ip) == nil || net.ParseIP(ip).To4() == nil {
		return "", errors.New("IP no válida")
	}
	c.Terminar()
	esquema := "http"
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "80"), 2*time.Second); err == nil {
		conn.Close()
	} else if conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "443"), 2*time.Second); err == nil {
		conn.Close()
		esquema = "https"
	} else {
		return "", errors.New("la antena no responde en su panel web")
	}
	return c.arrancar(ip, esquema, fmt.Sprintf("127.0.0.1:%d", puerto))
}

// iniciarHacia (pruebas): proxy hacia host:puerto sin comprobaciones de IP.
func (c *Captura) iniciarHacia(destino, esquema string) (string, error) {
	c.Terminar()
	return c.arrancar(destino, esquema, "127.0.0.1:0")
}

func (c *Captura) arrancar(ip, esquema, escucha string) (string, error) {
	ln, err := net.Listen("tcp", escucha)
	if err != nil {
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return "", err
		}
	}
	local := ln.Addr().String()
	rp := &httputil.ReverseProxy{
		Transport: recetas.NuevoTransporte(20 * time.Second),
		Director: func(r *http.Request) {
			r.URL.Scheme, r.URL.Host, r.Host = esquema, ip, ip
			r.Header.Del("Accept-Encoding")   // texto plano, para poder grabarlo
			r.Header["X-Forwarded-For"] = nil // que el proxy no añada la IP del ordenador
			for _, h := range []string{"Origin", "Referer"} {
				if v := r.Header.Get(h); v != "" {
					r.Header.Set(h, strings.Replace(v, "http://"+local, esquema+"://"+ip, 1))
				}
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			if loc := resp.Header.Get("Location"); loc != "" {
				loc = strings.Replace(loc, "https://"+ip, "http://"+local, 1)
				resp.Header.Set("Location", strings.Replace(loc, "http://"+ip, "http://"+local, 1))
			}
			if sc := resp.Header.Values("Set-Cookie"); len(sc) > 0 {
				resp.Header.Del("Set-Cookie")
				for _, v := range sc {
					resp.Header.Add("Set-Cookie", reSecure.ReplaceAllString(reDominio.ReplaceAllString(v, ""), ""))
				}
			}
			b, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
			resp.Body.Close()
			if err != nil {
				return err
			}
			resp.Body = io.NopCloser(bytes.NewReader(b))
			resp.ContentLength = int64(len(b))
			resp.Header.Del("Content-Length")
			i := recetas.Intercambio{Cuando: time.Now(), Objetivo: ip, Metodo: resp.Request.Method,
				URL: resp.Request.URL.RequestURI(), CabecerasPet: recetas.ResumenCabeceras(resp.Request.Header),
				Estado: resp.StatusCode, CabecerasResp: recetas.ResumenCabeceras(resp.Header)}
			if v, ok := resp.Request.Context().Value(claveCuerpo{}).(string); ok {
				i.CuerpoPet = recetas.Recortar(v, recetas.MaxCuerpoRegistro)
			}
			if textual(resp.Header.Get("Content-Type")) {
				i.CuerpoResp = recetas.Recortar(string(b), recetas.MaxCuerpoRegistro)
			} else {
				i.CuerpoResp = fmt.Sprintf("[%s, %d bytes, no se graba]", resp.Header.Get("Content-Type"), len(b))
			}
			if !estatico(resp.Request.URL.Path, resp.Header.Get("Content-Type")) {
				c.registro.Añadir(i)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, "Alinea: no puedo hablar con la antena ("+err.Error()+")", http.StatusBadGateway)
		},
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			r.Body.Close()
			r.Body = io.NopCloser(bytes.NewReader(b))
			r.ContentLength = int64(len(b))
			r = r.WithContext(context.WithValue(r.Context(), claveCuerpo{}, string(b)))
		}
		rp.ServeHTTP(w, r)
	})
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	c.mu.Lock()
	c.ip, c.esquema, c.srv, c.url, c.inicio = ip, esquema, srv, "http://"+local+"/", time.Now()
	c.registro.Vaciar()
	c.mu.Unlock()
	return c.url, nil
}

type claveCuerpo struct{}

// Estado de la captura en curso.
func (c *Captura) Estado() (activa bool, ip string, peticiones int, url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.srv != nil, c.ip, len(c.registro.Copia()), c.url
}

// Terminar para el proxy y devuelve lo grabado (sin limpiar) y la IP de la antena.
func (c *Captura) Terminar() ([]recetas.Intercambio, string) {
	c.mu.Lock()
	srv, ip := c.srv, c.ip
	c.srv = nil
	c.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
	}
	return c.registro.Copia(), ip
}
