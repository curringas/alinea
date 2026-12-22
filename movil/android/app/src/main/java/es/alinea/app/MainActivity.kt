package es.alinea.app

import android.annotation.SuppressLint
import android.app.Activity
import android.graphics.Color
import android.media.AudioManager
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.Message
import android.speech.tts.TextToSpeech
import android.view.Gravity
import android.view.WindowManager
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import android.widget.TextView
import es.alinea.nucleo.Nucleo
import java.util.Locale

/**
 * Pantalla principal: arranca el núcleo Go (busca antenas, mide y sirve la interfaz) y la
 * muestra en una WebView contra http://127.0.0.1:<puerto>/. Mientras está abierta, la pantalla
 * no se apaga (se está alineando).
 */
class MainActivity : Activity() {
    private var web: WebView? = null
    private var base = ""
    private lateinit var red: Red
    private var voz: TextToSpeech? = null
    private var vozLista = false
    // Idioma de la voz: el del móvil hasta que la página diga el de la interfaz (idioma()).
    @Volatile private var vozIdioma = idiomaDelMovil()
    private val principal = Handler(Looper.getMainLooper())

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        volumeControlStream = AudioManager.STREAM_MUSIC // las teclas de volumen suben los pitidos

        val raiz = FrameLayout(this).apply { setBackgroundColor(Color.parseColor("#D7F500")) }
        val espera = TextView(this).apply {
            text = getString(R.string.arrancando)
            textSize = 20f
            setTextColor(Color.parseColor("#0D0D0D"))
            gravity = Gravity.CENTER
        }
        raiz.addView(espera, FrameLayout.LayoutParams(-1, -1))
        Ventanas.respetarBarras(raiz)
        setContentView(raiz)
        Ventanas.atras(this) { web }

        red = Red(this).also { it.empezar() }
        voz = TextToSpeech(this) { estado ->
            if (estado == TextToSpeech.SUCCESS) {
                voz?.language = vozIdioma
                vozLista = true
            }
        }

        val plataforma = PlataformaAndroid(red, Credenciales(this))
        Thread {
            try {
                // Un momento para que llegue la red elegida antes de la primera búsqueda.
                Thread.sleep(300)
                val puerto = Nucleo.iniciar(filesDir.absolutePath, BuildConfigVersion.nombre(this), plataforma)
                base = "http://127.0.0.1:$puerto"
                principal.post { mostrar(raiz, espera) }
            } catch (e: Exception) {
                principal.post { espera.text = getString(R.string.error_arranque) }
            }
        }.start()
    }

    @SuppressLint("SetJavaScriptEnabled")
    private fun mostrar(raiz: FrameLayout, espera: TextView) {
        val w = WebView(this)
        w.setBackgroundColor(Color.parseColor("#F4F6F2"))
        with(w.settings) {
            javaScriptEnabled = true
            domStorageEnabled = true
            mediaPlaybackRequiresUserGesture = false
            setSupportMultipleWindows(true) // enlaces target=_blank: se reciben en onCreateWindow
        }
        w.addJavascriptInterface(Puente(), "AlineaAndroid")
        w.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(v: WebView, r: WebResourceRequest): Boolean {
                val u = r.url.toString()
                if (u.startsWith("$base/") || u == base) return false
                Ventanas.abrir(this@MainActivity, u)
                return true
            }
        }
        w.webChromeClient = object : WebChromeClient() {
            // window.open / target=_blank: se averigua la URL con una WebView de paso y se abre fuera.
            override fun onCreateWindow(v: WebView, dialogo: Boolean, gesto: Boolean, res: Message): Boolean {
                val paso = WebView(this@MainActivity)
                paso.webViewClient = object : WebViewClient() {
                    override fun shouldOverrideUrlLoading(p: WebView, r: WebResourceRequest): Boolean {
                        Ventanas.abrir(this@MainActivity, r.url.toString())
                        p.destroy()
                        return true
                    }
                }
                (res.obj as WebView.WebViewTransport).webView = paso
                res.sendToTarget()
                return true
            }
        }
        raiz.addView(w, FrameLayout.LayoutParams(-1, -1))
        raiz.removeView(espera)
        web = w
        w.loadUrl("$base/")
    }

    /** Mensajes de la página (window.alineaApp, definido en /plataforma.js). */
    inner class Puente {
        @JavascriptInterface
        fun mensaje(m: String) {
            principal.post {
                when {
                    m == "restart" -> {
                        Nucleo.reiniciar()
                        web?.loadUrl("$base/")
                    }
                    m.startsWith("open:") -> Ventanas.abrir(this@MainActivity, m.removePrefix("open:"))
                }
            }
        }

        // La WebView de Android no trae síntesis de voz: /plataforma.js la imita con estas dos.
        @JavascriptInterface
        fun hablar(texto: String, velocidad: Float) {
            if (!vozLista) return
            voz?.setSpeechRate(velocidad.coerceIn(0.5f, 2f))
            voz?.speak(texto, TextToSpeech.QUEUE_FLUSH, null, "alinea")
        }

        @JavascriptInterface
        fun callar() {
            voz?.stop()
        }

        // Idioma de la interfaz («es» o «en»), para que la voz hable en el mismo (/plataforma.js).
        @JavascriptInterface
        fun idioma(tag: String) {
            val l = localeDeVoz(tag)
            principal.post {
                vozIdioma = l
                if (vozLista) voz?.language = l
            }
        }
    }

    override fun onDestroy() {
        web?.destroy()
        voz?.shutdown()
        if (isFinishing) {
            Nucleo.parar()
            red.terminar()
        }
        super.onDestroy()
    }

    @Deprecated("Android 12 y anteriores")
    override fun onBackPressed() {
        val w = web
        if (w != null && w.canGoBack()) w.goBack() else super.onBackPressed()
    }

}

/** Voz en español o en inglés de Estados Unidos según la etiqueta del idioma («es», «en-GB»…). */
fun localeDeVoz(tag: String): Locale =
    if (tag.lowercase().startsWith("es")) Locale("es", "ES") else Locale.US

/**
 * Idioma del móvil con la regla de la app (docs/TRADUCCION.md): se recorre la lista de idiomas
 * preferidos en orden; español si sale antes español, catalán, gallego o euskera; inglés si sale
 * antes inglés o si no sale ninguno de ellos.
 */
fun idiomaDelMovil(): Locale {
    val lista = android.os.LocaleList.getDefault()
    for (i in 0 until lista.size()) {
        when (lista[i].language) {
            "es", "ca", "gl", "eu" -> return localeDeVoz("es")
            "en" -> return localeDeVoz("en")
        }
    }
    return localeDeVoz("en")
}

/** Versión de la app (la de VERSION, puesta en build.gradle.kts). */
object BuildConfigVersion {
    fun nombre(a: Activity): String =
        runCatching { a.packageManager.getPackageInfo(a.packageName, 0).versionName }.getOrNull() ?: "0.0.0"
}
