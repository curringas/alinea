#!/usr/bin/env python3
"""Comprueba la sintaxis del JavaScript de las páginas (incluido el que va dentro de <script>).
Un error de sintaxis rompe la página entera sin que lo detecten las pruebas de Go.
Con una carpeta como argumento, comprueba las páginas de esa carpeta (p. ej. las traducidas)."""
import glob, os, re, subprocess, sys, tempfile, shutil
if not shutil.which("node"):
    print("(sin node: no se comprueba el JavaScript)"); sys.exit(0)
mal = 0
carpeta = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(__file__), "web")
for f in sorted(glob.glob(os.path.join(carpeta, "*"))):
    if f.endswith(".min.js") or not f.endswith((".html", ".js")):
        continue
    s = open(f, encoding="utf-8").read()
    js = s if f.endswith(".js") else "\n".join(re.findall(r"<script>(.*?)</script>", s, re.S))
    js = re.sub(r"\{\{[^}]*\}\}", "null", js)  # valores de las plantillas de Go
    with tempfile.NamedTemporaryFile("w", suffix=".js", delete=False) as t:
        t.write(js)
    r = subprocess.run(["node", "--check", t.name], capture_output=True, text=True)
    os.unlink(t.name)
    if r.returncode != 0:
        mal += 1
        print(f"JavaScript con errores en {os.path.basename(f)}:\n{r.stderr}")
sys.exit(1 if mal else 0)
