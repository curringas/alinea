package sistema

import (
	"encoding/json"
	"errors"
	"os/exec"
	"syscall"
	"unsafe"
)

// Windows: escaneo, lectura y contraseñas guardadas (Administrador de credenciales) funcionan.
// Pendiente: tipo de conexión y detectar la Zona con cobertura inalámbrica móvil.
type windows struct{}

// Nuevo devuelve el sistema de esta plataforma.
func Nuevo() Sistema { return windows{} }

func (windows) Nombre() string             { return "windows" }
func (windows) TipoConexion(string) string { return "" }
func (windows) IPHotspot() string          { return "" }
func (windows) AbrirAjustesCompartir() error {
	return exec.Command("cmd", "/c", "start", "", "ms-settings:network-mobilehotspot").Start()
}
func (windows) AbrirNavegador(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// ---- Administrador de credenciales de Windows (CredWriteW / CredReadW de advapi32) ----

const (
	credTipoGenerico   = 1 // CRED_TYPE_GENERIC
	credPersistenciaPC = 2 // CRED_PERSIST_LOCAL_MACHINE: se conserva al reiniciar, solo este usuario
)

// credencialW es la estructura CREDENTIALW de Windows (mismo orden y tipos de campos).
type credencialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        [2]uint32 // FILETIME
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

var (
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	procCredWrite = advapi32.NewProc("CredWriteW")
	procCredRead  = advapi32.NewProc("CredReadW")
	procCredFree  = advapi32.NewProc("CredFree")
)

// destino: nombre con el que aparece en el Administrador de credenciales.
func destino(ip string) string { return "Alinea/" + ip }

func (windows) GuardarCredencial(ip string, c Credencial) error {
	blob, err := json.Marshal(c)
	if err != nil {
		return err
	}
	nombre, err := syscall.UTF16PtrFromString(destino(ip))
	if err != nil {
		return err
	}
	usuario, _ := syscall.UTF16PtrFromString("Alinea")
	comentario, _ := syscall.UTF16PtrFromString("Contraseña de una antena (app Alinea)")
	cred := credencialW{
		Type: credTipoGenerico, TargetName: nombre, Comment: comentario, UserName: usuario,
		CredentialBlobSize: uint32(len(blob)), CredentialBlob: &blob[0], Persist: credPersistenciaPC,
	}
	r, _, e := procCredWrite.Call(uintptr(unsafe.Pointer(&cred)), 0)
	if r == 0 {
		return e
	}
	return nil
}

func (windows) LeerCredencial(ip string) (*Credencial, error) {
	nombre, err := syscall.UTF16PtrFromString(destino(ip))
	if err != nil {
		return nil, err
	}
	var p *credencialW
	r, _, e := procCredRead.Call(uintptr(unsafe.Pointer(nombre)), credTipoGenerico, 0, uintptr(unsafe.Pointer(&p)))
	if r == 0 || p == nil {
		return nil, e // ERROR_NOT_FOUND si no hay ninguna guardada
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(p)))
	if p.CredentialBlobSize == 0 || p.CredentialBlob == nil {
		return nil, errors.New("credencial vacía")
	}
	blob := append([]byte(nil), unsafe.Slice(p.CredentialBlob, p.CredentialBlobSize)...)
	var c Credencial
	if err := json.Unmarshal(blob, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
