package es.alinea.app

import es.alinea.nucleo.Plataforma

/** Lo que el núcleo necesita de Android. */
class PlataformaAndroid(private val red: Red, private val credenciales: Credenciales) : Plataforma {
    override fun nombre(): String = "android"
    override fun ipLocal(): String = red.ip()
    override fun tipoConexion(): String = red.tipo()

    // Leer el nombre de la Wi-Fi exige el permiso de ubicación: no se pide (no hace falta para medir).
    override fun ssid(): String = ""

    override fun guardarCredencial(ip: String, datos: String) = credenciales.guardar(ip, datos)
    override fun leerCredencial(ip: String): String = credenciales.leer(ip)
}
