package sistema

import "testing"

func TestSSIDDeNetsh(t *testing.T) {
	salida := `
Hay 1 interfaz en el sistema:

    Nombre                 : Wi-Fi
    Descripción            : Intel(R) Wi-Fi 6 AX201 160MHz
    Estado                 : conectado
    SSID                   : Casa de campo
    BSSID                  : 74:aa:bb:cc:dd:ee
    Tipo de red            : Infraestructura
`
	if s := ssidDeNetsh(salida); s != "Casa de campo" {
		t.Fatalf("ssid = %q", s)
	}
	if s := ssidDeNetsh("No hay ninguna interfaz inalámbrica en el sistema."); s != "" {
		t.Fatalf("sin Wi-Fi: %q", s)
	}
}

func TestHotspotDePowerShell(t *testing.T) {
	h, err := hotspotDePowerShell([]byte("aviso previo\r\n{\"ok\":true,\"activo\":true,\"ssid\":\"PC-Curro 1234\",\"clave\":\"abc;123\"}"))
	if err != nil || !h.Activo || h.SSID != "PC-Curro 1234" || h.Clave != "abc;123" {
		t.Fatalf("%+v %v", h, err)
	}
	if _, err := hotspotDePowerShell([]byte(`{"ok":false,"error":"sin conexión que compartir"}`)); err == nil || err.Error() != "sin conexión que compartir" {
		t.Fatalf("error: %v", err)
	}
	if _, err := hotspotDePowerShell([]byte("basura")); err == nil {
		t.Fatal("basura aceptada")
	}
}

func TestQRWifi(t *testing.T) {
	if q := QRWifi(`Mi;Red`, `cl:ave"1`); q != `WIFI:T:WPA;S:Mi\;Red;P:cl\:ave\"1;;` {
		t.Fatalf("qr = %s", q)
	}
	if q := QRWifi("Abierta", ""); q != "WIFI:T:nopass;S:Abierta;;" {
		t.Fatalf("abierta = %s", q)
	}
}
