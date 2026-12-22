#!/usr/bin/env python3
"""Rellena la web antes de publicarla (lo llama scripts/publicar-web.sh).

    preparar-web.py <carpeta de la web> <catalogo.json> <version> <fecha AAAA-MM-DD>

- index.html y en/index.html (inglés): la tabla de antenas compatibles en el propio HTML (los buscadores y los agentes de
  IA no siempre ejecutan JavaScript), la versión y los datos estructurados.
- llms.txt: resumen en texto para agentes de IA (en español y, debajo, en inglés), con la lista de marcas.
- sitemap.xml: fecha de la última publicación.
"""
import html
import json
import sys
from pathlib import Path

web, catalogo, version, fecha = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3], sys.argv[4]
marcas = json.loads(catalogo.read_text(encoding="utf-8"))["marcas"]


def estado(m):
    if m.get("verificada"):
        return "probada", "t-ok", "probada con antenas reales"
    if m.get("leer") and m.get("entrar"):
        return "lee la señal", "t-lee", "lee la señal según la documentación del fabricante, aún sin probar con equipo real"
    return "solo detecta", "t-det", "la reconoce y abre su panel web"


filas = "".join(
    f'<tr><td><b>{html.escape(m["nombre"])}</b></td><td><small>{html.escape(m.get("modelos", ""))}</small></td>'
    f'<td><span class="tag {estado(m)[1]}">{estado(m)[0]}</span></td></tr>'
    for m in marcas
)
lista = "\n".join(f'- **{m["nombre"]}**: {estado(m)[2]}. Modelos: {m.get("modelos", "")}.' for m in marcas)
probadas = ", ".join(m["nombre"] for m in marcas if m.get("verificada"))


# Inglés: estados y los trozos en español de «modelos» del catálogo (si aparece uno nuevo, añadirlo aquí).
def estado_en(m):
    if m.get("verificada"):
        return "tested", "t-ok", "tested with real antennas"
    if m.get("leer") and m.get("entrar"):
        return "reads the signal", "t-lee", "reads the signal following the manufacturer’s documentation, not yet tested with real hardware"
    return "detects only", "t-det", "recognizes it and opens its web panel"


MODELOS_EN = {
    "enlaces WISP punto a punto": "WISP point-to-point links",
    "requiere activar «REST Management» en su panel": "requires turning on “REST Management” in its web panel",
}


def modelos_en(m):
    s = m.get("modelos", "")
    for es, en in MODELOS_EN.items():
        s = s.replace(es, en)
    return s


filas_en = "".join(
    f'<tr><td><b>{html.escape(m["nombre"])}</b></td><td><small>{html.escape(modelos_en(m))}</small></td>'
    f'<td><span class="tag {estado_en(m)[1]}">{estado_en(m)[0]}</span></td></tr>'
    for m in marcas
)
lista_en = "\n".join(f'- **{m["nombre"]}**: {estado_en(m)[2]}. Models: {modelos_en(m)}.' for m in marcas)


def rellenar(nombre, cambios):
    p = web / nombre
    t = p.read_text(encoding="utf-8")
    for marca, valor in cambios.items():
        if marca not in t:
            sys.exit(f"preparar-web: falta {marca} en {nombre}")
        t = t.replace(marca, valor)
    p.write_text(t, encoding="utf-8")


rellenar("index.html", {"<!--MARCAS-->": filas, "__VERSION__": version, "__FECHA__": fecha})
rellenar("en/index.html", {"<!--MARCAS-->": filas_en, "__VERSION__": version, "__FECHA__": fecha})
rellenar("llms.txt", {"__MARCAS_EN__": lista_en, "__MARCAS__": lista, "__PROBADAS__": probadas, "__VERSION__": version, "__FECHA__": fecha})
rellenar("sitemap.xml", {"__FECHA__": fecha})
print(f"Web preparada: versión {version}, {len(marcas)} marcas")
