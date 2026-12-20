package es.alinea.app

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import java.net.Inet4Address

/**
 * Red de las antenas: la Wi-Fi o el cable (adaptador USB a Ethernet) del móvil.
 *
 * Si esa red no tiene internet, Android manda el tráfico por los datos móviles. Para que el
 * núcleo llegue a las antenas, se ata la app a esa red (bindProcessToNetwork); el catálogo y los
 * informes se intentan más tarde si por ella no hay internet.
 */
class Red(context: Context) {
    private val cm = context.getSystemService(ConnectivityManager::class.java)
    private val redes = LinkedHashMap<Network, Pair<NetworkCapabilities?, LinkProperties?>>()
    @Volatile private var elegida: Network? = null

    private val aviso = object : ConnectivityManager.NetworkCallback() {
        override fun onCapabilitiesChanged(n: Network, c: NetworkCapabilities) =
            cambiar { redes[n] = Pair(c, redes[n]?.second) }

        override fun onLinkPropertiesChanged(n: Network, l: LinkProperties) =
            cambiar { redes[n] = Pair(redes[n]?.first, l) }

        override fun onLost(n: Network) = cambiar { redes.remove(n) }
    }

    fun empezar() {
        val pedir = NetworkRequest.Builder()
            .addTransportType(NetworkCapabilities.TRANSPORT_WIFI)
            .addTransportType(NetworkCapabilities.TRANSPORT_ETHERNET)
            .removeCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .build()
        cm.registerNetworkCallback(pedir, aviso)
    }

    fun terminar() {
        runCatching { cm.unregisterNetworkCallback(aviso) }
        cm.bindProcessToNetwork(null)
    }

    @Synchronized
    private fun cambiar(f: () -> Unit) {
        f()
        // Primero el cable (adaptador USB), luego la Wi-Fi; solo redes con dirección IPv4.
        val nueva = redes.entries
            .filter { ipv4(it.value.second) != null }
            .sortedBy { if (it.value.first?.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) == true) 0 else 1 }
            .firstOrNull()?.key
        if (nueva != elegida) {
            elegida = nueva
            cm.bindProcessToNetwork(nueva)
        }
    }

    private fun ipv4(l: LinkProperties?): String? =
        l?.linkAddresses?.map { it.address }
            ?.firstOrNull { it is Inet4Address && !it.isLoopbackAddress && !it.isLinkLocalAddress }?.hostAddress

    @Synchronized
    fun ip(): String = elegida?.let { ipv4(redes[it]?.second) } ?: ""

    @Synchronized
    fun tipo(): String {
        val c = elegida?.let { redes[it]?.first } ?: return ""
        return when {
            c.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) -> "cable"
            c.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) -> "wifi"
            else -> ""
        }
    }
}
