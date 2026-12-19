// Package informe prepara y envía informes de error y capturas de paneles de antena a
// Alinea, siempre limpiando antes contraseñas, cookies, tokens, IPs y MACs.
package informe

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Limpiador sustituye datos sensibles por marcadores coherentes dentro de un informe.
// Las contraseñas conocidas (y sus transformaciones habituales) se cambian por marcadores
// que dicen cómo viajaban, para saber qué hace el panel sin recibir la contraseña.
type Limpiador struct {
	reemplazos [][2]string // [texto, marcador], de más largo a más corto
	ips        map[string]string
	macs       map[string]string
	tokens     map[string]string
	cookies    map[string]string
}

// NuevoLimpiador crea un limpiador. secretos: nombre → valor (p. ej. "CLAVE" → contraseña).
func NuevoLimpiador(secretos map[string]string) *Limpiador {
	l := &Limpiador{ips: map[string]string{}, macs: map[string]string{}, tokens: map[string]string{}, cookies: map[string]string{}}
	porValor := map[string]string{}
	for nombre, v := range secretos {
		if previo, ok := porValor[v]; !ok || nombre == "CLAVE_FABRICA" || (previo != "CLAVE_FABRICA" && nombre < previo) {
			porValor[v] = nombre
		}
	}
	for v, nombre := range porValor {
		if len(v) < 3 { // valores muy cortos darían falsos positivos (p. ej. "1")
			continue
		}
		hx := func(b []byte) string { return fmt.Sprintf("%x", b) }
		m5 := md5.Sum([]byte(v))
		m5n := md5.Sum([]byte(v + "\n"))
		s1 := sha1.Sum([]byte(v))
		s256 := sha256.Sum256([]byte(v))
		jb, _ := json.Marshal(v)
		formas := [][2]string{
			{hx(m5[:]), "MD5(" + nombre + ")"}, {strings.ToUpper(hx(m5[:])), "MD5_MAYUS(" + nombre + ")"},
			{hx(m5n[:]), "MD5(" + nombre + "+\\n)"}, {strings.ToUpper(hx(m5n[:])), "MD5_MAYUS(" + nombre + "+\\n)"},
			{hx(s1[:]), "SHA1(" + nombre + ")"}, {hx(s256[:]), "SHA256(" + nombre + ")"},
			{base64.StdEncoding.EncodeToString([]byte(v)), "BASE64(" + nombre + ")"},
			{url.QueryEscape(v), nombre + " en claro, escapada"}, {string(jb[1 : len(jb)-1]), nombre + " en claro"},
			{v, nombre + " en claro"},
		}
		for _, f := range formas {
			if f[0] != "" && (f[0] != v || f[1] == nombre+" en claro") { // sin variantes idénticas al valor
				l.reemplazos = append(l.reemplazos, [2]string{f[0], "<" + f[1] + ">"})
			}
		}
	}
	sort.Slice(l.reemplazos, func(i, j int) bool { return len(l.reemplazos[i][0]) > len(l.reemplazos[j][0]) })
	return l
}

var (
	reIPv4 = regexp.MustCompile(`\b(?:25[0-5]|2[0-4]\d|1?\d?\d)(?:\.(?:25[0-5]|2[0-4]\d|1?\d?\d)){3}\b`)
	// IPv6 abreviada (con «::», p. ej. fe80::1 o ::ffff:1) o completa.
	reIPv6 = regexp.MustCompile(`\b(?:[0-9a-fA-F]{1,4}:){1,7}:[0-9a-fA-F]{1,4}(?::[0-9a-fA-F]{1,4}){0,6}\b` +
		`|(?:^|[^0-9A-Za-z:])::[0-9a-fA-F]{1,4}(?::[0-9a-fA-F]{1,4}){0,6}\b` +
		`|\b(?:[0-9a-fA-F]{1,4}:){3,7}[0-9a-fA-F]{1,4}\b`)
	// MAC con «:» o «-», con puntos (0011.22aa.bbcc) o seguida (001122aabbcc, si mezcla cifras y letras).
	reMAC = regexp.MustCompile(`\b[0-9a-fA-F]{2}(?:[:-][0-9a-fA-F]{2}){5}\b` +
		`|\b[0-9a-fA-F]{4}\.[0-9a-fA-F]{4}\.[0-9a-fA-F]{4}\b|\b[0-9a-fA-F]{12}\b`)
	reCifra   = regexp.MustCompile(`[0-9]`)
	reLetraHx = regexp.MustCompile(`[a-fA-F]`)
	reToken   = regexp.MustCompile(`\b[0-9a-fA-F]{24,}\b|\b[A-Za-z0-9+/_-]{32,}={0,2}`)
	reCookie  = regexp.MustCompile(`([A-Za-z0-9_.-]+)=([^;\s|,]+)`)
	reMarcado = regexp.MustCompile(`^<[^<>]+>$`)
)

func (l *Limpiador) marcador(m map[string]string, prefijo, v string) string {
	if x, ok := m[v]; ok {
		return x
	}
	x := fmt.Sprintf("<%s-%d>", prefijo, len(m)+1)
	m[v] = x
	return x
}

func esPalabra(b byte) bool {
	return b == '_' || b == '-' || b == '.' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// reemplazarValor sustituye v solo cuando aparece como valor completo: no dentro de otra
// palabra (p. ej. «get_password_cookie.sh») ni como nombre de campo («password=», «"password":»).
func reemplazarValor(s, v, marca string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, v)
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		fin := i + len(v)
		antes := i > 0 && esPalabra(s[i-1])
		despues := fin < len(s) && esPalabra(s[fin])
		esNombre := strings.HasPrefix(s[fin:], "=") || strings.HasPrefix(s[fin:], `":`) || strings.HasPrefix(s[fin:], `" :`)
		b.WriteString(s[:i])
		if antes || despues || esNombre {
			b.WriteString(v)
		} else {
			b.WriteString(marca)
		}
		s = s[fin:]
	}
}

// Texto limpia un texto cualquiera.
func (l *Limpiador) Texto(s string) string {
	for _, r := range l.reemplazos {
		s = reemplazarValor(s, r[0], r[1])
	}
	s = reMAC.ReplaceAllStringFunc(s, func(v string) string {
		if len(v) == 12 && !(reCifra.MatchString(v) && reLetraHx.MatchString(v)) {
			return v // 12 cifras seguidas (fechas, contadores) o una palabra: no es una MAC
		}
		return l.marcador(l.macs, "mac", strings.ToLower(v))
	})
	s = reIPv4.ReplaceAllStringFunc(s, func(v string) string {
		if strings.HasPrefix(v, "0.") || v == "255.255.255.0" || strings.HasPrefix(v, "255.") {
			return v // máscaras y similares no identifican a nadie
		}
		return l.marcador(l.ips, "ip", v)
	})
	s = reIPv6.ReplaceAllStringFunc(s, func(v string) string {
		pre := ""
		if i := strings.Index(v, "::"); i == 1 && !strings.ContainsAny(v[:1], "0123456789abcdefABCDEF") {
			pre, v = v[:1], v[1:] // el carácter de delante que sirvió de límite se conserva
		}
		return pre + l.marcador(l.ips, "ip", strings.ToLower(v))
	})
	s = reToken.ReplaceAllStringFunc(s, func(v string) string {
		if !strings.ContainsAny(v, "0123456789") || strings.Count(v, "-")+strings.Count(v, "/") > 3 {
			return v // texto normal largo (p. ej. «application/x-www-form-urlencoded»), no un token
		}
		return l.marcador(l.tokens, "token", v)
	})
	return s
}

// Cookies limpia los valores de una cabecera Cookie/Set-Cookie conservando los nombres.
func (l *Limpiador) Cookies(s string) string {
	return reCookie.ReplaceAllStringFunc(s, func(par string) string {
		m := reCookie.FindStringSubmatch(par)
		k := strings.ToLower(m[1])
		if k == "path" || k == "expires" || k == "domain" || k == "max-age" || k == "samesite" || reMarcado.MatchString(m[2]) {
			return l.Texto(par)
		}
		return m[1] + "=" + l.marcador(l.cookies, "cookie", m[2])
	})
}

// Cabeceras limpia un mapa de cabeceras.
func (l *Limpiador) Cabeceras(h map[string]string) map[string]string {
	if h == nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range h {
		switch strings.ToLower(k) {
		case "cookie", "set-cookie":
			out[k] = l.Cookies(l.Texto(v))
		case "authorization":
			tipo := strings.SplitN(v, " ", 2)[0]
			out[k] = tipo + " <oculto>"
		default:
			out[k] = l.Texto(v)
		}
	}
	return out
}
