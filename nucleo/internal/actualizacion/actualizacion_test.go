package actualizacion

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMayor(t *testing.T) {
	casos := []struct {
		a, b   string
		quiero bool
	}{
		{"0.3.0", "0.2.0", true}, {"0.10.0", "0.9.5", true}, {"1.0", "0.99.9", true},
		{"0.2.0", "0.2.0", false}, {"0.2.0", "0.3.0", false}, {"0.2.1", "0.2.0-dev+abc", true},
		{"0.2.0", "0.2.0-dev+abc", false}, {"a25c6ef", "0.2.0", false}, {"0.3.0", "a25c6ef", false},
	}
	for _, c := range casos {
		if Mayor(c.a, c.b) != c.quiero {
			t.Errorf("Mayor(%q, %q) = %v", c.a, c.b, !c.quiero)
		}
	}
}

func TestComprobar(t *testing.T) {
	publicada := "0.3.0"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"version":%q,"fecha":"2027-01-01","faltan":[]}`, publicada)
	}))
	defer srv.Close()
	c := Nuevo(srv.URL, "0.2.0")
	if err := c.Comprobar(context.Background()); err != nil || c.Nueva() != "0.3.0" {
		t.Fatalf("nueva = %q, %v", c.Nueva(), err)
	}
	publicada = "0.2.0"
	_ = c.Comprobar(context.Background())
	if c.Nueva() != "" {
		t.Fatalf("misma versión marcada como nueva: %q", c.Nueva())
	}
	sinRed := Nuevo("http://127.0.0.1:1/version.json", "0.2.0")
	if err := sinRed.Comprobar(context.Background()); err == nil || sinRed.Nueva() != "" {
		t.Fatal("sin red no debe avisar")
	}
}
