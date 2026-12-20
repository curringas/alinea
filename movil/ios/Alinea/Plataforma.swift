import Foundation
import Nucleo
import Security

/// Lo que el núcleo necesita del iPhone: su IP en la red de las antenas y el Llavero.
final class PlataformaIOS: NSObject, ALNucleoPlataformaProtocol {
    static let compartida = PlataformaIOS()

    func nombre() -> String { "ios" }
    func ipLocal() -> String { Red.actual()?.ip ?? "" }
    func tipoConexion() -> String { Red.actual()?.tipo ?? "" }
    // El nombre de la Wi-Fi exige permiso de ubicación y una capacidad especial: no se pide.
    func ssid() -> String { "" }

    private let servicio = "es.alinea.app.antenas"

    func guardarCredencial(_ ip: String?, datos: String?) throws {
        guard let ip, let datos else { return }
        let q: [String: Any] = [kSecClass as String: kSecClassGenericPassword,
                                kSecAttrService as String: servicio, kSecAttrAccount as String: ip]
        SecItemDelete(q as CFDictionary)
        var nuevo = q
        nuevo[kSecValueData as String] = Data(datos.utf8)
        nuevo[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        let r = SecItemAdd(nuevo as CFDictionary, nil)
        if r != errSecSuccess {
            throw NSError(domain: "Llavero", code: Int(r))
        }
    }

    func leerCredencial(_ ip: String?) -> String {
        guard let ip else { return "" }
        let q: [String: Any] = [kSecClass as String: kSecClassGenericPassword,
                                kSecAttrService as String: servicio, kSecAttrAccount as String: ip,
                                kSecReturnData as String: true, kSecMatchLimit as String: kSecMatchLimitOne]
        var res: AnyObject?
        guard SecItemCopyMatching(q as CFDictionary, &res) == errSecSuccess, let d = res as? Data else { return "" }
        return String(data: d, encoding: .utf8) ?? ""
    }
}

/// Red de las antenas: la Wi-Fi (en0) o un adaptador de cable (en1, en2…), con IPv4 privada.
enum Red {
    static func actual() -> (ip: String, tipo: String)? {
        var lista: UnsafeMutablePointer<ifaddrs>?
        guard getifaddrs(&lista) == 0, let primera = lista else { return nil }
        defer { freeifaddrs(lista) }
        var wifi: String?, cable: String?
        for p in sequence(first: primera, next: { $0.pointee.ifa_next }) {
            let i = p.pointee
            guard let dir = i.ifa_addr, dir.pointee.sa_family == UInt8(AF_INET),
                  (i.ifa_flags & UInt32(IFF_UP)) != 0, (i.ifa_flags & UInt32(IFF_LOOPBACK)) == 0 else { continue }
            let nombre = String(cString: i.ifa_name)
            guard nombre.hasPrefix("en") else { continue }
            var host = [CChar](repeating: 0, count: Int(NI_MAXHOST))
            guard getnameinfo(dir, socklen_t(dir.pointee.sa_len), &host, socklen_t(host.count), nil, 0, NI_NUMERICHOST) == 0 else { continue }
            let ip = String(cString: host)
            // Solo redes privadas de verdad: las 169.254 son enlaces internos (p. ej. el cable con
            // el Mac) o un cable sin servidor de direcciones, donde no hay antenas que buscar.
            guard esLocal(ip), !ip.hasPrefix("169.254."), !ip.hasPrefix("127.") else { continue }
            if nombre == "en0" { wifi = wifi ?? ip } else { cable = cable ?? ip }
        }
        if let cable { return (cable, "cable") }
        if let wifi { return (wifi, "wifi") }
        return nil
    }

    /// ¿Dirección IPv4 de la red local (antena) o del propio móvil?
    static func esLocal(_ host: String?) -> Bool {
        guard let host else { return false }
        let p = host.split(separator: ".").compactMap { Int($0) }
        guard p.count == 4, p.allSatisfy({ (0...255).contains($0) }) else { return false }
        return p[0] == 127 || p[0] == 10 || (p[0] == 172 && (16...31).contains(p[1])) ||
            (p[0] == 192 && p[1] == 168) || (p[0] == 169 && p[1] == 254)
    }
}
