# Política de firma de código (Code signing policy)

**Estado:** los programas de Windows **aún no van firmados**. La firma gratuita para código
abierto de [SignPath Foundation](https://signpath.org/) se solicitó en diciembre de 2026 y no se
concedió porque el proyecto todavía es poco conocido; se volverá a pedir más adelante. Mientras
tanto, la primera vez Windows muestra «Windows protegió su PC» (Más información › Ejecutar de
todas formas). Esta política se aplicará en cuanto haya firma.

## Qué se firma

Solo los programas de Windows de este proyecto, construidos por
[`.github/workflows/windows.yml`](../.github/workflows/windows.yml) en GitHub Actions directamente
desde este repositorio:

- `Alinea.exe`: la app (nombre de producto «Alinea» y versión del archivo `VERSION`).
- `Alinea-Instalador.exe`: el instalador NSIS ([`nucleo/windows/instalador.nsi`](../nucleo/windows/instalador.nsi)),
  generado con el `Alinea.exe` ya firmado.

No se firma código de terceros por separado. Alinea no incluye componentes propietarios; sus
dependencias son de código abierto y van dentro del mismo ejecutable:

| Componente | Licencia | Cómo va |
|---|---|---|
| [go-webview2](https://github.com/jchv/go-webview2) (ventana de Windows) | MIT | compilado desde el código |
| [go-winloader](https://github.com/jchv/go-winloader) | ISC | compilado desde el código |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | BSD-3-Clause | compilado desde el código |
| `WebView2Loader.dll` del SDK de WebView2 de Microsoft (incluido en go-webview2) | BSD-3-Clause | binario de Microsoft incrustado tal cual |

## Responsables

| Papel | Quién |
|---|---|
| Autores (pueden subir cambios sin más revisión) | [curringas](https://github.com/curringas) |
| Revisores (revisan los cambios de cualquier otra persona antes de aceptarlos) | [curringas](https://github.com/curringas) |
| Aprobadores (aprueban a mano cada solicitud de firma) | [curringas](https://github.com/curringas) |

Todos los responsables usan verificación en dos pasos en GitHub (y la usarán en el servicio de firma).

## Privacidad

Alinea envía informes técnicos automáticos (sin contraseñas, cookies, direcciones IP ni MAC) y un
aviso de uso anónimo al día a `alinea.palabrea.com`, para mejorar la app. El instalador lo explica
en su página «Privacidad» (desde la versión 0.2.15) y deja desactivarlo; también se puede desactivar en cualquier momento en el
pie de la ventana de la app. Política completa: <https://alinea.palabrea.com/#privacidad>.

La app también consulta `alinea.palabrea.com` para avisar de versiones nuevas, actualizarse cuando
el usuario lo pide (comprobando la firma ed25519 y la huella SHA-256 de la descarga) y actualizar la
lista de marcas (también firmada).

## Desinstalación

El instalador crea su desinstalador, accesible desde **Configuración › Aplicaciones**. Al
desinstalar pregunta si borrar también los datos (contraseñas guardadas y ajustes).
