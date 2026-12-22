<?php
// Recibe informes: desde la app (JSON) o desde el formulario de la web (multipart).
// Guarda en private/informes/ y avisa por correo. No guarda IPs.
require __DIR__ . '/comun.php';

if (($_SERVER['REQUEST_METHOD'] ?? '') !== 'POST') { responder(['ok' => false, 'error' => 'Método no permitido'], 405); }

$esApp = stripos($_SERVER['CONTENT_TYPE'] ?? '', 'application/json') === 0;
if ($esApp) {
    $raw = file_get_contents('php://input', false, null, 0, 3 * 1024 * 1024);
    $d = json_decode((string)$raw, true);
    if (!is_array($d)) { responder(['ok' => false, 'error' => 'Datos no válidos'], 400); }
} else {
    $d = $_POST;
}
idioma((string)($d['idioma'] ?? ''));   // 'en' desde la web en inglés: respuestas en inglés

// 1) Trampa para bots: campo oculto que una persona nunca rellena.
if (!empty($d['sitio_web'])) { responder(['ok' => true]); }   // fingimos éxito
// 2) Token firmado con hora.
$err = validar_token((string)($d['token'] ?? ''));
if ($err === 'rapido') { responder(['ok' => false, 'error' => 'Espera unos segundos y vuelve a enviarlo.', 'reintentar' => true], 429); }
if ($err !== null) { responder(['ok' => false, 'error' => 'El formulario ha caducado. Recarga la página y vuelve a enviarlo.'], 400); }

$comentario = mb_substr(trim((string)($d['comentario'] ?? $d['mensaje'] ?? '')), 0, 5000);
$email = limpiar_linea((string)($d['email'] ?? ''), 200);
if ($email !== '' && !filter_var($email, FILTER_VALIDATE_EMAIL)) { $email = ''; }
$marca = limpiar_linea((string)($d['marca'] ?? ''), 120);
$motivos = ['soporte' => 'Soporte', 'colaborar' => 'Colaborar', 'otro' => 'Otra cosa', 'borrar' => 'Eliminar datos'];
$motivo = $motivos[(string)($d['motivo'] ?? '')] ?? 'Soporte';

if (!$esApp) {
    // 3) Pregunta sencilla (solo web).
    $resp = mb_strtolower(trim((string)($d['pregunta'] ?? '')));
    if (!in_array($resp, ['2', 'dos', 'two'], true)) { responder(['ok' => false, 'error' => 'Revisa la respuesta a la pregunta: ¿cuántas antenas tiene un enlace punto a punto?'], 400); }
    if (mb_strlen($comentario) < 10) { responder(['ok' => false, 'error' => 'Cuéntanos un poco más (al menos 10 caracteres).'], 400); }
}
// 4) Publicidad.
if (parece_spam($comentario . ' ' . $marca)) { responder(['ok' => false, 'error' => 'El mensaje parece publicidad y no se ha enviado.'], 400); }
// 5) Límite de envíos (sin guardar IPs).
if (($m = limitar($esApp && ($d['tipo'] ?? '') === 'automatico')) !== null) { responder(['ok' => false, 'error' => $m], 429); }

$id = date('Ymd-His') . '-' . bin2hex(random_bytes(3));
$dir = carpeta('informes');
$adjuntos = [];

if ($esApp) {
    $tipo = in_array($d['tipo'] ?? '', ['error', 'captura', 'automatico'], true) ? $d['tipo'] : 'error';
    $datos = is_array($d['datos'] ?? null) ? $d['datos'] : [];
    $registro = ['id' => $id, 'fecha' => date('c'), 'origen' => 'app', 'tipo' => $tipo, 'marca' => $marca,
                 'email' => $email, 'comentario' => $comentario, 'datos' => $datos];
    $json = json_encode($registro, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    file_put_contents("$dir/$id.json", $json);
    $adjuntos[] = ["alinea-$id.json", 'application/json', $json];
    $titulo = $tipo === 'captura' ? 'Captura de antena' : 'Informe de error';
    if ($tipo === 'automatico') {   // el comentario es «Automático: <motivo>»
        $titulo = 'Informe automático' . ($comentario !== '' ? ' · ' . preg_replace('/^Automático:\s*/u', '', $comentario) : '');
    }
    $resumen = $datos['resumen'] ?? '';
    $texto = "$titulo desde la app\n\nMarca: " . ($marca ?: '(sin detectar)') . "\nVersión: " . ($datos['version'] ?? '?')
        . " · sistema: " . ($datos['sistema'] ?? '?') . "\nResumen: " . (is_string($resumen) ? $resumen : '') . "\n\nComentario:\n"
        . ($comentario ?: '(sin comentario)') . "\n\nCorreo para responder: " . ($email ?: '(no lo ha dado)')
        . "\n\nDetalle completo en el adjunto y en private/informes/$id.json";
} else {
    $guardadas = [];
    if (!empty($_FILES['imagenes']) && is_array($_FILES['imagenes']['name'])) {
        $n = min(3, count($_FILES['imagenes']['name']));
        for ($i = 0; $i < $n; $i++) {
            if ($_FILES['imagenes']['error'][$i] !== UPLOAD_ERR_OK) { continue; }
            $tmp = $_FILES['imagenes']['tmp_name'][$i];
            if (filesize($tmp) > 3 * 1024 * 1024) { continue; }
            $info = @getimagesize($tmp);
            if (!$info || !in_array($info[2], [IMAGETYPE_JPEG, IMAGETYPE_PNG], true)) { continue; }
            $ext = $info[2] === IMAGETYPE_PNG ? 'png' : 'jpg';
            $nombre = "$id-" . ($i + 1) . ".$ext";
            $bin = file_get_contents($tmp);
            file_put_contents("$dir/$nombre", $bin);
            $guardadas[] = $nombre;
            $adjuntos[] = [$nombre, $info['mime'], $bin];
        }
    }
    $registro = ['id' => $id, 'fecha' => date('c'), 'origen' => 'web', 'idioma' => idioma(), 'motivo' => $motivo, 'marca' => $marca,
                 'email' => $email, 'mensaje' => $comentario, 'imagenes' => $guardadas];
    file_put_contents("$dir/$id.json", json_encode($registro, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE));
    $titulo = "$motivo · mensaje desde la web" . (idioma() === 'en' ? ' en inglés' : '');
    $texto = "$titulo\n\nMarca/modelo: " . ($marca ?: '(no indicado)') . "\nCorreo para responder: " . ($email ?: '(no lo ha dado)')
        . "\nImágenes: " . count($guardadas) . "\n\nMensaje:\n$comentario";
}

foreach (glob("$dir/$id*") ?: [] as $f) { @chmod($f, 0600); }   // solo el dueño
$ok = enviar_correo("[Alinea] $titulo" . ($marca ? " · $marca" : ''), $texto, $adjuntos, $email);
responder(['ok' => true, 'id' => $id, 'correo' => $ok]);
