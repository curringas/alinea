<?php
// Informe mensual de uso de Alinea, por correo al autor (el mismo destino que los informes).
// Lo lanza el cron el día 1 de cada mes con el mes anterior:
//     php informe-mensual.php                 → mes anterior, por correo
//     php informe-mensual.php 2026-12         → ese mes, por correo
//     php informe-mensual.php 2026-12 --ver   → ese mes, solo en pantalla (pruebas)
// Fuentes (todas en private/, sin IPs): uso/ (aviso de uso diario), descargas/ (contar-descargas.php)
// e informes/ (informes recibidos). Más el total de descargas de las Releases de GitHub.
declare(strict_types=1);

require dirname(__DIR__, 2) . '/web/api/comun.php';   // enviar_correo(), carpeta(), config()

$args = array_slice($argv, 1);
$ver = in_array('--ver', $args, true);
$mes = null;
foreach ($args as $a) { if (preg_match('/^\d{4}-\d{2}$/', $a)) { $mes = $a; } }
if ($mes === null) { $mes = date('Y-m', strtotime('first day of last month')); }
$mesAnt = date('Y-m', strtotime("$mes-01 -1 month"));
$nombresMes = ['01'=>'enero','02'=>'febrero','03'=>'marzo','04'=>'abril','05'=>'mayo','06'=>'junio',
               '07'=>'julio','08'=>'agosto','09'=>'septiembre','10'=>'octubre','11'=>'noviembre','12'=>'diciembre'];
$titulo = $nombresMes[substr($mes, 5, 2)] . ' de ' . substr($mes, 0, 4);
$privado = dirname(__DIR__);

// ---------------------------------------------------------------- uso (aviso diario)
$avisos = [];
foreach (glob("$privado/uso/*.jsonl") ?: [] as $f) {
    foreach (file($f, FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES) ?: [] as $l) {
        $a = json_decode($l, true);
        if (is_array($a) && isset($a['d'], $a['i'])) { $avisos[] = $a; }
    }
}
$primero = [];   // instalación → primer día visto
foreach ($avisos as $a) { if (!isset($primero[$a['i']]) || $a['d'] < $primero[$a['i']]) { $primero[$a['i']] = $a['d']; } }
function usoDelMes(array $avisos, array $primero, string $mes): array {
    $activas = []; $ultimo = []; $dias = [];
    foreach ($avisos as $a) {
        if (substr($a['d'], 0, 7) !== $mes) { continue; }
        $activas[$a['i']] = true;
        $dias[$a['d']][$a['i']] = true;
        if (!isset($ultimo[$a['i']]) || $a['d'] >= $ultimo[$a['i']]['d']) { $ultimo[$a['i']] = $a; }
    }
    $nuevas = 0;
    foreach ($primero as $i => $d) { if (substr($d, 0, 7) === $mes) { $nuevas++; } }
    $sistemas = []; $versiones = [];
    foreach ($ultimo as $a) {
        $sistemas[$a['s']] = ($sistemas[$a['s']] ?? 0) + 1;
        $versiones[$a['v']] = ($versiones[$a['v']] ?? 0) + 1;
    }
    $maxDia = 0;
    foreach ($dias as $ids) { $maxDia = max($maxDia, count($ids)); }
    krsort($versiones, SORT_NATURAL);
    return ['activas' => count($activas), 'nuevas' => $nuevas, 'sistemas' => $sistemas,
            'versiones' => $versiones, 'max_dia' => $maxDia];
}
$u = usoDelMes($avisos, $primero, $mes);
$uAnt = usoDelMes($avisos, $primero, $mesAnt);

// ---------------------------------------------------------------- descargas
function descargasDelMes(string $privado, string $mes): array {
    $f = "$privado/descargas/$mes.json";
    $t = [];
    $dias = is_file($f) ? (json_decode((string)file_get_contents($f), true) ?: []) : [];
    foreach ($dias as $c) { foreach ($c as $k => $n) { $t[$k] = ($t[$k] ?? 0) + $n; } }
    return ['total' => $t, 'dias' => count($dias)];
}
$dl = descargasDelMes($privado, $mes);
$dlAnt = descargasDelMes($privado, $mesAnt);
// Equipos distintos que descargaron en el mes (huellas de contar-descargas.php)
function equiposDelMes(string $privado, string $mes): ?array {
    $f = "$privado/descargas/equipos-$mes.json";
    if (!is_file($f)) { return null; }
    $e = json_decode((string)file_get_contents($f), true) ?: [];
    $w = $e['windows'] ?? []; $m = $e['mac'] ?? []; $a = $e['android'] ?? [];
    return ['web' => count($w + $m + $a), 'windows' => count($w), 'mac' => count($m), 'android' => count($a),
            'actualizacion' => count($e['actualizacion'] ?? []), 'analisis' => count($e['analisis'] ?? [])];
}
$eq = equiposDelMes($privado, $mes);
$web = fn(array $t): int => ($t['windows_instalador'] ?? 0) + ($t['windows_portable'] ?? 0) + ($t['mac'] ?? 0) + ($t['android'] ?? 0);
$act = fn(array $t): int => ($t['actualizacion_windows'] ?? 0) + ($t['actualizacion_mac'] ?? 0);

// ---------------------------------------------------------------- informes recibidos
$inf = ['total' => 0, 'tipo' => [], 'motivo' => [], 'marca' => [], 'version' => []];
foreach (glob("$privado/informes/*.json") ?: [] as $f) {
    if (substr(basename($f), 0, 6) !== str_replace('-', '', $mes)) { continue; }   // AAAAMMDD-…
    $r = json_decode((string)file_get_contents($f), true);
    if (!is_array($r)) { continue; }
    $inf['total']++;
    $tipo = ($r['origen'] ?? '') === 'web' ? 'formulario de la web' : ($r['tipo'] ?? 'error');
    $inf['tipo'][$tipo] = ($inf['tipo'][$tipo] ?? 0) + 1;
    if (($r['tipo'] ?? '') === 'automatico') {
        $m = trim(preg_replace('/^Automático:\s*/u', '', (string)($r['comentario'] ?? '')));
        $inf['motivo'][$m] = ($inf['motivo'][$m] ?? 0) + 1;
    }
    $marca = (string)($r['marca'] ?? '') ?: '(sin marca)';
    $inf['marca'][$marca] = ($inf['marca'][$marca] ?? 0) + 1;
    $v = (string)($r['datos']['version'] ?? '');
    if ($v !== '') { $inf['version'][$v] = ($inf['version'][$v] ?? 0) + 1; }
}
arsort($inf['motivo']); arsort($inf['marca']);

// ---------------------------------------------------------------- GitHub (acumulado)
$gh = null;
$ctx = stream_context_create(['http' => ['timeout' => 15, 'header' => "User-Agent: Alinea-informe\r\n"]]);
$json = @file_get_contents('https://api.github.com/repos/curringas/alinea/releases?per_page=100', false, $ctx);
if ($json !== false && is_array($rels = json_decode($json, true))) {
    $gh = 0;
    foreach ($rels as $r) { foreach ($r['assets'] ?? [] as $as) { $gh += (int)($as['download_count'] ?? 0); } }
}

// ---------------------------------------------------------------- texto
function dif(int $a, int $b): string { return $b === 0 ? '' : sprintf(' (%s%d respecto al mes anterior)', $a >= $b ? '+' : '', $a - $b); }
function lista(array $m, string $vacio = '—'): string {
    if (!$m) { return "  $vacio\n"; }
    $s = '';
    foreach ($m as $k => $n) { $s .= "  · $k: $n\n"; }
    return $s;
}
$v = trim((string)@file_get_contents(dirname($privado) . '/web/descargas/version.json'));
$publicada = json_decode($v, true)['version'] ?? '?';

$t  = "Alinea · uso de $titulo\n" . str_repeat('=', 40) . "\n\n";
$t .= "EQUIPOS QUE USAN LA APP (cada instalación tiene su número al azar; desde la versión 0.2.12)\n";
$t .= "  Equipos distintos que la usaron en el mes: {$u['activas']}" . dif($u['activas'], $uAnt['activas']) . "\n";
$t .= "  De ellos, nuevos este mes: {$u['nuevas']}" . dif($u['nuevas'], $uAnt['nuevas']) . "\n";
$t .= "  Equipos distintos en los últimos 12 meses (los avisos se borran a los 12 meses): " . count($primero) . "\n";
$t .= "  Máximo en un día: {$u['max_dia']}\n";
$t .= "  Por sistema:\n" . lista($u['sistemas']);
$t .= "  Por versión (la última de cada instalación; publicada: $publicada):\n" . lista($u['versiones']);
if ($eq !== null) {
    $t .= "\nEQUIPOS DISTINTOS QUE DESCARGARON EN EL MES (por IP; aproximado: un móvil cambia de IP, una oficina comparte una)\n";
    $t .= "  Desde la web: {$eq['web']} (Windows {$eq['windows']}, Mac {$eq['mac']}, Android {$eq['android']})\n";
    $t .= "  Se actualizaron con un clic desde la app: {$eq['actualizacion']}\n";
    $t .= "  Analizadores automáticos descartados: {$eq['analisis']}\n";
}
$t .= "\nDESCARGAS DESDE LA WEB (un equipo cuenta una vez por archivo y día; sin rastreadores)\n";
$t .= "  Total: " . $web($dl['total']) . dif($web($dl['total']), $web($dlAnt['total'])) . "\n";
$t .= "  · Windows, instalador: " . ($dl['total']['windows_instalador'] ?? 0) . "\n";
$t .= "  · Windows, portable: " . ($dl['total']['windows_portable'] ?? 0) . "\n";
$t .= "  · Mac: " . ($dl['total']['mac'] ?? 0) . "\n";
$t .= "  · Android (.apk): " . ($dl['total']['android'] ?? 0) . "\n";
$t .= "  Actualizaciones con un clic desde la app: " . $act($dl['total'])
    . ' (Windows ' . ($dl['total']['actualizacion_windows'] ?? 0) . ', Mac ' . ($dl['total']['actualizacion_mac'] ?? 0) . ")\n";
$t .= "  Descartadas por análisis automático (un mismo equipo bajó las tres versiones): " . ($dl['total']['analisis'] ?? 0) . "\n";
$t .= "  Días con datos: {$dl['dias']}" . ($dl['dias'] < (int)date('t', strtotime("$mes-01")) ? ' (el recuento empezó a mitad de mes o falta algún día)' : '') . "\n";
if ($gh !== null) { $t .= "  GitHub Releases, total acumulado: $gh\n"; }
$t .= "\nINFORMES RECIBIDOS\n";
$t .= "  Total: {$inf['total']}\n";
$t .= "  Por tipo:\n" . lista($inf['tipo']);
$t .= "  Automáticos, por motivo:\n" . lista($inf['motivo']);
$t .= "  Por marca:\n" . lista($inf['marca']);
$t .= "\nDetalle: ./scripts/uso.sh en el Mac, y los informes en el correo o en private/informes/.\n";

if ($ver) { echo $t; exit(0); }
$ok = enviar_correo("[Alinea] Uso de $titulo", $t, []);
echo $ok ? "Enviado: uso de $titulo\n" : "No se pudo enviar el correo\n";
// Enviado el resumen de un mes ya terminado, se borran sus huellas de IP y su clave.
if ($ok && $mes < date('Y-m')) {
    @unlink("$privado/descargas/equipos-$mes.json");
    @unlink("$privado/descargas/clave-$mes");
}
exit($ok ? 0 : 1);
