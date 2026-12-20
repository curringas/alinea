package es.alinea.app

import android.annotation.SuppressLint
import android.app.Activity
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.net.http.SslError
import android.os.Bundle
import android.view.Gravity
import android.webkit.SslErrorHandler
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast

/**
 * Panel web de una antena (o el panel a través de la grabación de «Ayúdanos a añadir tu
 * antena»), dentro de la app y con un botón para volver.
 */
class PanelActivity : Activity() {
    private var web: WebView? = null

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val url = intent.getStringExtra(URL) ?: run { finish(); return }

        val raiz = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(Color.parseColor("#D7F500"))
        }
        val barra = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(24, 8, 24, 8)
        }
        barra.addView(TextView(this).apply {
            text = getString(R.string.panel)
            textSize = 18f
            setTextColor(Color.parseColor("#0D0D0D"))
        }, LinearLayout.LayoutParams(0, -2, 1f))
        barra.addView(Button(this).apply {
            text = getString(R.string.cerrar)
            setOnClickListener { finish() }
        })
        raiz.addView(barra, LinearLayout.LayoutParams(-1, -2))

        val w = WebView(this)
        with(w.settings) {
            javaScriptEnabled = true
            domStorageEnabled = true
            builtInZoomControls = true
            displayZoomControls = false
            useWideViewPort = true
            loadWithOverviewMode = true
        }
        w.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(v: WebView, r: WebResourceRequest): Boolean {
                if (Ventanas.esLocal(r.url.host)) return false
                Ventanas.abrir(this@PanelActivity, r.url.toString())
                return true
            }

            // Los paneles con HTTPS de las antenas llevan certificados propios: no se aceptan aquí
            // (sería inseguro); se ofrece abrirlo en el navegador, que pregunta al usuario.
            override fun onReceivedSslError(v: WebView, h: SslErrorHandler, e: SslError) {
                h.cancel()
                Toast.makeText(this@PanelActivity, R.string.https_navegador, Toast.LENGTH_LONG).show()
                runCatching { startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(e.url))) }
                finish()
            }
        }
        raiz.addView(w, LinearLayout.LayoutParams(-1, 0, 1f))
        Ventanas.respetarBarras(raiz)
        setContentView(raiz)
        Ventanas.atras(this) { web }
        web = w
        w.loadUrl(url)
    }

    override fun onDestroy() {
        web?.destroy()
        super.onDestroy()
    }

    @Deprecated("Android 12 y anteriores")
    override fun onBackPressed() {
        val w = web
        if (w != null && w.canGoBack()) w.goBack() else super.onBackPressed()
    }

    companion object {
        const val URL = "url"
    }
}
