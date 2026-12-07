<?php
// Token firmado para enviar un informe (anti-bots: no vale antes de 3 s ni después de 2 h).
require __DIR__ . '/comun.php';
responder(['ok' => true, 'token' => nuevo_token()]);
