// App de Alinea para Android: una ventana (WebView) sobre el núcleo Go, compilado con gomobile
// en libs/nucleo.aar (lo genera ../construir.sh). Versión: la del archivo VERSION del proyecto.
import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

val version = rootProject.file("../../VERSION").readText().trim()
// versionCode: 0.2.17 -> 217 (mayor*10000 + menor*100 + parche); siempre creciente.
val codigo = version.split(".").map { it.toInt() }.let { it[0] * 10000 + it[1] * 100 + it[2] }

// Firma de publicación: variables de entorno (GitHub Actions) o, en el Mac del autor,
// ~/.config/alinea/android-firma.properties (privado, nunca al repositorio). Ver docs/MOVIL.md.
val firma = Properties().apply {
    val f = File(System.getProperty("user.home"), ".config/alinea/android-firma.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}
fun dato(clave: String, entorno: String): String? = System.getenv(entorno) ?: firma.getProperty(clave)

android {
    namespace = "es.alinea.app"
    compileSdk = 36

    defaultConfig {
        applicationId = "es.alinea.app"
        minSdk = 26
        targetSdk = 36
        versionCode = codigo
        versionName = version
    }

    signingConfigs {
        create("publicar") {
            val almacen = dato("almacen", "ALINEA_ANDROID_ALMACEN")
            if (almacen != null) {
                storeFile = file(almacen)
                storePassword = dato("clave", "ALINEA_ANDROID_CLAVE")
                keyAlias = dato("alias", "ALINEA_ANDROID_ALIAS") ?: "alinea"
                keyPassword = dato("clave", "ALINEA_ANDROID_CLAVE")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            val c = signingConfigs.getByName("publicar")
            if (c.storeFile != null) signingConfig = c
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlin { jvmToolchain(17) }
    // Librerías comprimidas: el APK de la web pesa la mitad (Google Play reparte por arquitectura).
    packaging { jniLibs { useLegacyPackaging = true } }
}

dependencies {
    implementation(files("libs/nucleo.aar"))
}
