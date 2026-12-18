package sistema

import (
	"context"
	"encoding/json"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// ServicioLlavero es el servicio propio de Alinea en el Llavero.
const ServicioLlavero = "Alinea"

type mac struct{}

// Nuevo devuelve el sistema de esta plataforma.
func Nuevo() Sistema { return mac{} }

func (mac) Nombre() string { return "mac" }

func salida(nombre string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, nombre, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func ifconfigBloques() []string {
	out := salida("/sbin/ifconfig")
	var bloques []string
	cur := ""
	for _, l := range strings.Split(out, "\n") {
		if l != "" && l[0] != '\t' && l[0] != ' ' {
			if cur != "" {
				bloques = append(bloques, cur)
			}
			cur = l
		} else {
			cur += "\n" + l
		}
	}
	if cur != "" {
		bloques = append(bloques, cur)
	}
	return bloques
}

func puertosHardware() string { return salida("/usr/sbin/networksetup", "-listallhardwareports") }

func dispositivoWifi(puertos string) string {
	m := regexp.MustCompile(`Hardware Port: (?:Wi-Fi|AirPort)\s*\nDevice: (\w+)`).FindStringSubmatch(puertos)
	if m == nil {
		return "en0"
	}
	return m[1]
}

func (mac) TipoConexion(ip string) string {
	iface := ""
	for _, b := range ifconfigBloques() {
		if regexp.MustCompile(`\binet ` + regexp.QuoteMeta(ip) + `\b`).MatchString(b) {
			iface = strings.SplitN(b, ":", 2)[0]
			break
		}
	}
	if iface == "" {
		return "red"
	}
	return tipoDePuerto(puertosHardware(), iface)
}

func tipoDePuerto(puertos, iface string) string {
	port := ""
	for _, l := range strings.Split(puertos, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "Hardware Port:") {
			port = strings.TrimSpace(strings.TrimPrefix(l, "Hardware Port:"))
		} else if strings.HasPrefix(l, "Device:") && strings.TrimSpace(strings.TrimPrefix(l, "Device:")) == iface {
			if strings.Contains(port, "Wi-Fi") || strings.Contains(port, "AirPort") {
				return "wifi"
			}
			return "cable"
		}
	}
	return "red"
}

// IPHotspot: Compartir Internet usa bridge100 con 192.168.2.x y, para emitir Wi-Fi, un
// miembro apN (macOS reciente) o la propia Wi-Fi (versiones antiguas). Ver LECCIONES.md.
func (mac) IPHotspot() string {
	return hotspotDe(ifconfigBloques(), dispositivoWifi(puertosHardware()))
}

func hotspotDe(bloques []string, wifi string) string {
	reIP := regexp.MustCompile(`\binet (192\.168\.2\.\d+)`)
	reMiembro := regexp.MustCompile(`member: (ap\d+|` + regexp.QuoteMeta(wifi) + `)\b`)
	for _, b := range bloques {
		if !strings.HasPrefix(b, "bridge") {
			continue
		}
		if m := reIP.FindStringSubmatch(b); m != nil && reMiembro.MatchString(b) {
			return m[1]
		}
	}
	return ""
}

func (mac) GuardarCredencial(ip string, c Credencial) error {
	blob, _ := json.Marshal(c)
	return exec.Command("/usr/bin/security", "add-generic-password", "-U", "-s", ServicioLlavero,
		"-a", ip, "-w", string(blob), "-D", "antena").Run()
}

func (mac) LeerCredencial(ip string) (*Credencial, error) {
	out, err := exec.Command("/usr/bin/security", "find-generic-password", "-s", ServicioLlavero,
		"-a", ip, "-w").Output()
	if err != nil {
		return nil, err
	}
	var c Credencial
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (mac) AbrirAjustesCompartir() error {
	return exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.Sharing-Settings.extension").Start()
}

func (mac) AbrirNavegador(url string) error { return exec.Command("/usr/bin/open", url).Start() }

func (mac) SSID() string                          { return "" } // en Mac lo escribe la ventana Swift
func (mac) Hotspot() (*Hotspot, error)            { return nil, ErrNoDisponible }
func (mac) ActivarHotspot(bool) (*Hotspot, error) { return nil, ErrNoDisponible }

// BorrarCredenciales solo hace falta en Windows (lo usa su desinstalador).
func BorrarCredenciales() (int, error) { return 0, nil }
