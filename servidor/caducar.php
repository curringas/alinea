<?php
// Borra lo que ha pasado su plazo (los plazos que da la web en «Privacidad» y «Eliminar tus datos»):
//   - informes técnicos (private/informes/): a los 12 meses de recibirlos;
//   - avisos de uso diarios (private/uso/AAAA-MM.jsonl): el mes entero, cuando han pasado 12 meses
//     desde que terminó (quedan solo los totales del correo mensual).
// Lo lanza el cron cada noche:  php caducar.php          (borra)
//                               php caducar.php --ver    (solo dice qué borraría)
declare(strict_types=1);

$privado = dirname(__DIR__);                     // private/ (este script está en private/scripts/)
$ver = in_array('--ver', $argv, true);
$limite = strtotime('-12 months');
$borrados = 0;

foreach (glob("$privado/informes/*") ?: [] as $f) {
    if (is_file($f) && filemtime($f) < $limite) {
        $ver ? print("borraría $f\n") : @unlink($f);
        $borrados++;
    }
}
foreach (glob("$privado/uso/*.jsonl") ?: [] as $f) {
    if (preg_match('/(\d{4})-(\d{2})\.jsonl$/', $f, $m)) {
        $finMes = strtotime(sprintf('%04d-%02d-01 +1 month', (int)$m[1], (int)$m[2]));
        if ($finMes < $limite) {
            $ver ? print("borraría $f\n") : @unlink($f);
            $borrados++;
        }
    }
}
if ($ver) { echo "$borrados archivos pasados de plazo\n"; }
