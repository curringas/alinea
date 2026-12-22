import Nucleo
import SafariServices
import UIKit
import WebKit

/// Arranca el núcleo y muestra su interfaz. Los enlaces a la web se abren en Safari; los paneles
/// de las antenas, dentro de la app.
final class VistaWeb: UIViewController, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
    private var web: WKWebView!
    private var base = ""
    private let espera = UILabel()

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor(red: 0xD7 / 255, green: 0xF5 / 255, blue: 0, alpha: 1)

        let cfg = WKWebViewConfiguration()
        cfg.userContentController.add(self, name: "app")
        cfg.mediaTypesRequiringUserActionForPlayback = []
        cfg.allowsInlineMediaPlayback = true
        web = WKWebView(frame: .zero, configuration: cfg)
        web.navigationDelegate = self
        web.uiDelegate = self
        web.isOpaque = false
        web.backgroundColor = view.backgroundColor
        web.scrollView.contentInsetAdjustmentBehavior = .never
        web.allowsBackForwardNavigationGestures = true
        web.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(web)
        NSLayoutConstraint.activate([
            web.topAnchor.constraint(equalTo: view.safeAreaLayoutGuide.topAnchor),
            web.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            web.trailingAnchor.constraint(equalTo: view.trailingAnchor),
            web.bottomAnchor.constraint(equalTo: view.bottomAnchor),
        ])

        espera.text = String(localized: "Opening Alinea…", comment: "Mientras arranca el núcleo")
        espera.font = .preferredFont(forTextStyle: .title2)
        espera.textAlignment = .center
        espera.numberOfLines = 0
        espera.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(espera)
        NSLayoutConstraint.activate([
            espera.centerYAnchor.constraint(equalTo: view.centerYAnchor),
            espera.leadingAnchor.constraint(equalTo: view.leadingAnchor, constant: 24),
            espera.trailingAnchor.constraint(equalTo: view.trailingAnchor, constant: -24),
        ])
        arrancar()
    }

    private func arrancar() {
        let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "0.0.0"
        let carpeta = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("Alinea", isDirectory: true)
        try? FileManager.default.createDirectory(at: carpeta, withIntermediateDirectories: true)
        DispatchQueue.global(qos: .userInitiated).async {
            var puerto = 0
            var error: NSError?
            let ok = ALNucleoIniciar(carpeta.path, version, PlataformaIOS.compartida, &puerto, &error)
            DispatchQueue.main.async {
                guard ok, puerto > 0 else {
                    self.espera.text = String(localized: "Alinea couldn’t start. Close it and open it again.",
                                                    comment: "El núcleo no arranca")
                    return
                }
                self.base = "http://127.0.0.1:\(puerto)"
                self.espera.removeFromSuperview()
                self.prepararIdioma {
                    self.web.load(URLRequest(url: URL(string: self.base + "/")!))
                }
            }
        }
    }

    /// La interfaz sale en el idioma que WKWebView manda en Accept-Language, que es el de la app
    /// (inglés o español, según los idiomas del iPhone). Con el iPhone en catalán, gallego o euskera
    /// la regla de Alinea pide español, pero la app saldría en inglés: entonces se pone la cookie del
    /// idioma solo para esta sesión, salvo que ya haya una (elegida a mano con «English» / «Español»).
    private func prepararIdioma(_ hecho: @escaping () -> Void) {
        guard Self.idiomaDelMovil() == "es", Bundle.main.preferredLocalizations.first != "es",
              let host = URL(string: base)?.host else { return hecho() }
        let galletas = web.configuration.websiteDataStore.httpCookieStore
        galletas.getAllCookies { todas in
            guard !todas.contains(where: { $0.name == "alinea_idioma" }),
                  let c = HTTPCookie(properties: [.name: "alinea_idioma", .value: "es", .domain: host, .path: "/"])
            else { return hecho() }
            galletas.setCookie(c) { hecho() }
        }
    }

    /// Idioma con la regla de la app (docs/TRADUCCION.md): la lista de idiomas preferidos, en orden;
    /// español si sale antes español, catalán, gallego o euskera; inglés si no.
    static func idiomaDelMovil() -> String {
        for l in Locale.preferredLanguages {
            switch l.lowercased().split(whereSeparator: { $0 == "-" || $0 == "_" }).first.map(String.init) {
            case "es", "ca", "gl", "eu": return "es"
            case "en": return "en"
            default: continue
            }
        }
        return "en"
    }

    // MARK: mensajes de la página (window.webkit.messageHandlers.app)

    func userContentController(_ uc: WKUserContentController, didReceive msg: WKScriptMessage) {
        guard let m = msg.body as? String else { return }
        if m == "restart" {
            ALNucleoReiniciar()
            web.load(URLRequest(url: URL(string: base + "/")!))
        } else if m.hasPrefix("open:"), let u = URL(string: String(m.dropFirst(5))) {
            abrir(u)
        }
    }

    // MARK: navegación

    func webView(_ w: WKWebView, decidePolicyFor a: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let u = a.request.url else { return decisionHandler(.cancel) }
        if u.absoluteString.hasPrefix(base + "/") || u.absoluteString == base || u.scheme == "about" {
            return decisionHandler(.allow)
        }
        decisionHandler(.cancel)
        abrir(u)
    }

    // target=_blank y window.open
    func webView(_ w: WKWebView, createWebViewWith c: WKWebViewConfiguration,
                 for a: WKNavigationAction, windowFeatures f: WKWindowFeatures) -> WKWebView? {
        if let u = a.request.url { abrir(u) }
        return nil
    }

    // El núcleo se ha cerrado (p. ej. tras mucho tiempo en segundo plano): volver a arrancarlo.
    func webViewWebContentProcessDidTerminate(_ w: WKWebView) {
        w.reload()
    }

    func webView(_ w: WKWebView, didFailProvisionalNavigation n: WKNavigation!, withError e: Error) {
        DispatchQueue.main.asyncAfter(deadline: .now() + 1) { [weak self] in
            guard let self, !self.base.isEmpty else { return }
            self.arrancar() // si el núcleo ya está en marcha, Iniciar devuelve el mismo puerto
        }
    }

    // alert / confirm de la página
    func webView(_ w: WKWebView, runJavaScriptAlertPanelWithMessage m: String,
                 initiatedByFrame f: WKFrameInfo, completionHandler: @escaping () -> Void) {
        let a = UIAlertController(title: nil, message: m, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: String(localized: "OK"), style: .default) { _ in completionHandler() })
        present(a, animated: true)
    }

    func webView(_ w: WKWebView, runJavaScriptConfirmPanelWithMessage m: String,
                 initiatedByFrame f: WKFrameInfo, completionHandler: @escaping (Bool) -> Void) {
        let a = UIAlertController(title: nil, message: m, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: String(localized: "Cancel"), style: .cancel) { _ in completionHandler(false) })
        a.addAction(UIAlertAction(title: String(localized: "OK"), style: .default) { _ in completionHandler(true) })
        present(a, animated: true)
    }

    /// Paneles de antenas (red local o la grabación por 127.0.0.1) dentro de la app; el resto, en Safari.
    private func abrir(_ u: URL) {
        guard u.scheme == "http" || u.scheme == "https" else { return }
        if Red.esLocal(u.host) {
            let p = UINavigationController(rootViewController: Panel(url: u))
            p.modalPresentationStyle = .fullScreen
            present(p, animated: true)
        } else {
            UIApplication.shared.open(u)
        }
    }
}

/// Panel web de una antena, con «Cerrar».
final class Panel: UIViewController, WKNavigationDelegate {
    private let url: URL
    private let web = WKWebView()

    init(url: URL) {
        self.url = url
        super.init(nibName: nil, bundle: nil)
    }

    required init?(coder: NSCoder) { fatalError("no se usa") }

    override func viewDidLoad() {
        super.viewDidLoad()
        title = String(localized: "Antenna settings page", comment: "Título del panel web de la antena")
        navigationItem.rightBarButtonItem = UIBarButtonItem(title: String(localized: "Close"), style: .done, target: self, action: #selector(cerrar))
        web.navigationDelegate = self
        web.frame = view.bounds
        web.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(web)
        web.load(URLRequest(url: url))
    }

    @objc private func cerrar() { dismiss(animated: true) }

    // Paneles con HTTPS y certificado propio de la antena: no se aceptan aquí; se ofrece Safari,
    // que pregunta al usuario.
    func webView(_ w: WKWebView, didFailProvisionalNavigation n: WKNavigation!, withError e: Error) {
        let ns = e as NSError
        guard ns.domain == NSURLErrorDomain, ns.code <= NSURLErrorSecureConnectionFailed,
              ns.code >= NSURLErrorClientCertificateRequired else { return }
        let a = UIAlertController(title: String(localized: "Secure connection"),
                                  message: String(localized: "This page uses a secure connection that can only be opened in Safari.",
                                                  comment: "Panel de antena con HTTPS y certificado propio"),
                                  preferredStyle: .alert)
        a.addAction(UIAlertAction(title: String(localized: "Open in Safari"), style: .default) { _ in
            UIApplication.shared.open(self.url)
            self.dismiss(animated: true)
        })
        a.addAction(UIAlertAction(title: String(localized: "Cancel"), style: .cancel) { _ in self.dismiss(animated: true) })
        present(a, animated: true)
    }
}
