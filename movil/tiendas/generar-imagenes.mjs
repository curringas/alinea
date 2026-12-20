// Genera las imágenes de las tiendas en movil/tiendas/imagenes/:
//   icono-1024.png (App Store y Xcode), icono-512.png (Google Play), grafico-play-1024x500.png,
//   capturas de iPhone 6,9" (1290×2796) y de Android (1080×2160), con un rótulo arriba.
// Las pantallas son las de la app de verdad (el núcleo con --movil) con datos de ejemplo
// (antenas y señal simuladas, IPs de fábrica): nada de una red real.
//
// Uso: cd movil/tiendas && npm i playwright@1.57.0 && npx playwright install chromium-headless-shell
//      node generar-imagenes.mjs           (compila y arranca el núcleo en el puerto 8131)
import { chromium } from 'playwright';
import { spawn, execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, copyFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const AQUI = dirname(fileURLToPath(import.meta.url));
const RAIZ = join(AQUI, '..', '..');
const SALIDA = join(AQUI, 'imagenes');
const PUERTO = 8131;
const BASE = `http://127.0.0.1:${PUERTO}`;

// ---- núcleo en modo móvil, sin descargas
const tmp = mkdtempSync(join(tmpdir(), 'alinea-tiendas-'));
const bin = join(tmp, 'alinea');
const VERSION = readFileSync(join(RAIZ, 'VERSION'), 'utf8').trim();
execFileSync('go', ['build', '-ldflags', '-X main.Version=' + VERSION, '-o', bin, './cmd/alinea'], { cwd: join(RAIZ, 'nucleo'), stdio: 'inherit' });
const nucleo = spawn(bin, ['--movil', '--puerto', String(PUERTO), '--catalogo-url', '', '--actualizacion-url', '',
  '--datos', join(tmp, 'datos'), '--ventana=false'], { stdio: 'ignore' });
for (let i = 0; i < 50; i++) {
  try { if ((await fetch(BASE + '/version')).ok) break; } catch { }
  await new Promise(r => setTimeout(r, 200));
}

// ---- datos simulados
const analisis = {
  links: [{
    firmware: 'airos', active: true, signal: -61, measure_ip: '192.168.1.21', unknown: false,
    antennas: [
      { ip: '192.168.1.20', firmware: 'airos', name: 'Ubiquiti airOS / airMAX', verified: true, online: true, mode: 'ap', measures: false, signal: null, role: '' },
      { ip: '192.168.1.21', firmware: 'airos', name: 'Ubiquiti airOS / airMAX', verified: true, online: true, mode: 'sta', measures: true, signal: -61, role: '' },
    ],
  }],
  singles: [],
};
// Señal subiendo poco a poco hasta un mejor de -56 (como al girar la antena).
function historial(fin) {
  const h = [];
  for (let i = 0; i < 55; i++) {
    const t = i / 54;
    const v = Math.round(-74 + 18 * Math.sin(t * Math.PI / 2) + (i % 4 === 1 ? -1 : 0) + (i % 7 === 3 ? 1 : 0));
    h.push({ a: (55 - i) * 1000, v: Math.min(v, -56) });
  }
  h[h.length - 1].v = fin;
  return h;
}
let senal = { dbm: -58, mejor: -56 };

async function preparar(page) {
  await page.route('**/analyze', r => r.fulfill({ json: analisis }));
  await page.route('**/connect', r => r.fulfill({ json: { ok: true } }));
  await page.route('**/informe/auto', r => r.fulfill({ json: { disponible: false } }));
  await page.route('**/signal*', r => r.fulfill({ json: {
    dbm: senal.dbm, edad_ms: 300, movil: true, pausado: false, mejor: senal.mejor, comprobaciones: 0,
    historial: historial(senal.dbm) } }));
}

async function pantallas(dispositivo) {
  const navegador = await chromium.launch(lanzar());
  const ctx = await navegador.newContext({ viewport: dispositivo.vista, deviceScaleFactor: dispositivo.escala,
    isMobile: true, hasTouch: true, userAgent: dispositivo.ua });
  const page = await ctx.newPage();
  await preparar(page);
  const fotos = {};
  const foto = async (n) => { await page.waitForTimeout(700); fotos[n] = await page.screenshot(); };

  await page.goto(BASE + '/');
  await page.waitForSelector('.diag');
  await foto('enlace');

  senal = { dbm: -58, mejor: -56 };
  await page.goto(BASE + '/movil');
  await foto('antes');
  await page.click('.empezar');
  await page.waitForTimeout(1500);
  await foto('medidor');

  senal = { dbm: -56, mejor: -56 };
  await page.waitForTimeout(1500);
  await foto('mejor');

  await page.goto(BASE + '/');
  await page.waitForSelector('.diag');
  await page.evaluate(() => { showManual(''); showHelp(); });
  await foto('marcas');
  await navegador.close();
  return fotos;
}

// Rótulo arriba y la pantalla debajo, con el aspecto de la app (flúor y tinta).
const ROTULOS = [
  ['medidor', 'Alinea tu antena', 'guiándote por el sonido'],
  ['enlace', 'Encuentra tus antenas', 'y comprueba el enlace'],
  ['mejor', 'Te avisa al llegar', 'a tu mejor señal'],
  ['antes', 'Pita más rápido', 'cuanto mejor apuntas'],
  ['marcas', 'Reconoce la marca', 'y prueba la clave de fábrica'],
];

// ALINEA_CHROMIUM: ruta a un Chromium ya instalado, si no se quiere descargar el de Playwright.
function lanzar() {
  return process.env.ALINEA_CHROMIUM ? { executablePath: process.env.ALINEA_CHROMIUM } : {};
}

async function componer(fotos, ancho, alto, prefijo) {
  const navegador = await chromium.launch(lanzar());
  const page = await navegador.newPage({ viewport: { width: ancho, height: alto }, deviceScaleFactor: 1 });
  const fuente = (f) => 'data:font/woff2;base64,' + readFileSync(join(RAIZ, 'nucleo/web/fuentes', f)).toString('base64');
  let n = 1;
  for (const [clave, l1, l2] of ROTULOS) {
    const img = 'data:image/png;base64,' + fotos[clave].toString('base64');
    const u = ancho / 100; // unidad relativa al ancho
    await page.setContent(`<!doctype html><style>
      @font-face{font-family:R;src:url(${fuente('barlow-condensed-800-latin.woff2')})}
      html,body{margin:0;width:${ancho}px;height:${alto}px;background:#d7f500;overflow:hidden}
      body{display:flex;flex-direction:column}
      .t{padding:${5 * u}px ${6 * u}px ${4.5 * u}px;font:800 ${8.6 * u}px/1.02 R,sans-serif;
         text-transform:uppercase;letter-spacing:.01em;color:#0d0d0d}
      .t span{display:block;font-size:${6.6 * u}px;margin-top:${1.2 * u}px}
      .m{flex:1;margin:0 ${9 * u}px ${-6 * u}px;border:${1.6 * u}px solid #0d0d0d;
         border-radius:${6 * u}px ${6 * u}px 0 0;overflow:hidden;background:#f4f6f2}
      .m img{width:100%;display:block}
    </style><div class=t>${l1}<span>${l2}</span></div><div class=m><img src="${img}"></div>`);
    await page.waitForTimeout(300);
    await page.screenshot({ path: join(SALIDA, `${prefijo}-${n}-${clave}.png`) });
    n++;
  }
  await navegador.close();
}

async function graficos() {
  const navegador = await chromium.launch(lanzar());
  const svg = readFileSync(join(AQUI, 'icono-tienda.svg'), 'utf8');
  const page = await navegador.newPage();
  for (const t of [1024, 512]) {
    await page.setViewportSize({ width: t, height: t });
    await page.setContent(`<style>html,body{margin:0}svg{display:block;width:${t}px;height:${t}px}</style>${svg}`);
    await page.screenshot({ path: join(SALIDA, `icono-${t}.png`) });
  }
  const fuente = (f) => 'data:font/woff2;base64,' + readFileSync(join(RAIZ, 'nucleo/web/fuentes', f)).toString('base64');
  await page.setViewportSize({ width: 1024, height: 500 });
  await page.setContent(`<!doctype html><style>
    @font-face{font-family:R;src:url(${fuente('barlow-condensed-800-latin.woff2')})}
    @font-face{font-family:B;src:url(${fuente('barlow-700-latin.woff2')})}
    html,body{margin:0;width:1024px;height:500px;background:#d7f500;overflow:hidden;color:#0d0d0d}
    .i{position:absolute;left:70px;top:80px;width:340px;height:340px}
    .i svg{width:100%;height:100%}
    .t{position:absolute;left:450px;right:50px;top:118px}
    h1{margin:0;font:800 132px/0.9 R,sans-serif;text-transform:uppercase;letter-spacing:.02em}
    p{margin:22px 0 0;font:700 38px/1.15 B,sans-serif}
    .r{position:absolute;left:0;right:0;bottom:0;height:22px;background:repeating-linear-gradient(90deg,#c8ccd0 0 40px,#0d0d0d 40px 44px)}
  </style><div class=i>${svg.replace('<rect width="1024" height="1024" fill="#d7f500"/>', '')}</div>
  <div class=t><h1>Alinea</h1><p>Alinea tu enlace inalámbrico guiándote por el sonido</p></div><div class=r></div>`);
  await page.screenshot({ path: join(SALIDA, 'grafico-play-1024x500.png') });
  await navegador.close();
}

try {
  await graficos();
  const iphone = { vista: { width: 430, height: 932 }, escala: 3,
    ua: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148' };
  const android = { vista: { width: 360, height: 720 }, escala: 3,
    ua: 'Mozilla/5.0 (Linux; Android 15; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36' };
  await componer(await pantallas(iphone), 1290, 2796, 'iphone');
  await componer(await pantallas(android), 1080, 2160, 'android');
  // Icono de la app de iPhone (Xcode) = el de la tienda.
  copyFileSync(join(SALIDA, 'icono-1024.png'), join(RAIZ, 'movil/ios/Alinea/Assets.xcassets/AppIcon.appiconset/icono-1024.png'));
  console.log('Imágenes en', SALIDA);
} finally {
  nucleo.kill();
}
