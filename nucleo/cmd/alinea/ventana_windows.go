//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

// La ventana de WebView2 debe vivir en el hilo principal del sistema.
func init() { runtime.LockOSThread() }

// abrirVentana abre la interfaz en una ventana propia con WebView2 (el motor de Edge que
// traen Windows 10 y 11). Devuelve false si WebView2 no está disponible. Bloquea hasta que
// el usuario cierra la ventana.
func abrirVentana(url string, p *puente) bool {
	datos := filepath.Join(os.Getenv("LOCALAPPDATA"), "Alinea", "WebView2")
	// Que el medidor pueda pitar sin que el usuario pulse antes en la página.
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--autoplay-policy=no-user-gesture-required")
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  datos,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: "Alinea", Width: 900, Height: 900, IconId: 2, Center: true, // icono: recurso 2 (rsrc)
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	w.SetSize(640, 560, webview2.HintMin)
	_ = w.Bind("alineaApp", func(m string) {
		p.mensaje(m, func(u string) { w.Dispatch(func() { w.Navigate(u) }) })
	})
	ocultarConsola()
	maximizar(w.Window())
	w.Navigate(url)
	w.Run()
	return true
}

// maximizar abre la ventana ocupando toda la pantalla (con su barra de título).
func maximizar(hwnd unsafe.Pointer) {
	if hwnd != nil {
		_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(uintptr(hwnd), 3) // SW_MAXIMIZE
	}
}

// ocultarConsola esconde la ventana negra cuando hay ventana propia.
func ocultarConsola() {
	h, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
	if h != 0 {
		_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(h, 0) // SW_HIDE
	}
}

// abrirModoApp abre Edge en «modo aplicación» (ventana sin barra de direcciones).
func abrirModoApp(url string) bool {
	return exec.Command("cmd", "/c", "start", "", "msedge", "--app="+url).Run() == nil
}
