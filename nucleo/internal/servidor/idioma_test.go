package servidor

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// pedir hace una petición con un idioma de aparato y, si se da, la cookie del idioma elegido.
func pedir(t *testing.T, metodo, url, idiomaAparato, cookie, cuerpo string) string {
	t.Helper()
	req, _ := http.NewRequest(metodo, url, strings.NewReader(cuerpo))
	if idiomaAparato != "" {
		req.Header.Set("Accept-Language", idiomaAparato)
	}
	if cookie != "" {
		req.Header.Set("Cookie", "alinea_idioma="+cookie)
	}
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestIdiomaDeLaInterfaz(t *testing.T) {
	srv := nuevo(t, "")
	es := pedir(t, "GET", srv.URL+"/", "es-ES", "", "")
	en := pedir(t, "GET", srv.URL+"/", "en-US", "", "")
	if !strings.Contains(es, "<html lang=es>") || !strings.Contains(en, "<html lang=en>") {
		t.Fatal("la página principal no cambia de idioma con el aparato")
	}
	if !strings.Contains(pedir(t, "GET", srv.URL+"/", "en-US", "es", ""), "<html lang=es>") {
		t.Error("la cookie elegida a mano debe mandar sobre el idioma del aparato")
	}
	if p := pedir(t, "GET", srv.URL+"/plataforma.js", "en-US", "", ""); !strings.Contains(p, `"idioma":"en"`) || !strings.Contains(p, `"voz":"en-US"`) {
		t.Errorf("plataforma.js en inglés: %s", p)
	}
	if m := pedir(t, "GET", srv.URL+"/medir", "en-US", "", ""); !strings.Contains(m, "<html lang=en>") || strings.Contains(m, "Tu ordenador está conectado") {
		t.Error("la página /medir (y su texto hecho en Go) no sale en inglés")
	}
	// Mensajes del núcleo en las respuestas JSON.
	r := pedir(t, "POST", srv.URL+"/connect", "en-US", "", `{"ip":"x","firmware":"nada"}`)
	if strings.Contains(r, "Datos incompletos") || !strings.Contains(r, `"ok":false`) {
		t.Errorf("/connect en inglés: %s", r)
	}
	if r := pedir(t, "POST", srv.URL+"/connect", "es-ES", "", `{"ip":"x","firmware":"nada"}`); !strings.Contains(r, "Datos incompletos") {
		t.Errorf("/connect en español: %s", r)
	}
}
