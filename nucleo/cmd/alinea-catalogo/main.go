// alinea-catalogo: valida, firma y genera las claves del catálogo de recetas.
//
//	alinea-catalogo claves                 genera el par de claves (la privada, a un archivo 0600)
//	alinea-catalogo validar <catalogo.json>
//	alinea-catalogo firmar  <catalogo.json> escribe <catalogo.json>.sig
//	alinea-catalogo firmar-archivo <archivo> firma cualquier archivo (p. ej. actualizacion.json)
//	alinea-catalogo verificar <archivo>      comprueba <archivo>.sig con la clave pública de la app
//
// La clave privada se lee del archivo indicado en ALINEA_CATALOGO_CLAVE_ARCHIVO o, si no,
// de ~/.config/alinea/catalogo-privada.key. Nunca va al repositorio.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"alinea/internal/catalogo"
	"alinea/internal/recetas"
)

func archivoClave() string {
	if p := os.Getenv("ALINEA_CATALOGO_CLAVE_ARCHIVO"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	ruta := filepath.Join(home, ".config", "alinea", "catalogo-privada.key")
	if _, err := os.Stat(ruta); err != nil {
		// Copia de seguridad dentro del repo, ignorada por git (secretos/).
		for _, alt := range []string{"secretos/catalogo-privada.key", "../secretos/catalogo-privada.key"} {
			if _, err := os.Stat(alt); err == nil {
				return alt
			}
		}
	}
	return ruta
}

func main() {
	if len(os.Args) < 2 {
		uso()
	}
	switch os.Args[1] {
	case "claves":
		claves()
	case "validar":
		c := leer()
		fmt.Printf("Válido: versión %d (%s), %d marcas\n", c.Version, c.Fecha, len(c.Marcas))
	case "firmar":
		firmar(true)
	case "firmar-archivo":
		firmar(false)
	case "verificar":
		verificar()
	default:
		uso()
	}
}

func uso() {
	fmt.Fprintln(os.Stderr, "uso: alinea-catalogo claves | validar <catalogo.json> | firmar <catalogo.json> | firmar-archivo <archivo> | verificar <archivo>")
	os.Exit(2)
}

func fallo(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

func claves() {
	ruta := archivoClave()
	if _, err := os.Stat(ruta); err == nil {
		fallo("Ya existe %s: no la sobrescribo.", ruta)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fallo("%v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		fallo("%v", err)
	}
	if err := os.WriteFile(ruta, []byte(base64.StdEncoding.EncodeToString(priv)+"\n"), 0o600); err != nil {
		fallo("%v", err)
	}
	fmt.Println("Clave privada guardada en", ruta, "(no la compartas ni la subas al repositorio)")
	fmt.Println("Clave pública (ponla en internal/catalogo/catalogo.go, ClavePublica):")
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
}

func leerArchivo() (string, []byte) {
	if len(os.Args) < 3 {
		uso()
	}
	datos, err := os.ReadFile(os.Args[2])
	if err != nil {
		fallo("%v", err)
	}
	return os.Args[2], datos
}

func leer() *recetas.Catalogo {
	_, datos := leerArchivo()
	c, err := catalogo.Analizar(datos)
	if err != nil {
		fallo("Catálogo no válido: %v", err)
	}
	return c
}

func firmar(esCatalogo bool) {
	ruta, datos := leerArchivo()
	if esCatalogo {
		if _, err := catalogo.Analizar(datos); err != nil {
			fallo("Catálogo no válido: %v", err)
		}
	}
	b, err := os.ReadFile(archivoClave())
	if err != nil {
		fallo("No encuentro la clave privada (%s): %v", archivoClave(), err)
	}
	priv, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		fallo("Clave privada no válida")
	}
	pub := ed25519.PrivateKey(priv).Public().(ed25519.PublicKey)
	if base64.StdEncoding.EncodeToString(pub) != catalogo.ClavePublica {
		fallo("La clave privada no corresponde a la ClavePublica de la app")
	}
	if err := os.WriteFile(ruta+".sig", []byte(catalogo.Firmar(datos, priv)+"\n"), 0o644); err != nil {
		fallo("%v", err)
	}
	fmt.Println("Firmado:", ruta+".sig")
}

// verificar comprueba la firma de un archivo publicado (catálogo o actualizacion.json) con la
// clave pública que llevan las apps.
func verificar() {
	ruta, datos := leerArchivo()
	f, err := os.ReadFile(ruta + ".sig")
	if err != nil {
		fallo("No encuentro la firma %s.sig: %v", ruta, err)
	}
	pub, _ := base64.StdEncoding.DecodeString(catalogo.ClavePublica)
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(f)))
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), datos, sig) {
		fallo("Firma NO válida: %s", ruta)
	}
	fmt.Println("Firma válida:", ruta)
}
