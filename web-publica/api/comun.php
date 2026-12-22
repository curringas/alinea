<?php
// Común a token.php e informe.php. Config secreta en ../../private/alinea-config.php (fuera de la web).
// Privacidad: no se guarda la IP en ningún sitio. El límite de envíos usa una huella
// sha256(IP + sal diaria aleatoria) que se borra al cambiar de día.
declare(strict_types=1);

const PRIVADO = __DIR__ . '/../../private';
const REMITENTE = 'alinea@palabrea.com';
const MAX_POR_HUELLA_DIA = 5;   // informes escritos por una persona (app o web), por conexión y día
const MAX_AUTO_HUELLA_DIA = 10; // informes automáticos de la app: cupo aparte, no gastan el anterior
const MAX_TOTAL_HORA = 60;

// Idioma de las respuestas: 'en' si el formulario (o la app) manda idioma=en; si no, español.
// Solo cambia los mensajes que ve quien envía; los correos y registros para el autor siguen en español.
function idioma(?string $nuevo = null): string {
    static $i = 'es';
    if ($nuevo !== null) { $i = $nuevo === 'en' ? 'en' : 'es'; }
    return $i;
}

const ERRORES_EN = [
    'Método no permitido' => 'Method not allowed',
    'Servidor sin configurar' => 'The server isn’t set up yet',
    'Datos no válidos' => 'Invalid data',
    'Espera unos segundos y vuelve a enviarlo.' => 'Wait a few seconds and send it again.',
    'El formulario ha caducado. Recarga la página y vuelve a enviarlo.' => 'The form has expired. Reload the page and send it again.',
    'Revisa la respuesta a la pregunta: ¿cuántas antenas tiene un enlace punto a punto?' => 'Check your answer to the question: how many antennas does a point-to-point link have?',
    'Cuéntanos un poco más (al menos 10 caracteres).' => 'Tell us a bit more (at least 10 characters).',
    'El mensaje parece publicidad y no se ha enviado.' => 'Your message looks like advertising, so it wasn’t sent.',
    'Has enviado varios informes hoy. Inténtalo mañana, por favor.' => 'You’ve sent several reports today. Please try again tomorrow.',
    'Ahora mismo hay muchos envíos. Inténtalo en un rato.' => 'We’re getting a lot of messages right now. Please try again in a little while.',
];

function responder(array $d, int $codigo = 200): void {
    if (idioma() === 'en' && isset($d['error'])) { $d['error'] = ERRORES_EN[$d['error']] ?? $d['error']; }
    http_response_code($codigo);
    header('Content-Type: application/json; charset=utf-8');
    header('Cache-Control: no-store');
    header('X-Content-Type-Options: nosniff');
    echo json_encode($d, JSON_UNESCAPED_UNICODE);
    exit;
}

// private/alinea-config.php: return ['secreto' => '…hex…', 'destino' => 'correo@del.autor'];
function config(string $clave): string {
    static $c = null;
    if ($c === null) {
        $f = PRIVADO . '/alinea-config.php';
        if (!is_file($f)) { responder(['ok' => false, 'error' => 'Servidor sin configurar'], 500); }
        $c = require $f;
    }
    return (string)($c[$clave] ?? '');
}

function secreto(): string { return config('secreto'); }

function carpeta(string $nombre): string {
    $d = PRIVADO . '/' . $nombre;
    if (!is_dir($d)) { @mkdir($d, 0700, true); }
    return $d;
}

function nuevo_token(): string {
    $ts = (string)time();
    $nonce = bin2hex(random_bytes(12));
    $firma = hash_hmac('sha256', $ts . '.' . $nonce, secreto());
    return $ts . '.' . $nonce . '.' . $firma;
}

// Comprueba el token: firma válida, edad entre 3 s y 2 h, y que no se haya usado antes.
function validar_token(string $t): ?string {
    $p = explode('.', $t);
    if (count($p) !== 3 || !ctype_digit($p[0]) || !ctype_xdigit($p[1])) { return 'token'; }
    if (!hash_equals(hash_hmac('sha256', $p[0] . '.' . $p[1], secreto()), $p[2])) { return 'token'; }
    $edad = time() - (int)$p[0];
    if ($edad < 3) { return 'rapido'; }
    if ($edad > 7200) { return 'caducado'; }
    $usados = carpeta('usados');
    foreach (glob($usados . '/*') ?: [] as $f) { if (filemtime($f) < time() - 7300) { @unlink($f); } }
    $marca = $usados . '/' . $p[1];
    if (file_exists($marca)) { return 'usado'; }
    touch($marca);
    return null;
}

// Límite de envíos sin guardar IPs. Los automáticos llevan su propio cupo para que nunca impidan
// enviar un informe escrito a mano (con comentario y correo).
function limitar(bool $automatico = false): ?string {
    $dir = carpeta('limite');
    $hoy = date('Ymd');
    $salf = $dir . '/sal-' . $hoy;
    if (!is_file($salf)) {
        foreach (glob($dir . '/*') ?: [] as $f) { @unlink($f); }   // nuevo día: se borra todo
        file_put_contents($salf, bin2hex(random_bytes(32)));
    }
    $huella = hash('sha256', ($_SERVER['REMOTE_ADDR'] ?? '') . file_get_contents($salf));
    $cf = $dir . ($automatico ? '/a-' : '/h-') . $huella;
    $n = is_file($cf) ? (int)file_get_contents($cf) : 0;
    if ($n >= ($automatico ? MAX_AUTO_HUELLA_DIA : MAX_POR_HUELLA_DIA)) { return 'Has enviado varios informes hoy. Inténtalo mañana, por favor.'; }
    $recientes = 0;
    foreach (glob(carpeta('informes') . '/*.json') ?: [] as $f) { if (filemtime($f) > time() - 3600) { $recientes++; } }
    if ($recientes >= MAX_TOTAL_HORA) { return 'Ahora mismo hay muchos envíos. Inténtalo en un rato.'; }
    file_put_contents($cf, (string)($n + 1));
    return null;
}

// Filtro de publicidad: demasiados enlaces o palabras típicas.
function parece_spam(string $t): bool {
    if (preg_match_all('~https?://|www\.~i', $t) > 2) { return true; }
    $malas = ['viagra', 'casino', 'bitcoin', 'crypto', 'forex', 'loan', 'porn', 'escort', 'betting',
              'backlink', 'seo service', 'seo services', 'click here', 'buy now', 'cialis', 'xxx', 'onlyfans'];
    $l = mb_strtolower($t);
    foreach ($malas as $m) { if (strpos($l, $m) !== false) { return true; } }
    return false;
}

function limpiar_linea(string $s, int $max): string {
    $s = preg_replace('/[\x00-\x1F\x7F]+/u', ' ', $s) ?? '';
    return mb_substr(trim($s), 0, $max);
}

// Envía un correo con adjuntos opcionales [[nombre, tipo, datos], ...].
function enviar_correo(string $asunto, string $texto, array $adjuntos, string $responder_a = ''): bool {
    $limite = 'alinea-' . bin2hex(random_bytes(8));
    $cab = [
        'From: Alinea <' . REMITENTE . '>',
        'MIME-Version: 1.0',
        'Content-Type: multipart/mixed; boundary="' . $limite . '"',
        'X-Mailer: Alinea',
    ];
    if ($responder_a !== '' && filter_var($responder_a, FILTER_VALIDATE_EMAIL)) { $cab[] = 'Reply-To: ' . $responder_a; }
    $cuerpo = "--$limite\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n"
        . chunk_split(base64_encode($texto)) . "\r\n";
    foreach ($adjuntos as [$nombre, $tipo, $datos]) {
        $nombre = preg_replace('/[^A-Za-z0-9._-]/', '_', $nombre);
        $cuerpo .= "--$limite\r\nContent-Type: $tipo; name=\"$nombre\"\r\nContent-Transfer-Encoding: base64\r\n"
            . "Content-Disposition: attachment; filename=\"$nombre\"\r\n\r\n" . chunk_split(base64_encode($datos)) . "\r\n";
    }
    $cuerpo .= "--$limite--\r\n";
    $asunto = '=?UTF-8?B?' . base64_encode($asunto) . '?=';
    return mail(config('destino'), $asunto, $cuerpo, implode("\r\n", $cab), '-f ' . REMITENTE);
}
