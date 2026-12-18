package sistema

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	xwin "golang.org/x/sys/windows"
)

// Windows: tipo de conexión, Wi-Fi, Zona con cobertura inalámbrica móvil (estado y botón para
// activarla) y contraseñas guardadas (Administrador de credenciales).
type windows struct{}

// Nuevo devuelve el sistema de esta plataforma.
func Nuevo() Sistema { return windows{} }

func (windows) Nombre() string { return "windows" }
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
	procCredEnum  = advapi32.NewProc("CredEnumerateW")
	procCredDel   = advapi32.NewProc("CredDeleteW")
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

// BorrarCredenciales borra todas las contraseñas de antenas que guardó Alinea (las «Alinea/…»
// del Administrador de credenciales de este usuario). Lo usa el desinstalador si se le pide.
func BorrarCredenciales() (int, error) {
	filtro, _ := syscall.UTF16PtrFromString("Alinea/*")
	var n uint32
	var lista **credencialW
	r, _, e := procCredEnum.Call(uintptr(unsafe.Pointer(filtro)), 0, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&lista)))
	if r == 0 {
		if errors.Is(e, syscall.Errno(1168)) { // ERROR_NOT_FOUND: no hay ninguna
			return 0, nil
		}
		return 0, e
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(lista)))
	borradas := 0
	for _, c := range unsafe.Slice(lista, n) {
		if c == nil || c.TargetName == nil {
			continue
		}
		if r, _, _ := procCredDel.Call(uintptr(unsafe.Pointer(c.TargetName)), uintptr(c.Type), 0); r != 0 {
			borradas++
		}
	}
	return borradas, nil
}

// ---- Adaptadores de red (GetAdaptersAddresses) ----

type adaptador struct {
	tipo   uint32 // IF_TYPE_*: 71 Wi-Fi, 6 Ethernet
	activo bool
	ips    []net.IP
}

func adaptadores() []adaptador {
	tam := uint32(16 * 1024)
	for intento := 0; intento < 3; intento++ {
		buf := make([]byte, tam)
		aa := (*xwin.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := xwin.GetAdaptersAddresses(syscall.AF_UNSPEC, xwin.GAA_FLAG_INCLUDE_PREFIX, 0, aa, &tam)
		if err == xwin.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return nil
		}
		var out []adaptador
		for a := aa; a != nil; a = a.Next {
			ad := adaptador{tipo: a.IfType, activo: a.OperStatus == xwin.IfOperStatusUp}
			for u := a.FirstUnicastAddress; u != nil; u = u.Next {
				if ip := u.Address.IP(); ip != nil {
					ad.ips = append(ad.ips, ip)
				}
			}
			out = append(out, ad)
		}
		return out
	}
	return nil
}

func (windows) TipoConexion(ip string) string {
	objetivo := net.ParseIP(ip)
	for _, a := range adaptadores() {
		for _, x := range a.ips {
			if x.Equal(objetivo) {
				switch a.tipo {
				case xwin.IF_TYPE_IEEE80211:
					return "wifi"
				case xwin.IF_TYPE_ETHERNET_CSMACD:
					return "cable"
				}
				return "red"
			}
		}
	}
	return "red"
}

// IPHotspot: la Zona con cobertura inalámbrica móvil de Windows usa siempre 192.168.137.1 en un
// adaptador virtual; si está activo, el ordenador está compartiendo su Wi-Fi.
func (windows) IPHotspot() string {
	hot := net.ParseIP("192.168.137.1")
	for _, a := range adaptadores() {
		if !a.activo {
			continue
		}
		for _, x := range a.ips {
			if x.Equal(hot) {
				return "192.168.137.1"
			}
		}
	}
	return ""
}

// ---- Programas auxiliares sin ventana negra ----

func sinVentana(ctx context.Context, nombre string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, nombre, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd.Output()
}

var cacheSSID struct {
	sync.Mutex
	valor  string
	cuando time.Time
}

// SSID: nombre de la Wi-Fi con «netsh wlan show interfaces» (cada 5 s como mucho). En Windows 11
// reciente puede requerir permiso de ubicación; si no lo da, devuelve "".
func (windows) SSID() string {
	cacheSSID.Lock()
	defer cacheSSID.Unlock()
	if time.Since(cacheSSID.cuando) < 5*time.Second {
		return cacheSSID.valor
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, _ := sinVentana(ctx, "netsh", "wlan", "show", "interfaces")
	cacheSSID.valor, cacheSSID.cuando = ssidDeNetsh(string(out)), time.Now()
	return cacheSSID.valor
}

// ---- Zona con cobertura inalámbrica móvil (API de Windows vía PowerShell) ----

// scriptHotspot usa NetworkOperatorTetheringManager. Comparte la conexión a internet o, si no hay
// (junto a la antena), la primera conexión que tenga red local (el cable de la antena).
const scriptHotspot = `$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
try {
  Add-Type -AssemblyName System.Runtime.WindowsRuntime
  $asTaskGeneric = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' })[0]
  function Await($t, $tipo) { $a = $asTaskGeneric.MakeGenericMethod($tipo); $n = $a.Invoke($null, @($t)); $n.Wait(-1) | Out-Null; $n.Result }
  [void][Windows.Networking.Connectivity.NetworkInformation,Windows.Networking.Connectivity,ContentType=WindowsRuntime]
  [void][Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager,Windows.Networking.NetworkOperators,ContentType=WindowsRuntime]
  $perfil = [Windows.Networking.Connectivity.NetworkInformation]::GetInternetConnectionProfile()
  if ($perfil -eq $null) {
    $perfil = [Windows.Networking.Connectivity.NetworkInformation]::GetConnectionProfiles() | Where-Object { $_.GetNetworkConnectivityLevel() -ne 'None' } | Select-Object -First 1
  }
  if ($perfil -eq $null) { throw 'El ordenador no tiene ninguna conexión que compartir (conecta el cable de la antena).' }
  $tm = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager]::CreateFromConnectionProfile($perfil)
  $accion = '__ACCION__'
  if ($accion -eq 'activar' -and $tm.TetheringOperationalState -ne 'On') {
    $r = Await ($tm.StartTetheringAsync()) ([Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult])
    if ($r.Status -ne 'Success') { throw ('Windows no ha podido activarla (' + $r.Status + '). ' + $r.AdditionalErrorMessage) }
  }
  if ($accion -eq 'apagar' -and $tm.TetheringOperationalState -eq 'On') {
    $r = Await ($tm.StopTetheringAsync()) ([Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult])
  }
  $c = $tm.GetCurrentAccessPointConfiguration()
  [pscustomobject]@{ ok = $true; activo = ($tm.TetheringOperationalState -eq 'On'); ssid = $c.Ssid; clave = $c.Passphrase } | ConvertTo-Json -Compress
} catch {
  [pscustomobject]@{ ok = $false; error = $_.Exception.Message } | ConvertTo-Json -Compress
}`

func powershell(accion string, espera time.Duration) (*Hotspot, error) {
	script := strings.Replace(scriptHotspot, "__ACCION__", accion, 1)
	u := utf16.Encode([]rune(script)) // -EncodedCommand: UTF-16LE en base64 (sin problemas de comillas)
	b := make([]byte, len(u)*2)
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	ctx, cancel := context.WithTimeout(context.Background(), espera)
	defer cancel()
	out, err := sinVentana(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	if err != nil && len(out) == 0 {
		return nil, errors.New("no he podido hablar con Windows para la zona con cobertura")
	}
	return hotspotDePowerShell(out)
}

func (windows) Hotspot() (*Hotspot, error) { return powershell("estado", 20*time.Second) }

func (windows) ActivarHotspot(encender bool) (*Hotspot, error) {
	if encender {
		return powershell("activar", 40*time.Second)
	}
	return powershell("apagar", 30*time.Second)
}
