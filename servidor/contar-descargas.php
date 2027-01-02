<?php
// Cuenta las descargas de Alinea a partir del registro de visitas del servidor web y las guarda
// por día en private/descargas/AAAA-MM.json (sin IPs). Lo lanza el cron cada noche:
//     php contar-descargas.php            → el registro de ayer (log/yesterday-access.log)
//     php contar-descargas.php --todo     → todos los registros que guarda el hosting (~2 semanas)
// Cada equipo cuenta una vez por archivo y día (la IP solo se usa en memoria para eso). Se quitan
// rastreadores, herramientas y analizadores de enlaces (un equipo que baja las tres versiones). Las descargas que hace la propia app al actualizarse con un clic
// (agente «Alinea/…»; antes de 0.2.16, «Go-http-client») se cuentan aparte como actualizaciones.
declare(strict_types=1);

$base = dirname(__DIR__, 2);                  // carpeta del sitio: web/, private/, log/
$dirLog = "$base/log";
$dirOut = "$base/private/descargas";
if (!is_dir($dirOut)) { mkdir($dirOut, 0700, true); }

$archivos = ['Alinea-Instalador.exe' => 'windows_instalador', 'Alinea-Windows.zip' => 'windows_portable',
             'Alinea-Mac.zip' => 'mac', 'Alinea-Android.apk' => 'android'];
$robots = '/bot|spider|crawl|slurp|curl|wget|python|httpclient|java\/|libwww|scrapy|headless|preview|'
        . 'facebookexternalhit|whatsapp|telegram|discord|monitor|scan|check|fetch|feed/i';

// Navegadores que ya nadie usa: los ponen los programas automáticos para pasar por personas
// (vistos: «MSIE 7.0» con basura en la dirección, «Chrome/131» dos años después, «iPhone OS 13»
// bajando el instalador de Windows). Chrome saca versión cada 4 semanas: 131 en noviembre de 2024.
function navegadorAntiguo(string $agente, string $dia): bool {
    if (stripos($agente, 'MSIE ') !== false) { return true; }
    if (preg_match('/Chrome\/(\d+)\./', $agente, $m)) {
        $actual = 131 + intdiv(max(0, (int)((strtotime($dia) - strtotime('2024-11-12')) / 86400)), 28);
        if ((int)$m[1] < $actual - 20) { return true; }   // más de año y medio sin actualizar
    }
    return (bool)preg_match('/(iPhone|CPU) OS (\d+)_/', $agente, $m) && (int)$m[2] < 15;
}

$registros = in_array('--todo', $argv, true)
    ? array_merge(glob("$dirLog/*-access.log.gz") ?: [], ["$dirLog/yesterday-access.log"])
    : ["$dirLog/yesterday-access.log"];

$porIp = [];    // día → ip → tipo → true (solo en memoria; no se guarda)
$vistos = [];   // días con alguna descarga en el registro
$cuentas = [];  // día → [clave → n]
$meses = ['Jan'=>'01','Feb'=>'02','Mar'=>'03','Apr'=>'04','May'=>'05','Jun'=>'06','Jul'=>'07',
          'Aug'=>'08','Sep'=>'09','Oct'=>'10','Nov'=>'11','Dec'=>'12'];
$re = '/^(\S+) \S+ \S+ \[(\d{2})\/(\w{3})\/(\d{4}):[^\]]+\] "GET \/descargas\/(Alinea-[A-Za-z]+\.(?:exe|zip|apk))[^"]*" (\d{3}) \S+ "[^"]*" "([^"]*)"/';

foreach ($registros as $f) {
    if (!is_file($f)) { continue; }
    $h = substr($f, -3) === '.gz' ? gzopen($f, 'r') : fopen($f, 'r');
    if (!$h) { continue; }
    while (($l = (substr($f, -3) === '.gz' ? gzgets($h) : fgets($h))) !== false) {
        if (strpos($l, '/descargas/Alinea-') === false || !preg_match($re, $l, $m)) { continue; }
        [, $ip, $d, $mes, $anio, $archivo, $estado, $agente] = $m;
        if (!isset($archivos[$archivo]) || !in_array($estado, ['200', '206'], true) || !isset($meses[$mes])) { continue; }
        $dia = "$anio-{$meses[$mes]}-$d";
        $vistos[$dia] = true;   // aunque todo sea de robots: el día queda a cero, no con lo de antes
        // Dirección con bytes raros tras el nombre (…zip?\x82): un escáner, no una persona.
        if (strpos($l, '/descargas/' . $archivo . '?\\x') !== false) { continue; }
        if (strpos($agente, 'Alinea/') === 0 || stripos($agente, 'Go-http-client') !== false) {
            $tipo = 'actualizacion_' . ($archivo === 'Alinea-Mac.zip' ? 'mac' : 'windows');
        } elseif (preg_match($robots, $agente) || $agente === '' || $agente === '-' || navegadorAntiguo($agente, $dia)) {
            continue;
        } else {
            $tipo = $archivos[$archivo];
        }
        $porIp[$dia][$ip][$tipo] = true;
    }
    substr($f, -3) === '.gz' ? gzclose($h) : fclose($h);
}

// Un mismo equipo que baja tres versiones o más (instalador, portable, Mac, Android) el mismo día no es una
// persona: son analizadores de enlaces que se identifican como un navegador normal. Se cuentan
// aparte como «analisis» y no suman descargas.
foreach ($porIp ?? [] as $dia => $ips) {
    foreach ($ips as $tipos) {
        $web = array_intersect_key($tipos, array_flip(array_values($archivos)));
        if (count($web) >= 3) {
            $cuentas[$dia]['analisis'] = ($cuentas[$dia]['analisis'] ?? 0) + 1;
            $tipos = array_diff_key($tipos, $web);
        }
        foreach ($tipos as $tipo => $_) { $cuentas[$dia][$tipo] = ($cuentas[$dia][$tipo] ?? 0) + 1; }
    }
}

foreach ($vistos as $dia => $_) { $cuentas[$dia] = $cuentas[$dia] ?? []; }

// En el uso diario, solo ayer: el registro de ayer puede traer unas líneas de anteayer (antes de
// medianoche) y no deben sustituir el recuento completo de ese día.
if (!in_array('--todo', $argv, true)) {
    $ayer = date('Y-m-d', strtotime('-1 day'));
    $cuentas = isset($cuentas[$ayer]) ? [$ayer => $cuentas[$ayer]] : [$ayer => []];
}

// Equipos distintos en el mes: una huella irreversible de la IP (HMAC con una clave al azar propia
// de cada mes). informe-mensual.php borra huellas y clave al enviar el resumen del mes.
$huella = function (string $mes, string $ip) use ($dirOut): string {
    static $claves = [];
    if (!isset($claves[$mes])) {
        $f = "$dirOut/clave-$mes";
        if (!is_file($f)) { file_put_contents($f, bin2hex(random_bytes(32)), LOCK_EX); @chmod($f, 0600); }
        $claves[$mes] = (string)file_get_contents($f);
    }
    return substr(hash_hmac('sha256', $ip, $claves[$mes]), 0, 20);
};
$ayer = date('Y-m-d', strtotime('-1 day'));
$equipos = [];   // mes → grupo → huella → 1
foreach ($porIp as $dia => $ips) {
    if (!in_array('--todo', $argv, true) && $dia !== $ayer) { continue; }
    $mes = substr($dia, 0, 7);
    foreach ($ips as $ip => $tipos) {
        $h = $huella($mes, (string)$ip);
        $web = array_intersect_key($tipos, array_flip(array_values($archivos)));
        if (count($web) >= 3) { $equipos[$mes]['analisis'][$h] = 1; continue; }
        foreach ($tipos as $tipo => $_) {
            $grupo = strpos($tipo, 'actualizacion_') === 0 ? 'actualizacion'
                : (strpos($tipo, 'windows') === 0 ? 'windows' : ($tipo === 'android' ? 'android' : 'mac'));
            $equipos[$mes][$grupo][$h] = 1;
        }
    }
}
foreach ($equipos as $mes => $grupos) {
    $f = "$dirOut/equipos-$mes.json";
    $prev = is_file($f) ? (json_decode((string)file_get_contents($f), true) ?: []) : [];
    foreach ($grupos as $g => $hs) { $prev[$g] = ($prev[$g] ?? []) + $hs; }
    file_put_contents($f, json_encode($prev) . "\n", LOCK_EX);
    @chmod($f, 0600);
}

// Guardar por mes; los días leídos sustituyen a lo que hubiera (se puede repetir sin duplicar).
$porMes = [];
foreach ($cuentas as $dia => $c) { $porMes[substr($dia, 0, 7)][$dia] = $c; }
foreach ($porMes as $mes => $dias) {
    $out = "$dirOut/$mes.json";
    $prev = is_file($out) ? (json_decode((string)file_get_contents($out), true) ?: []) : [];
    foreach ($dias as $dia => $c) { $prev[$dia] = $c; }
    ksort($prev);
    file_put_contents($out, json_encode($prev, JSON_PRETTY_PRINT) . "\n", LOCK_EX);
    @chmod($out, 0600);
}
echo 'Días contados: ' . count($cuentas) . "\n";
