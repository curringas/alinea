package sistema

import "testing"

func TestHotspot(t *testing.T) {
	bloques := []string{
		"bridge0: flags=8863<UP>\n\tinet 192.168.3.1 netmask 0xffffff00\n\tmember: en1 flags=3",
		"bridge100: flags=8863<UP>\n\tinet 192.168.2.1 netmask 0xffffff00\n\tmember: ap1 flags=3",
	}
	if ip := hotspotDe(bloques, "en0"); ip != "192.168.2.1" {
		t.Fatalf("hotspot = %q", ip)
	}
	// Compartir Internet hacia un adaptador virtual (sin Wi-Fi): no cuenta.
	sinWifi := []string{"bridge100: flags=8863<UP>\n\tinet 192.168.2.1 netmask 0xffffff00\n\tmember: vmenet0 flags=3"}
	if ip := hotspotDe(sinWifi, "en0"); ip != "" {
		t.Fatalf("hotspot falso = %q", ip)
	}
}

func TestTipoDePuerto(t *testing.T) {
	p := "Hardware Port: USB 10/100/1000 LAN\nDevice: en7\nEthernet Address: x\n\nHardware Port: Wi-Fi\nDevice: en0\n"
	if tipoDePuerto(p, "en0") != "wifi" || tipoDePuerto(p, "en7") != "cable" || tipoDePuerto(p, "en9") != "red" {
		t.Fatal("tipo de puerto")
	}
}
