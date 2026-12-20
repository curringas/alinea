package es.alinea.app

import android.app.Activity
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.view.View
import android.view.WindowInsets
import android.webkit.WebView
import android.window.OnBackInvokedDispatcher
import java.net.Inet4Address
import java.net.InetAddress

/** Utilidades comunes de las dos pantallas. */
object Ventanas {
    /** Deja sitio a las barras del sistema (Android 15+ dibuja la app de borde a borde). */
    fun respetarBarras(v: View) {
        v.setOnApplyWindowInsetsListener { vista, insets ->
            val b = if (Build.VERSION.SDK_INT >= 30) {
                insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.ime() or WindowInsets.Type.displayCutout())
                    .let { intArrayOf(it.left, it.top, it.right, it.bottom) }
            } else {
                @Suppress("DEPRECATION")
                intArrayOf(insets.systemWindowInsetLeft, insets.systemWindowInsetTop, insets.systemWindowInsetRight, insets.systemWindowInsetBottom)
            }
            vista.setPadding(b[0], b[1], b[2], b[3])
            insets
        }
    }

    /** Botón o gesto «atrás»: primero dentro de la página; si no hay a dónde volver, lo normal. */
    fun atras(a: Activity, web: () -> WebView?) {
        if (Build.VERSION.SDK_INT >= 33) {
            a.onBackInvokedDispatcher.registerOnBackInvokedCallback(OnBackInvokedDispatcher.PRIORITY_DEFAULT) {
                val w = web()
                if (w != null && w.canGoBack()) w.goBack() else a.finish()
            }
        }
    }

    /** ¿Es una dirección de la red local (una antena) o del propio móvil? */
    fun esLocal(host: String?): Boolean {
        if (host.isNullOrEmpty() || !host.matches(Regex("""\d{1,3}(\.\d{1,3}){3}"""))) return false
        val ip = runCatching { InetAddress.getByName(host) }.getOrNull() as? Inet4Address ?: return false
        return ip.isLoopbackAddress || ip.isSiteLocalAddress || ip.isLinkLocalAddress
    }

    /** Abre un enlace: paneles de antenas dentro de la app; el resto (la web), en el navegador. */
    fun abrir(a: Activity, url: String) {
        val u = Uri.parse(url)
        if ((u.scheme == "http" || u.scheme == "https") && esLocal(u.host)) {
            a.startActivity(Intent(a, PanelActivity::class.java).putExtra(PanelActivity.URL, url))
        } else {
            runCatching { a.startActivity(Intent(Intent.ACTION_VIEW, u)) }
        }
    }
}
