// Medición compartida por la pantalla del ordenador (/medir) y la del móvil (/movil).
// El estado (pausa, mejor, gráfica y contador) lo lleva el núcleo, así las dos pantallas ven lo
// mismo y Parar / Reiniciar en una vale para la otra. Sonido y voz son de cada aparato.
(function () {
  'use strict';
  var VENTANA = 60000;
  var M = {
    AVISOS: {
      sin_enlace: {
        t: 'Sin enlace con la otra antena',
        d: 'Esta antena responde, pero no recibe a la otra. Comprueba que la otra antena esté encendida ' +
           '(enchufada a su alimentador) y apuntando más o menos hacia aquí.',
        v: 'sin enlace'
      },
      sin_respuesta: {
        t: 'La antena no responde',
        d: 'Comprueba que siga encendida y que el cable esté bien conectado.',
        v: 'la antena no responde'
      }
    },
    hist: [],          // [{t: ms del reloj local, v: dBm o null}]
    mejor: null,
    pausado: false,
    comprobaciones: 0,
    color: function (v) { return v >= -63 ? '#30d158' : v >= -68 ? '#9ae600' : v >= -72 ? '#ffd60a' : '#ff453a'; },
    label: function (v) { return v >= -63 ? 'EXCELENTE' : v >= -68 ? 'BUENA' : v >= -72 ? 'JUSTA' : 'FLOJA'; }
  };
  var ultimaEdad = null, ultimoLargo = 0;

  // aplicar recoge el estado del núcleo; devuelve true si ha llegado una lectura nueva.
  M.aplicar = function (d) {
    M.pausado = !!d.pausado;
    M.mejor = d.mejor == null ? null : d.mejor;
    M.comprobaciones = d.comprobaciones || 0;
    if (M.pausado) return false;            // en pausa la gráfica se queda quieta
    var h = d.historial || [], now = Date.now();
    M.hist = h.map(function (p) { return { t: now - p.a, v: p.v }; });
    var edad = h.length ? h[h.length - 1].a : null;
    var nueva = edad !== null && (ultimaEdad === null || edad < ultimaEdad || h.length > ultimoLargo);
    ultimaEdad = edad; ultimoLargo = h.length;
    return nueva;
  };

  M.buscandoHTML = '<div class=buscando><div class=radar><i></i><i></i><i></i><b></b></div>' +
    '<div class=bt>Buscando a la otra antena…</div><div class=bn></div></div>';
  M.textoComprobacion = function () {
    return M.comprobaciones ? 'Comprobación n.º ' + M.comprobaciones + ' · una cada segundo' : 'Comprobando…';
  };

  function enviar(url) { return fetch(url, { method: 'POST' }).catch(function () {}); }
  M.pausar = function (p) { M.pausado = p; return enviar('/medicion/pausa?pausado=' + (p ? 1 : 0)); };
  M.reiniciar = function () { M.hist = []; M.mejor = null; M.comprobaciones = 0; ultimaEdad = null; ultimoLargo = 0;
    return enviar('/medicion/reiniciar'); };

  // dibujar pinta los últimos 60 s: línea de colores, mejor en discontinua y puntos rojos sin señal.
  M.dibujar = function (c, grosor) {
    if (!c) return;
    var r = window.devicePixelRatio || 1, W = c.clientWidth, H = c.clientHeight;
    if (!W || !H) return;
    if (c.width !== W * r || c.height !== H * r) { c.width = W * r; c.height = H * r; }
    var g = c.getContext('2d'); g.setTransform(r, 0, 0, r, 0, 0); g.clearRect(0, 0, W, H);
    var hist = M.hist, best = M.mejor;
    var vals = hist.filter(function (p) { return p.v != null; }).map(function (p) { return p.v; });
    var lo = -85, hi = -50;
    if (vals.length) { lo = Math.min(lo, Math.min.apply(null, vals) - 3); hi = Math.max(hi, Math.max.apply(null, vals) + 3); }
    var now = M.pausado && hist.length ? hist[hist.length - 1].t + 500 : Date.now();
    var X = function (t) { return W - (now - t) / VENTANA * W; };
    var Y = function (v) { return H - 6 - (v - lo) / (hi - lo) * (H - 12); };
    g.strokeStyle = 'rgba(255,255,255,.07)'; g.lineWidth = 1;
    for (var k = 1; k < 6; k++) { var x = W * k / 6; g.beginPath(); g.moveTo(x, 0); g.lineTo(x, H); g.stroke(); }
    if (best !== null) {
      g.setLineDash([5, 5]); g.strokeStyle = 'rgba(255,255,255,.4)';
      g.beginPath(); g.moveTo(0, Y(best)); g.lineTo(W, Y(best)); g.stroke(); g.setLineDash([]);
      g.fillStyle = 'rgba(255,255,255,.6)'; g.font = '12px system-ui'; g.fillText('mejor ' + best, 6, Math.max(13, Y(best) - 4));
    }
    g.lineWidth = grosor || 2.5; g.lineJoin = 'round';
    var prev = null;
    hist.forEach(function (p) {
      if (p.v == null) { prev = null; return; }
      var x = X(p.t), y = Y(p.v);
      if (prev) { g.strokeStyle = M.color(p.v); g.beginPath(); g.moveTo(prev[0], prev[1]); g.lineTo(x, y); g.stroke(); }
      prev = [x, y];
    });
    var sinSen = false; g.fillStyle = '#ff453a';
    hist.forEach(function (p) { if (p.v != null) return; sinSen = true; g.beginPath(); g.arc(X(p.t), H - 10, 3.5, 0, 7); g.fill(); });
    var ult = hist.length ? hist[hist.length - 1] : null;
    if (sinSen && ult && ult.v == null) { g.fillStyle = 'rgba(255,69,58,.85)'; g.font = '600 12px system-ui'; g.fillText('sin señal', 8, H - 20); }
    var u = null;
    for (var i = hist.length - 1; i >= 0; i--) { if (hist[i].v != null) { u = hist[i]; break; } }
    if (u && now - u.t < 3000) { g.fillStyle = M.color(u.v); g.beginPath(); g.arc(X(u.t), Y(u.v), 4.5, 0, 7); g.fill(); }
  };

  // latir reinicia una animación CSS (punto de estado o cifra) cada vez que llega una lectura.
  M.latir = function (el, clase) { if (!el) return; el.classList.remove(clase); void el.offsetWidth; el.classList.add(clase); };

  window.Medicion = M;
})();
