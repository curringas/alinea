package es.alinea.app

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Contraseñas de las antenas, cifradas con una clave del Android Keystore (no sale del móvil).
 * Se guardan en las preferencias privadas de la app; no se incluyen en copias de seguridad.
 */
class Credenciales(context: Context) {
    private val prefs = context.getSharedPreferences("credenciales", Context.MODE_PRIVATE)

    private fun clave(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getKey(ALIAS, null) as? SecretKey)?.let { return it }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        gen.init(
            KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .build()
        )
        return gen.generateKey()
    }

    fun guardar(ip: String, datos: String) {
        val c = Cipher.getInstance("AES/GCM/NoPadding")
        c.init(Cipher.ENCRYPT_MODE, clave())
        val cifrado = c.iv + c.doFinal(datos.toByteArray(Charsets.UTF_8))
        prefs.edit().putString(ip, Base64.encodeToString(cifrado, Base64.NO_WRAP)).apply()
    }

    fun leer(ip: String): String {
        val b64 = prefs.getString(ip, null) ?: return ""
        return try {
            val b = Base64.decode(b64, Base64.NO_WRAP)
            val c = Cipher.getInstance("AES/GCM/NoPadding")
            c.init(Cipher.DECRYPT_MODE, clave(), GCMParameterSpec(128, b, 0, 12))
            String(c.doFinal(b, 12, b.size - 12), Charsets.UTF_8)
        } catch (e: Exception) {
            ""
        }
    }

    private companion object {
        const val ALIAS = "alinea-credenciales"
    }
}
