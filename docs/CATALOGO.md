# Catálogo de marcas (recetas)

Las marcas de antena se describen con **datos**, no con código, en
`nucleo/internal/catalogo/catalogo.json`. Ese archivo va **dentro de la app** (funciona sin
internet) y además se puede **publicar firmado** para que las apps instaladas se actualicen
solas cuando tengan conexión, sin sacar versión nueva.

## Qué tiene una receta

| Campo | Para qué |
|---|---|
| `id`, `nombre`, `modelos`, `verificada` | Identidad. `verificada: true` solo si se ha probado con equipo real. |
| `fabrica` | Usuario, contraseña e IPs **de fábrica** (públicas). `solo_clave` si solo pide contraseña. |
| `huella` | Cómo reconocer su panel web: cabecera (`cabecera` + `cabecera_contiene`) o textos del cuerpo (`cuerpo_contiene`, todos). Basta una regla. El orden de las recetas es su prioridad. |
| `esquemas` | `https`/`http` a probar al entrar, en orden. |
| `entrar` | Alternativas de login (se prueban en orden). Cada una: `pasos` con `peticion`, `extraer` variables, `exigir` y `errores` conocidos; `fijar` variables constantes si vale. |
| `rol` | Opcional: cómo saber si es la estación o el AP (`reglas`: texto → `estacion`/`ap`). |
| `leer` | Cómo leer la señal: `peticion`, `valor` (rutas `json` o `regex`), `divisor`, `rango`, `solo_en: estacion`, `caduca_si_contiene`, `positivo_caduca` (un positivo = sesión caducada, salvo si hay enlace), `enlace_si_contiene` (textos que dicen que la antena está enlazada aunque la cifra no valga: la app dirá «enlace activo, lectura no válida» y no «sin enlace»). Las alternativas de `valor` se prueban en orden y solo cuentan las cifras negativas dentro de `rango`. |
| `rol_al_escanear` | Entrar con la clave de fábrica al escanear para mostrar rol y señal (solo si es inocuo). |
| `intervalo_min_ms` | Mínimo entre lecturas (la app lee cada 1 s como mínimo). |

**Formato 2** (las recetas que lo usen llevan `"formato": 2`; las apps antiguas las ignoran):
- `calcular` en un paso, antes de la petición: lista de `{var, texto, op}` con `op` = `md5`,
  `md5_mayus`, `base64`, `json` (escapar para ir entre comillas en un JSON), `url` o vacío.
  Ej. Pharos: `h2 = md5_mayus(md5_mayus(clave) + ":" + nonce)`.
- Extractores `cookie` (valor de una cookie de la respuesta) y `url` (regex sobre la URL final
  tras redirecciones, p. ej. el `stok` de LuCI).
- `cuerpo_regex` en `exigir` y en `errores`.

Sin `entrar`/`leer`, la marca **solo se detecta**: la app dice que aún no puede leerla y ofrece
abrir su panel web.

Variables en textos: `${usuario}`, `${clave}`, `${ip}` y las extraídas. Rutas JSON:
`wireless.sta[0].signal`, `[0].signal`. Las cabeceras que quedan vacías no se envían.

**Límites de seguridad** (los impone la app, no la receta): solo se habla con la IP de la
antena elegida, se bloquean redirecciones a otros equipos y nunca se ejecuta nada en el ordenador.

## Añadir o corregir una marca

1. Edita `catalogo.json` y **sube `version`** (y `fecha`).
2. Añade un simulador de su panel en `nucleo/internal/catalogo/recetas_test.go` (copia uno
   existente) con respuestas reales si las tienes (quitando IPs y datos de la red).
3. `./nucleo/probar.sh`
4. Para que llegue a las apps ya instaladas: firma y publica (abajo). Para la próxima versión de
   la app basta con dejarlo en el repo.

## Firmar y publicar

```bash
./scripts/publicar-web.sh               # pruebas + firma + sube landing y catálogo
./scripts/publicar-web.sh --descargas   # además la app de Mac (zip) y Windows (exe)
```

Se publica en **https://alinea.palabrea.com**. El destino de `rsync` se configura en
`scripts/publicar.local.sh` (no versionado: `ALINEA_WEB_DESTINO="usuario@host:/ruta/web/"`). La app descarga
`https://alinea.palabrea.com/catalogo/catalogo.json` y su `.sig` (`URLPorDefecto` en
`nucleo/internal/catalogo/catalogo.go`). La tabla de marcas de la web y la lista de `llms.txt` se
generan desde el mismo catálogo al publicar (`scripts/preparar-web.py`).

Para comprobar una firma publicada: `go run ./cmd/alinea-catalogo verificar <archivo>` (desde
`nucleo/`). La misma clave firma también `descargas/actualizacion.json`, de la que dependen las
actualizaciones con un clic (ver `docs/OPERACION.md`).

La clave privada está en `~/.config/alinea/catalogo-privada.key` (0600; **no** va al repo; otra
ruta con `ALINEA_CATALOGO_CLAVE_ARCHIVO`): el script firma en el Mac y solo sube la firma.
Hay una copia en `secretos/catalogo-privada.key` dentro del repo, **ignorada por git**; la
herramienta la usa si falta la de `~/.config`.
Si se pierde, se genera otra con `alinea-catalogo claves`, se pone la nueva clave pública en
`catalogo.go` y hay que sacar versión de la app. **Guarda una copia en un sitio seguro.**

La app lo comprueba al arrancar y cada 6 h, en segundo plano, si ha pasado un día desde la última vez; acepta el catálogo solo si la firma
es válida, el formato es compatible y la versión es mayor que la que tiene.
