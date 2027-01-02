// Package descubrimiento busca antenas en la red local, reconoce su marca y las agrupa en
// enlaces (dos extremos), detectando cuál es la estación que mide.
package descubrimiento

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"alinea/internal/recetas"
)

// Antena encontrada. Los nombres JSON son los que usa la interfaz web.
type Antena struct {
	IP       string `json:"ip"`
	Firmware string `json:"firmware"`
	Name     string `json:"name"`
	Verified bool   `json:"verified"`
	Online   bool   `json:"online"`
	Mode     string `json:"mode,omitempty"` // "sta" | "ap" | ""
	Measures bool   `json:"measures"`
	Signal   *int   `json:"signal"`
	Linked   bool   `json:"linked,omitempty"` // la antena dice que está enlazada (aunque no dé cifra)
	Role     string `json:"role"`
}

// Enlace: dos (o más, punto-multipunto) antenas de la misma familia.
type Enlace struct {
	Firmware  string    `json:"firmware"`
	Antennas  []*Antena `json:"antennas"`
	MeasureIP *string   `json:"measure_ip"`
	Active    bool      `json:"active"`
	Signal    *int      `json:"signal"`
	Unknown   bool      `json:"unknown"`
	// Linked: se sabe que hay enlace aunque no haya cifra: lo dice la antena que mide, o se ven las
	// dos puntas (desde una red se llega a las dos solo si una está al otro lado del radioenlace).
	Linked bool `json:"linked,omitempty"`
	Ptmp   bool `json:"ptmp,omitempty"`
}

// Analisis es la respuesta de /analyze.
type Analisis struct {
	Links   []*Enlace `json:"links"`
	Singles []*Antena `json:"singles"`
	// Interceptada: no hay antenas y algo contesta en nombre de direcciones que no existen
	// (datos móviles del operador, una VPN o un proxy): el aparato no está en la red de la antena.
	Interceptada bool `json:"intercepted,omitempty"`
	// SinRed: no hay ninguna red local en la que buscar (el móvil no está en ninguna Wi-Fi ni
	// cable; solo tiene los datos móviles).
	SinRed bool `json:"no_network,omitempty"`
}

// Hosts devuelve las 254 direcciones de la /24 de una IP.
func Hosts(ip string) []string {
	i := strings.LastIndex(ip, ".")
	if i < 0 {
		return nil
	}
	base := ip[:i]
	out := make([]string, 0, 254)
	for n := 1; n <= 254; n++ {
		out = append(out, base+"."+strconv.Itoa(n))
	}
	return out
}

func tcpAbierto(ctx context.Context, host string, puerto string) bool {
	d := net.Dialer{Timeout: 400 * time.Millisecond}
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, puerto))
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// sondasInterceptacion: direcciones reservadas para documentación (RFC 5737), que no existen en
// ninguna red. Si una acepta la conexión, algo intercepta el tráfico.
var sondasInterceptacion = []string{"192.0.2.1:80", "198.51.100.1:80", "203.0.113.1:80"}

// Interceptada dice si algo acepta conexiones a direcciones que no existen. Pasa cuando el
// tráfico no sale por la red local sino por los datos móviles del operador, una VPN o un proxy
// transparente: entonces cualquier dirección «contesta» (p. ej. con 504) y no se llega a la antena.
func Interceptada(ctx context.Context) bool {
	return len(paralelo(sondasInterceptacion, len(sondasInterceptacion), func(d string) bool {
		h, p, err := net.SplitHostPort(d)
		return err == nil && (tcpAbierto(ctx, h, p) || tcpAbierto(ctx, h, p))
	})) > 0
}

// Escanear busca, entre los hosts, los que tienen panel web y los reconoce.
// Paso 1: puertos 80/443 en paralelo (128 a la vez). Paso 2: huella HTTP (32 a la vez).
// Devuelve también cuántos equipos tienen panel web (reconocidos o no), para los informes.
func Escanear(ctx context.Context, hosts []string, marcas []recetas.Receta) ([]*Antena, int) {
	vivos := paralelo(hosts, 128, func(h string) bool {
		return tcpAbierto(ctx, h, "80") || tcpAbierto(ctx, h, "443")
	})
	var mu sync.Mutex
	var res []*Antena
	paralelo(vivos, 32, func(h string) bool {
		if r := recetas.Huella(ctx, h, marcas); r != nil {
			mu.Lock()
			res = append(res, &Antena{IP: h, Firmware: r.ID, Name: r.Nombre, Verified: r.Verificada})
			mu.Unlock()
		}
		return false
	})
	ordenarPorIP(res)
	return res, len(vivos)
}

// paralelo aplica f a cada elemento con n trabajadores y devuelve, en orden, los que dan true.
func paralelo(xs []string, n int, f func(string) bool) []string {
	ok := make([]bool, len(xs))
	sem := make(chan struct{}, n)
	var wg sync.WaitGroup
	for i, x := range xs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, x string) {
			defer wg.Done()
			defer func() { <-sem }()
			ok[i] = f(x)
		}(i, x)
	}
	wg.Wait()
	var out []string
	for i, x := range xs {
		if ok[i] {
			out = append(out, x)
		}
	}
	return out
}

func ordenarPorIP(as []*Antena) {
	clave := func(ip string) uint32 {
		p := net.ParseIP(strings.Split(ip, ":")[0]).To4()
		if p == nil {
			return 0
		}
		return uint32(p[0])<<24 | uint32(p[1])<<16 | uint32(p[2])<<8 | uint32(p[3])
	}
	for i := 1; i < len(as); i++ {
		for j := i; j > 0 && clave(as[j].IP) < clave(as[j-1].IP); j-- {
			as[j], as[j-1] = as[j-1], as[j]
		}
	}
}

// InfoRol devuelve el rol y la señal de una antena entrando con credenciales de fábrica.
// Solo lee la señal si es la estación (leer en el AP perturba el enlace en Todaair).
type InfoRol func(ctx context.Context, r *recetas.Receta, ip string) (rol string, señal *int, enlace bool)

// Credencial: usuario y contraseña a probar.
type Credencial struct{ Usuario, Clave string }

// RolConFabrica es la InfoRol que solo prueba las credenciales de fábrica.
func RolConFabrica(ctx context.Context, r *recetas.Receta, ip string) (string, *int, bool) {
	return RolConCredenciales(ctx, r, ip, nil)
}

// RolConCredenciales prueba primero las credenciales dadas (p. ej. la guardada para esa
// antena) y después las de fábrica; con la primera que entre, saca el rol y, si es la
// estación, la señal y si dice estar enlazada.
func RolConCredenciales(ctx context.Context, r *recetas.Receta, ip string, primero []Credencial) (string, *int, bool) {
	pruebas := append(append([]Credencial{}, primero...), Credencial{r.Fabrica.Usuario, r.Fabrica.Clave})
	for i, c := range pruebas {
		if i > 0 && c == pruebas[i-1] {
			continue
		}
		s, err := recetas.Entrar(ctx, r, ip, c.Usuario, c.Clave)
		if err != nil {
			continue
		}
		rol := recetas.Rol(ctx, r, s)
		if rol != recetas.RolEstacion {
			return rol, nil, false
		}
		v, enlace := LeerConPaciencia(ctx, r, s, ip, c.Usuario, c.Clave)
		return rol, v, enlace
	}
	return "", nil, false
}

// LeerConPaciencia intenta leer la señal varias veces con pausas (la antena a veces tarda o
// responde mal un instante) y vuelve a entrar como mucho dos veces si la sesión caduca.
// enlace dice si la antena está enlazada (con cifra válida, o porque lo dice aunque la cifra no
// valga).
func LeerConPaciencia(ctx context.Context, r *recetas.Receta, s *recetas.Sesion, ip, usuario, clave string) (*int, bool) {
	reentradas := 0
	enlace := false
	for i := 0; i < 6; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, enlace
			case <-time.After(300 * time.Millisecond):
			}
		}
		v, err := recetas.Leer(ctx, r, s)
		if err == nil && v != nil && *v >= -95 && *v <= -25 {
			return v, true
		}
		if errors.Is(err, recetas.ErrLecturaNoValida) {
			enlace = true // enlazada, pero esta lectura no vale: se reintenta sin volver a entrar
			continue
		}
		if err != nil && reentradas < 2 {
			reentradas++
			if s2, err2 := recetas.Entrar(ctx, r, ip, usuario, clave); err2 == nil {
				s = s2
			}
		}
	}
	return nil, enlace
}

// Analizar agrupa las antenas en enlaces y detecta cuál mide.
func Analizar(ctx context.Context, encontradas []*Antena, receta func(id string) *recetas.Receta, info InfoRol) Analisis {
	porFw := map[string][]*Antena{}
	var orden []string
	for _, a := range encontradas {
		if _, ok := porFw[a.Firmware]; !ok {
			orden = append(orden, a.Firmware)
		}
		porFw[a.Firmware] = append(porFw[a.Firmware], a)
	}
	res := Analisis{Links: []*Enlace{}, Singles: []*Antena{}}
	for _, fw := range orden {
		items := porFw[fw]
		r := receta(fw)
		conRol := r != nil && r.RolAlEscanear && r.Rol != nil
		if conRol {
			var wg sync.WaitGroup
			for _, a := range items {
				wg.Add(1)
				go func(a *Antena) {
					defer wg.Done()
					rol, sig, enlace := info(ctx, r, a.IP)
					a.Online = true
					a.Measures = rol == recetas.RolEstacion
					switch rol {
					case recetas.RolEstacion:
						a.Mode, a.Signal, a.Linked, a.Role = "sta", sig, enlace || sig != nil, "estación"
					case recetas.RolAP:
						a.Mode, a.Role = "ap", "punto de acceso"
					default:
						a.Role = r.Nombre
					}
				}(a)
			}
			wg.Wait()
		} else {
			for _, a := range items {
				a.Online, a.Measures, a.Role = true, false, a.Name
			}
		}
		switch {
		case len(items) == 1:
			res.Singles = append(res.Singles, items[0])
		case len(items) == 2:
			e := &Enlace{Firmware: fw, Antennas: items, Unknown: !conRol}
			for _, a := range items {
				if a.Measures {
					ip := a.IP
					e.MeasureIP, e.Active, e.Signal, e.Linked = &ip, true, a.Signal, a.Linked
					break
				}
			}
			// La estación y el punto de acceso contestan a la vez: hay enlace (una de las dos se
			// alcanza a través de él), aunque la cifra no se haya podido leer.
			if conRol && items[0].Mode != "" && items[1].Mode != "" && items[0].Mode != items[1].Mode {
				e.Linked = true
			}
			res.Links = append(res.Links, e)
		default:
			e := &Enlace{Firmware: fw, Antennas: items, Ptmp: true, Unknown: !conRol}
			for _, a := range items {
				e.Active = e.Active || a.Measures
			}
			res.Links = append(res.Links, e)
		}
	}
	return res
}
