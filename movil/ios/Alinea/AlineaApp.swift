// App de Alinea para iPhone: una ventana (WKWebView) sobre el núcleo Go, compilado con gomobile
// en Nucleo.xcframework (lo genera ../construir.sh ios). El núcleo busca las antenas, mide y
// sirve la interfaz en http://127.0.0.1:<puerto>/.
import AVFoundation
import Nucleo
import SwiftUI
import UIKit

@main
struct AlineaApp: App {
    @UIApplicationDelegateAdaptor(Delegado.self) var delegado

    var body: some Scene {
        WindowGroup {
            PantallaPrincipal()
                .ignoresSafeArea(.container, edges: [.bottom, .horizontal])
                .background(Color(red: 0xD7 / 255, green: 0xF5 / 255, blue: 0))
        }
    }
}

final class Delegado: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication,
                     didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        // Pitidos y voz aunque el interruptor de silencio esté puesto, y mezclados con otra música.
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .default, options: [.mixWithOthers])
        try? AVAudioSession.sharedInstance().setActive(true)
        // Mientras se alinea, la pantalla no se apaga.
        application.isIdleTimerDisabled = true
        return true
    }

    func applicationWillTerminate(_ application: UIApplication) {
        ALNucleoParar()
    }
}

struct PantallaPrincipal: UIViewControllerRepresentable {
    func makeUIViewController(context: Context) -> VistaWeb { VistaWeb() }
    func updateUIViewController(_ vc: VistaWeb, context: Context) {}
}
