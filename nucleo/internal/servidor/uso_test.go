package servidor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"alinea/internal/catalogo"
)

func servidorUso(t *testing.T, carpeta string) (*Servidor, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var pedidas []string
	rec := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		// método, ruta y datos del cuerpo (por POST; nada en la dirección)
		pedidas = append(pedidas, r.Method+" "+r.URL.RequestURI()+"?"+r.PostForm.Encode())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(rec.Close)
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Version: "9.9.9", Catalogo: cat, Sistema: sisFalso{nombre: "windows"},
		Hosts: func() []string { return nil }, URLInformes: rec.URL, Carpeta: carpeta})
	if err != nil {
		t.Fatal(err)
	}
	return s, &pedidas
}

func TestAvisoDeUsoUnaVezAlDiaConElMismoIdentificador(t *testing.T) {
	carpeta := t.TempDir()
	s, pedidas := servidorUso(t, carpeta)
	if !s.AvisarUso(context.Background()) {
		t.Fatal("no ha enviado el aviso")
	}
	if s.AvisarUso(context.Background()) || len(*pedidas) != 1 {
		t.Fatalf("lo ha repetido el mismo día: %v", *pedidas)
	}
	p := (*pedidas)[0]
	for _, q := range []string{"POST /uso.php?", "v=9.9.9", "s=windows", "c="} {
		if !strings.Contains(p, q) {
			t.Fatalf("falta %q en %s", q, p)
		}
	}
	b, _ := os.ReadFile(filepath.Join(carpeta, archivoInstalacion))
	id := strings.TrimSpace(string(b))
	if !reInstalacion.MatchString(id) || !strings.Contains(p, "i="+id) {
		t.Fatalf("identificador %q no coincide con %s", id, p)
	}
	// otro día (y otra vez la app abierta): el mismo identificador
	_ = os.Remove(filepath.Join(carpeta, archivoUltimoUso))
	s2, pedidas2 := servidorUso(t, carpeta)
	if !s2.AvisarUso(context.Background()) || !strings.Contains((*pedidas2)[0], "i="+id) {
		t.Fatal("ha cambiado el identificador de la instalación")
	}
}

func TestSinAvisoDeUsoSiSeDesactivan(t *testing.T) {
	carpeta := t.TempDir()
	s, pedidas := servidorUso(t, carpeta)
	if err := s.fijarAuto(false); err != nil {
		t.Fatal(err)
	}
	if s.AvisarUso(context.Background()) || len(*pedidas) != 0 {
		t.Fatal("ha avisado estando desactivado")
	}
}

func TestSinCarpetaNoHayAvisoDeUso(t *testing.T) {
	s, pedidas := servidorUso(t, "")
	if s.AvisarUso(context.Background()) || len(*pedidas) != 0 {
		t.Fatal("sin carpeta no debería avisar")
	}
}
