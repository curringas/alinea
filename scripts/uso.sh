#!/bin/bash
# Resumen del uso de la app a partir de los avisos anónimos (web-publica/api/uso.php).
#   ./scripts/uso.sh
# Destino: igual que publicar-web.sh (ALINEA_WEB_DESTINO o scripts/publicar.local.sh).
set -e
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
[ -z "$ALINEA_WEB_DESTINO" ] && [ -f "$RAIZ/scripts/publicar.local.sh" ] && source "$RAIZ/scripts/publicar.local.sh"
DESTINO="${ALINEA_WEB_DESTINO:?Define ALINEA_WEB_DESTINO o crea scripts/publicar.local.sh}"
HOST="${DESTINO%%:*}"; WEB="${DESTINO#*:}"; PRIVADO="$(dirname "${WEB%/}")/private"
ssh "$HOST" "cat $PRIVADO/uso/*.jsonl 2>/dev/null" | python3 -c '
import json, sys, datetime as dt
from collections import Counter, defaultdict
avisos = [json.loads(l) for l in sys.stdin if l.strip()]
if not avisos:
    print("Aún no hay avisos de uso."); sys.exit()
hoy = dt.date.today()
dias = defaultdict(set); ultimo = {}; primero = {}
for a in avisos:
    d = dt.date.fromisoformat(a["d"]); dias[d].add(a["i"])
    if a["i"] not in ultimo or d >= ultimo[a["i"]][0]: ultimo[a["i"]] = (d, a)
    primero[a["i"]] = min(primero.get(a["i"], d), d)
def activas(n): return len({i for i, (d, _) in ultimo.items() if (hoy - d).days < n})
print(f"Instalaciones vistas alguna vez: {len(ultimo)}")
print(f"Activas: hoy {activas(1)} · últimos 7 días {activas(7)} · últimos 30 días {activas(30)}")
rec = [a for d, a in ultimo.values() if (hoy - d).days < 30]
print("Por sistema (30 días):", dict(Counter(a["s"] for a in rec)))
print("Por versión (30 días):", dict(sorted(Counter(a["v"] for a in rec).items(), reverse=True)))
print("\nInstalaciones nuevas por semana:")
sem = Counter((d - dt.timedelta(days=d.weekday())) for d in primero.values())
for s in sorted(sem)[-8:]: print(f"  semana del {s:%d/%m/%Y}: {sem[s]}")
print("\nActivas por día (últimos 14):")
for k in range(13, -1, -1):
    d = hoy - dt.timedelta(days=k); print(f"  {d:%d/%m}: {len(dias.get(d, ()))}")
'
