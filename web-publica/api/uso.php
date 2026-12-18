<?php
// Aviso de uso anónimo de la app (como mucho uno al día por instalación).
// Se guarda: fecha (día), identificador al azar de la instalación, versión, sistema y versión del
// catálogo. No se guarda la IP ni nada de la red o las antenas del usuario.
require __DIR__ . '/comun.php';

$i = (string)($_GET['i'] ?? '');
$v = (string)($_GET['v'] ?? '');
$s = (string)($_GET['s'] ?? '');
$c = (string)($_GET['c'] ?? '');
if (!preg_match('/^[0-9a-f]{16}$/', $i) || !preg_match('/^[0-9A-Za-z.+-]{1,24}$/', $v)
    || !in_array($s, ['mac', 'windows', 'linux'], true) || !preg_match('/^[0-9]{1,6}$/', $c)) {
    responder(['ok' => false], 400);
}
$f = carpeta('uso') . '/' . date('Y-m') . '.jsonl';
if (is_file($f) && filesize($f) > 50 * 1024 * 1024) { responder(['ok' => true]); }   // tope de seguridad
$linea = json_encode(['d' => date('Y-m-d'), 'i' => $i, 'v' => $v, 's' => $s, 'c' => (int)$c]) . "\n";
file_put_contents($f, $linea, FILE_APPEND | LOCK_EX);
@chmod($f, 0600);
responder(['ok' => true]);
