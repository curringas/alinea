package sistema

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var reSSID = regexp.MustCompile(`(?m)^\s*SSID\s*:\s*(.+?)\s*$`)

// ssidDeNetsh saca el nombre de la Wi-Fi de «netsh wlan show interfaces» (no confunde BSSID).
func ssidDeNetsh(salida string) string {
	if m := reSSID.FindStringSubmatch(salida); m != nil {
		return m[1]
	}
	return ""
}

// hotspotDePowerShell interpreta el JSON que devuelve el script de la zona con cobertura.
func hotspotDePowerShell(salida []byte) (*Hotspot, error) {
	var r struct {
		OK     bool   `json:"ok"`
		Activo bool   `json:"activo"`
		SSID   string `json:"ssid"`
		Clave  string `json:"clave"`
		Error  string `json:"error"`
	}
	txt := strings.TrimSpace(string(salida))
	if i := strings.LastIndex(txt, "{"); i > 0 { // por si PowerShell escribe algo antes
		txt = txt[i:]
	}
	if err := json.Unmarshal([]byte(txt), &r); err != nil {
		return nil, errors.New("respuesta inesperada de Windows")
	}
	if !r.OK {
		return nil, errors.New(r.Error)
	}
	return &Hotspot{Activo: r.Activo, SSID: r.SSID, Clave: r.Clave}, nil
}

// QRWifi devuelve el texto de un QR que conecta el móvil a una Wi-Fi (formato estándar WIFI:).
func QRWifi(ssid, clave string) string {
	esc := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`)
	if clave == "" {
		return "WIFI:T:nopass;S:" + esc.Replace(ssid) + ";;"
	}
	return "WIFI:T:WPA;S:" + esc.Replace(ssid) + ";P:" + esc.Replace(clave) + ";;"
}
