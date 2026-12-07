package recetas

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// transporteTolerante habla HTTP/1.x con las antenas aceptando respuestas mal formadas que
// el cliente estándar de Go rechaza. Por ejemplo, httpd_gargoyle (Todaair) mete una segunda
// línea de estado entre las cabeceras. Las líneas de cabecera sin «:» se descartan, como
// hace Python. Una conexión por petición (Connection: close): suficiente a 1 lectura/s.
type transporteTolerante struct {
	timeout time.Duration
}

func (t *transporteTolerante) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	host := req.URL.Host
	if req.URL.Port() == "" {
		if req.URL.Scheme == "https" {
			host = net.JoinHostPort(req.URL.Hostname(), "443")
		} else {
			host = net.JoinHostPort(req.URL.Hostname(), "80")
		}
	}
	d := net.Dialer{Timeout: 3 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, err
	}
	limite := time.Now().Add(t.timeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(limite) {
		limite = dl
	}
	_ = conn.SetDeadline(limite)
	parar := context.AfterFunc(ctx, func() { conn.Close() })

	if req.URL.Scheme == "https" {
		tc := tls.Client(conn, &tls.Config{ //nolint:gosec // antenas con certificado autofirmado
			InsecureSkipVerify: true,
			ServerName:         req.URL.Hostname(),
			MinVersion:         tls.VersionTLS10,
		})
		if err := tc.HandshakeContext(ctx); err != nil {
			parar()
			conn.Close()
			return nil, err
		}
		conn = tc
	}

	r2 := req.Clone(ctx)
	r2.Close = true
	if r2.Header.Get("User-Agent") == "" {
		r2.Header.Set("User-Agent", "Alinea")
	}
	if err := r2.Write(conn); err != nil {
		parar()
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	cabecera, err := leerCabeceraTolerante(br)
	if err != nil {
		parar()
		conn.Close()
		return nil, err
	}
	resp, err := http.ReadResponse(bufio.NewReader(io.MultiReader(bytes.NewReader(cabecera), br)), req)
	if err != nil {
		parar()
		conn.Close()
		return nil, err
	}
	resp.Body = &cuerpoConConexion{ReadCloser: resp.Body, conn: conn, parar: parar}
	return resp, nil
}

// leerCabeceraTolerante lee la línea de estado y las cabeceras y devuelve una versión limpia
// (solo líneas «Nombre: valor» válidas), terminada en línea en blanco.
func leerCabeceraTolerante(br *bufio.Reader) ([]byte, error) {
	estado, err := br.ReadString('\n')
	if err != nil && estado == "" {
		return nil, err
	}
	estado = strings.TrimRight(estado, "\r\n")
	if !strings.HasPrefix(estado, "HTTP/") {
		return nil, errors.New("respuesta HTTP no válida")
	}
	var b bytes.Buffer
	b.WriteString(estado + "\r\n")
	for i := 0; i < 200; i++ {
		l, err := br.ReadString('\n')
		l = strings.TrimRight(l, "\r\n")
		if l == "" {
			break
		}
		if k := strings.IndexByte(l, ':'); k > 0 && !strings.ContainsAny(l[:k], " \t") {
			b.WriteString(l + "\r\n")
		}
		if err != nil {
			break
		}
	}
	b.WriteString("\r\n")
	return b.Bytes(), nil
}

type cuerpoConConexion struct {
	io.ReadCloser
	conn  net.Conn
	parar func() bool
}

func (c *cuerpoConConexion) Close() error {
	err := c.ReadCloser.Close()
	c.parar()
	c.conn.Close()
	return err
}

// NuevoTransporte devuelve el transporte HTTP tolerante (para el proxy de captura).
func NuevoTransporte(timeout time.Duration) http.RoundTripper {
	return &transporteTolerante{timeout: timeout}
}
