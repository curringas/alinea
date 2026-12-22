package sistema

import "testing"

func TestIdiomaDeLista(t *testing.T) {
	casos := []struct {
		lista  []string
		quiere string
	}{
		{[]string{"es-ES"}, "es"},
		{[]string{"ca-ES", "en-US"}, "es"},
		{[]string{"gl_ES.UTF-8"}, "es"},
		{[]string{"eu"}, "es"},
		{[]string{"en-GB", "es-ES"}, "en"},
		{[]string{"fr-FR", "es-ES"}, "es"},
		{[]string{"fr-FR", "de-DE"}, "en"},
		{nil, "en"},
	}
	for _, c := range casos {
		if got := idiomaDeLista(c.lista); got != c.quiere {
			t.Errorf("idiomaDeLista(%v) = %q, quiero %q", c.lista, got, c.quiere)
		}
	}
}
