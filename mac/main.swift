// App nativa "Alinea": ventana propia con WebView (sin navegador, sin diálogo).
// Arranca el núcleo Go (alinea-nucleo) en segundo plano y muestra la interfaz en su ventana.
// Autodetecta en vivo: la IP del Mac (en el servidor) y el nombre de la Wi-Fi (aquí,
// vía CoreWLAN + permiso de Ubicación), que pasa al servidor por un archivo temporal.
import Cocoa
import WebKit
import CoreLocation
import CoreWLAN

let PORT = 8101   // 8101 en desarrollo: el prototipo anterior usa 8100 y no deben chocar

// Idioma de los textos de la ventana (menú, avisos): español si el primer idioma del sistema es
// español, catalán, gallego o euskera; si no, inglés. Solo el primero porque es el único que la
// WebView manda a la interfaz en Accept-Language (comprobado: con «francés, español» manda solo
// «fr-FR,fr»), y así la ventana y la página salen siempre en el mismo idioma (ver
// docs/TRADUCCION.md). Los textos de los permisos (Info.plist) van en es.lproj y en.lproj.
let enEspanol: Bool = {
    let primero = Locale.preferredLanguages.first?.lowercased() ?? ""
    let primario = primero.split(whereSeparator: { $0 == "-" || $0 == "_" }).first.map(String.init) ?? ""
    return ["es", "ca", "gl", "eu"].contains(primario)
}()

/// Texto en español o en inglés según el idioma del sistema.
func tr(_ es: String, _ en: String) -> String { return enEspanol ? es : en }

// WebView que acepta el primer clic aunque la ventana no esté activa.
// Sin esto, el primer clic solo activa la ventana y hay que pulsar los botones dos veces.
final class ClickWebView: WKWebView {
    override func acceptsFirstMouse(for event: NSEvent?) -> Bool { return true }
}

final class AppDelegate: NSObject, NSApplicationDelegate, WKNavigationDelegate, WKUIDelegate,
                         WKScriptMessageHandler, CLLocationManagerDelegate {
    var window: NSWindow!
    var web: WKWebView!
    var server: Process?
    var loc: CLLocationManager!
    let ssidFile = NSTemporaryDirectory() + "alinea_ssid.txt"

    func applicationDidFinishLaunching(_ note: Notification) {
        try? FileManager.default.removeItem(atPath: ssidFile)   // sin SSID viejo
        buildMenu()
        killStaleServer()   // mata un servidor viejo que siga ocupando el puerto
        startServer()
        buildWindow()
        loadWhenReady(attempts: 0)
        NSApp.activate(ignoringOtherApps: true)

        // Permiso de Ubicación (macOS lo exige para leer el nombre de la Wi-Fi)
        loc = CLLocationManager()
        loc.delegate = self
        loc.requestWhenInUseAuthorization()
        updateSSID()
        // Reintentos cortos por si el permiso se concede unos segundos después
        for d in [1.0, 2.0, 3.5, 6.0] {
            DispatchQueue.main.asyncAfter(deadline: .now() + d) { self.updateSSID() }
        }
    }

    func currentSSID() -> String? {
        guard let iface = CWWiFiClient.shared().interface() else { return nil }
        return iface.ssid()
    }

    func updateSSID() {
        if let s = currentSSID(), !s.isEmpty {
            try? s.write(toFile: ssidFile, atomically: true, encoding: .utf8)
        }
    }

    func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        updateSSID()
    }

    func resource(_ name: String) -> String {
        return (Bundle.main.resourcePath ?? ".") + "/" + name
    }

    // Ejecutable del núcleo, junto al de la app (Contents/MacOS/alinea-nucleo).
    func nucleoPath() -> String {
        return (Bundle.main.executableURL?.deletingLastPathComponent().path ?? ".") + "/alinea-nucleo"
    }

    func killStaleServer() {
        // Si una apertura anterior (o la otra app) dejó un servidor ocupando el puerto,
        // lo matamos para arrancar limpio. Sin esto, la ventana nueva hablaría con un
        // servidor viejo/colgado y el escaneo fallaría.
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/bin/sh")
        p.arguments = ["-c", "/usr/sbin/lsof -ti tcp:\(PORT) | xargs kill -9 2>/dev/null"]
        p.standardOutput = FileHandle.nullDevice
        p.standardError = FileHandle.nullDevice
        try? p.run(); p.waitUntilExit()
        usleep(200_000)   // 0,2 s para que el puerto quede libre
    }

    func startServer() {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: nucleoPath())
        p.arguments = ["--puerto", String(PORT), "--ssid-archivo", ssidFile]
        var env = ProcessInfo.processInfo.environment
        env["MEDIDOR_SSID_FILE"] = ssidFile
        p.environment = env
        p.standardOutput = FileHandle.nullDevice
        p.standardError = FileHandle.nullDevice
        do { try p.run(); server = p } catch { server = nil }
    }

    func buildWindow() {
        let rect = NSRect(x: 0, y: 0, width: 760, height: 820)
        window = NSWindow(contentRect: rect,
                          styleMask: [.titled, .closable, .miniaturizable, .resizable],
                          backing: .buffered, defer: false)
        window.title = "Alinea"
        window.center()
        window.isReleasedWhenClosed = false
        let cfg = WKWebViewConfiguration()
        cfg.mediaTypesRequiringUserActionForPlayback = []   // el medidor pita sin pulsar antes
        // Canal JS -> app: window.webkit.messageHandlers.app.postMessage('restart' | 'sharing' | 'open:URL')
        cfg.userContentController.add(self, name: "app")
        web = ClickWebView(frame: rect, configuration: cfg)
        web.navigationDelegate = self
        web.uiDelegate = self
        web.autoresizingMask = [.width, .height]
        window.contentView = web
        // Abrir maximizada: ocupa la pantalla (sin tapar el Dock ni la barra de menús).
        if let pantalla = NSScreen.main { window.setFrame(pantalla.visibleFrame, display: true) }
        window.makeKeyAndOrderFront(nil)
    }

    func loadWhenReady(attempts: Int) {
        guard let url = URL(string: "http://127.0.0.1:\(PORT)/") else { return }
        let task = URLSession.shared.dataTask(with: url) { _, resp, err in
            DispatchQueue.main.async {
                if err == nil, resp != nil {
                    self.web.load(URLRequest(url: url))
                } else if attempts < 60 {
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.25) {
                        self.loadWhenReady(attempts: attempts + 1)
                    }
                } else {
                    self.web.loadHTMLString(
                        "<html lang='\(tr("es", "en"))'><body style='font-family:sans-serif;padding:40px'>" +
                        "<h2>" + tr("No pude arrancar el medidor", "Couldn’t start the meter") + "</h2>" +
                        "<p>" + tr("Pulsa ⌘R para reintentar. Si sigue igual, vuelve a descargar la app.",
                                   "Press ⌘R to try again. If it still doesn’t work, download the app again.") +
                        "</p></body></html>", baseURL: nil)
                }
            }
        }
        task.resume()
    }

    func buildMenu() {
        let main = NSMenu()
        let appItem = NSMenuItem()
        main.addItem(appItem)
        let appMenu = NSMenu()
        appItem.submenu = appMenu
        let acerca = NSMenuItem(title: tr("Acerca de Alinea", "About Alinea"), action: #selector(acercaDe), keyEquivalent: "")
        acerca.target = self
        appMenu.addItem(acerca)
        appMenu.addItem(NSMenuItem.separator())
        let r = NSMenuItem(title: tr("Reiniciar medidor", "Restart meter"), action: #selector(restartMeter), keyEquivalent: "r")
        r.target = self
        appMenu.addItem(r)
        appMenu.addItem(NSMenuItem.separator())
        appMenu.addItem(withTitle: tr("Ocultar Alinea", "Hide Alinea"), action: #selector(NSApplication.hide(_:)), keyEquivalent: "h")
        appMenu.addItem(NSMenuItem.separator())
        appMenu.addItem(withTitle: tr("Salir de Alinea", "Quit Alinea"), action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        NSApp.mainMenu = main
    }

    // «Acerca de»: la ventana la pinta la propia página (versión, web, contacto, versión nueva).
    @objc func acercaDe() {
        window.makeKeyAndOrderFront(nil)
        web.evaluateJavaScript("window.alineaAcerca && alineaAcerca()", completionHandler: nil)
    }

    // Reinicia el servidor y vuelve a la pantalla inicial, sin cerrar la app.
    // Funciona aunque el servidor se haya caído (lo hace la app, no el servidor).
    @objc func restartMeter() {
        server?.terminate()
        killStaleServer()
        startServer()
        web.loadHTMLString("<html lang='\(tr("es", "en"))'><body style='background:#0b1220;color:#cbd5e1;font-family:-apple-system,sans-serif;" +
            "display:flex;align-items:center;justify-content:center;height:100vh;margin:0;font-size:18px'>" +
            "↻ " + tr("Reiniciando el medidor…", "Restarting the meter…") + "</body></html>", baseURL: nil)
        loadWhenReady(attempts: 0)
    }

    // Mensajes desde la página
    func userContentController(_ uc: WKUserContentController, didReceive msg: WKScriptMessage) {
        guard let s = msg.body as? String else { return }
        if s == "restart" {
            restartMeter()
        } else if s == "sharing" {
            // Ajustes del sistema › General › Compartir
            if let u = URL(string: "x-apple.systempreferences:com.apple.Sharing-Settings.extension") {
                NSWorkspace.shared.open(u)
            }
        } else if s.hasPrefix("open:"), let u = URL(string: String(s.dropFirst(5))) {
            NSWorkspace.shared.open(u)   // abre en el navegador del ordenador
        }
    }

    // Enlaces con target=_blank: abrirlos en el navegador del ordenador
    func webView(_ w: WKWebView, createWebViewWith c: WKWebViewConfiguration,
                 for a: WKNavigationAction, windowFeatures f: WKWindowFeatures) -> WKWebView? {
        if let u = a.request.url { NSWorkspace.shared.open(u) }
        return nil
    }

    func applicationShouldTerminateAfterLastWindowClosed(_ s: NSApplication) -> Bool { return true }
    func applicationWillTerminate(_ note: Notification) { server?.terminate() }
}

let app = NSApplication.shared
app.setActivationPolicy(.regular)
let delegate = AppDelegate()
app.delegate = delegate
app.run()
