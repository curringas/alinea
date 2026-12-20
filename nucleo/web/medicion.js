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
      },
      // Hay enlace (lo dice la antena o se ven las dos puntas), pero la cifra que da no sirve.
      lectura_no_valida: {
        t: 'Enlace activo · lectura no válida',
        d: 'Las dos antenas están enlazadas, pero esta no da una cifra fiable ahora mismo. Sigue moviendo ' +
           'despacio: en cuanto dé una lectura buena, vuelve la cifra.',
        v: 'enlace activo, lectura no válida',
        b: 'Leyendo la señal…'
      },
      // La que mide no responde y la otra punta sí: al mover la antena se ha cortado el enlace.
      enlace_cortado: {
        t: 'Se ha cortado el enlace',
        d: 'La antena del otro lado ya no responde: al mover esta, se ha perdido el enlace. Vuelve ' +
           'despacio hacia donde tenías la mejor señal hasta que vuelva la cifra.',
        v: 'se ha cortado el enlace. Vuelve atrás despacio'
      }
    },
    hist: [],          // [{t: ms del reloj local, v: dBm o null}]
    mejor: null,
    pausado: false,
    comprobaciones: 0,
    // Colores de relleno de cada zona (sobre ellos el texto va siempre en negro).
    color: function (v) { return v >= -63 ? '#00a650' : v >= -68 ? '#8fd14f' : v >= -72 ? '#ffb400' : '#ff4b3e'; },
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
  // Texto grande mientras no hay cifra, según el aviso.
  M.textoBuscando = function (aviso) {
    return (M.AVISOS[aviso] && M.AVISOS[aviso].b) || 'Buscando a la otra antena…';
  };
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
    g.strokeStyle = 'rgba(13,13,13,.1)'; g.lineWidth = 1;
    for (var k = 1; k < 6; k++) { var x = W * k / 6; g.beginPath(); g.moveTo(x, 0); g.lineTo(x, H); g.stroke(); }
    if (best !== null) {
      g.setLineDash([6, 5]); g.strokeStyle = '#d0003c'; g.lineWidth = 2;
      g.beginPath(); g.moveTo(0, Y(best)); g.lineTo(W, Y(best)); g.stroke(); g.setLineDash([]);
      g.fillStyle = '#d0003c'; g.font = '700 13px Barlow, system-ui'; g.fillText('mejor ' + best, 6, Math.max(14, Y(best) - 5));
    }
    g.lineWidth = grosor || 2.5; g.lineJoin = 'round';
    var prev = null;
    hist.forEach(function (p) {
      if (p.v == null) { prev = null; return; }
      var x = X(p.t), y = Y(p.v);
      if (prev) { g.strokeStyle = '#0d0d0d'; g.beginPath(); g.moveTo(prev[0], prev[1]); g.lineTo(x, y); g.stroke(); }
      prev = [x, y];
    });
    var sinSen = false; g.fillStyle = '#d0003c';
    hist.forEach(function (p) { if (p.v != null) return; sinSen = true; g.beginPath(); g.arc(X(p.t), H - 10, 3.5, 0, 7); g.fill(); });
    var ult = hist.length ? hist[hist.length - 1] : null;
    if (sinSen && ult && ult.v == null) { g.fillStyle = '#d0003c'; g.font = '700 13px Barlow, system-ui'; g.fillText('sin señal', 8, H - 20); }
    var u = null;
    for (var i = hist.length - 1; i >= 0; i--) { if (hist[i].v != null) { u = hist[i]; break; } }
    if (u && now - u.t < 3000) { g.fillStyle = M.color(u.v); g.strokeStyle = '#0d0d0d'; g.lineWidth = 2; g.beginPath(); g.arc(X(u.t), Y(u.v), 6, 0, 7); g.fill(); g.stroke(); }
  };

  // seguir compara cada lectura con el mejor valor y devuelve lo que conviene avisar por sonido:
  //  - nuevoMejor: se ha superado el mejor (no al empezar ni tras borrarlo).
  //  - alejado: la señal ha caído 3 dB o más por debajo del mejor (una vez por cada caída).
  //  - estable: lleva 20 s a 1 dB o menos del mejor: se puede apretar el soporte (una vez).
  // Así el oído sabe si va bien o mal respecto a su propio máximo, no solo en valor absoluto.
  var seg = { prev: null, ultAviso: 0, lejos: false, cercaDesde: 0, avisadoFin: false };
  M.seguir = function (v) {
    var ev = {}, b = M.mejor, now = Date.now();
    if (b == null || v == null) { seg.prev = b; seg.cercaDesde = 0; if (b == null) { seg.lejos = false; seg.avisadoFin = false; } return ev; }
    if (seg.prev != null && b > seg.prev && now - seg.ultAviso > 1500) { ev.nuevoMejor = b; seg.ultAviso = now; seg.avisadoFin = false; }
    if (seg.prev != null && b > seg.prev) seg.avisadoFin = false;
    seg.prev = b;
    if (v <= b - 3) { if (!seg.lejos) { seg.lejos = true; ev.alejado = true; } }
    else if (v >= b - 1) seg.lejos = false;
    if (v >= b - 1) {
      if (!seg.cercaDesde) seg.cercaDesde = now;
      if (!seg.avisadoFin && now - seg.cercaDesde >= 20000) { seg.avisadoFin = true; ev.estable = true; }
    } else seg.cercaDesde = 0;
    return ev;
  };
  M.TEXTO_ESTABLE = 'Llevas un rato en tu mejor señal. Si ya has girado a los dos lados, aprieta el soporte.';
  M.VOZ_ESTABLE = 'Estable en tu mejor señal. Si ya has girado a los dos lados, puedes apretar el soporte.';

  // notas toca una secuencia corta de tonos (avisos distintos de los pitidos de la señal).
  M.notas = function (ac, frecs, dur) {
    if (!ac) return;
    frecs.forEach(function (f, i) {
      var t = ac.currentTime + i * (dur + 0.03), o = ac.createOscillator(), g = ac.createGain();
      o.type = 'triangle'; o.frequency.value = f; o.connect(g); g.connect(ac.destination);
      g.gain.setValueAtTime(0.001, t); g.gain.exponentialRampToValueAtTime(0.28, t + 0.015);
      g.gain.exponentialRampToValueAtTime(0.001, t + dur); o.start(t); o.stop(t + dur + 0.02);
    });
  };
  M.SUBE = [784, 1046, 1318];   // nuevo mejor / reanudar
  M.BAJA = [660, 440];          // te alejas del mejor / pausa
  M.FIN = [1046, 1318, 1568, 2093];
  // Aviso grave (sin enlace, sin conexión): 440 Hz en onda triangular. Más grave que los pitidos,
  // pero que se oiga en el altavoz de un móvil o de un portátil (por debajo de ~400 Hz casi no suenan).
  M.GRAVE = 440;
  M.PRUEBA = [880, 1175];       // prueba de sonido al empezar y al activar el sonido

  // confirmarDoble: la primera pulsación pide confirmación en el propio botón; la segunda, en
  // menos de 4 s, ejecuta. Sirve con una mano y no depende de ventanas del sistema.
  M.confirmarDoble = function (btn, pregunta, accion) {
    if (btn.dataset.confirmar) {
      clearTimeout(+btn.dataset.confirmar); delete btn.dataset.confirmar;
      btn.innerHTML = btn.dataset.texto; btn.classList.remove('confirmar'); accion(); return;
    }
    btn.dataset.texto = btn.innerHTML; btn.innerHTML = M.ico('aviso') + '<span>' + pregunta + '</span>'; btn.classList.add('confirmar');
    btn.dataset.confirmar = String(setTimeout(function () {
      delete btn.dataset.confirmar; btn.innerHTML = btn.dataset.texto; btn.classList.remove('confirmar');
    }, 4000));
  };

  // latir reinicia una animación CSS (punto de estado o cifra) cada vez que llega una lectura.
  M.latir = function (el, clase) { if (!el) return; el.classList.remove(clase); void el.offsetWidth; el.classList.add(clase); };

  // Escala de calidad: barra con las cuatro zonas, marca de la señal actual y del mejor.
  // Le dice al novato qué significa la cifra y hacia dónde mejora (más cerca de 0 = mejor).
  var MIN = -90, MAX = -50, ZONAS = [
    { hasta: -72, t: 'Floja', c: '#ff4b3e' }, { hasta: -68, t: 'Justa', c: '#ffb400' },
    { hasta: -63, t: 'Buena', c: '#8fd14f' }, { hasta: MAX, t: 'Excelente', c: '#00a650' }];
  // Las cuatro zonas se dibujan del mismo ancho (es una escala de calidad, no de dB) y la marca
  // se coloca de forma proporcional dentro de su zona.
  function pct(v) {
    var ant = MIN;
    for (var i = 0; i < ZONAS.length; i++) {
      var z = ZONAS[i];
      if (v < z.hasta || i === ZONAS.length - 1) {
        var f = Math.max(0, Math.min(1, (v - ant) / (z.hasta - ant)));
        return (i + f) * 100 / ZONAS.length;
      }
      ant = z.hasta;
    }
    return 100;
  }
  // Los estilos de la escala, la gráfica y los avisos están en /estilo.css.

  // ico devuelve un icono del juego de /iconos.svg (un solo trazo, del color del texto).
  M.ico = function (n) { return '<svg class=ico aria-hidden=true><use href="/iconos.svg#' + n + '"/></svg>'; };
  // boton pone icono y texto a un botón sin repetir el cambio al lector de pantalla.
  M.boton = function (b, ico, texto) { var h = M.ico(ico) + '<span>' + texto + '</span>'; if (b.innerHTML !== h) b.innerHTML = h; };
  // calidad pinta la chapa de calidad (Floja, Justa, Buena, Excelente) con el color de su zona.
  M.calidad = function (el, v) {
    if (v == null) { el.textContent = ''; el.className = ''; el.style.background = ''; return; }
    if (el.textContent !== M.label(v)) el.textContent = M.label(v);
    el.className = 'chip'; el.style.background = M.color(v);
  };
  // alerta pinta un aviso en rojo en el sitio de la chapa (sin enlace, sin ordenador…).
  M.alerta = function (el, texto) { if (el.textContent !== texto) el.textContent = texto; el.className = 'alerta'; el.style.background = ''; };
  // num escribe la cifra con el signo menos tipográfico.
  M.num = function (v) { return v == null ? '--' : String(v).replace('-', '\u2212'); };
  // enMejor: la lectura está en el mejor valor (a 1 dB o menos): el bloque de la cifra se viste de flúor.
  M.enMejor = function (v) { return v != null && M.mejor != null && v >= M.mejor - 1; };

  M.escalaHTML = function () {
    var h = '<div class=escala><div class=barra2>', ant = MIN, n = '';
    ZONAS.forEach(function (z, i) {
      var w = 100 / ZONAS.length; ant = z.hasta;
      h += '<div class=zona data-i=' + i + ' style="flex:' + w + ' 1 0;--zona:' + z.c + '"></div>';
      n += '<span style="width:' + w + '%">' + z.t + '</span>';
    });
    return h + '<div class=mejor style="display:none"></div><div class=marca2 style="display:none"></div></div>' +
      '<div class=nombres>' + n + '</div><div class=pista><span>‹ peor</span>' +
      '<span class=leyenda><i></i>tu mejor</span><span>más cerca de 0 = mejor ›</span></div></div>';
  };
  M.pintarEscala = function (el, v, mejor) {
    if (!el) return;
    var mk = el.querySelector('.marca2'), mj = el.querySelector('.mejor');
    if (v == null) { mk.style.display = 'none'; } else { mk.style.display = ''; mk.style.left = pct(v) + '%'; }
    if (mejor == null) { mj.style.display = 'none'; } else { mj.style.display = ''; mj.style.left = pct(mejor) + '%'; }
    var zi = -1; if (v != null) { for (var i = 0; i < ZONAS.length; i++) { if (v < ZONAS[i].hasta || i === ZONAS.length - 1) { zi = i; break; } } }
    el.querySelectorAll('.zona').forEach(function (z) { z.classList.toggle('on', +z.dataset.i === zi); });
  };

  window.Medicion = M;
})();
