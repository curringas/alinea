#!/bin/bash
# Crea (una sola vez) un certificado propio y gratuito de firma de código «Alinea» en el
# Llavero de sesión. Con él, la app tiene una identidad estable entre reconstrucciones y
# macOS no debería volver a pedir el permiso de Red local cada vez (con la firma ad-hoc sí).
# No sustituye a la firma oficial de Apple (de pago): la primera vez macOS seguirá avisando.
# Puede pedir la contraseña de tu sesión del Mac para permitir que codesign use la clave.
set -e
NOMBRE="Alinea"
if security find-identity -p codesigning | grep -q "\"$NOMBRE\""; then
  echo "Ya existe el certificado «${NOMBRE}»."; exit 0
fi
# El openssl del sistema (LibreSSL): el de Homebrew (OpenSSL 3/4) empaqueta el .p12 con un cifrado
# que el Llavero de macOS no sabe importar («MAC verification failed»).
OPENSSL=/usr/bin/openssl
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
cat > "$T/cfg" <<CFG
[req]
distinguished_name=dn
x509_extensions=ext
prompt=no
[dn]
CN=$NOMBRE
[ext]
basicConstraints=critical,CA:false
keyUsage=critical,digitalSignature
extendedKeyUsage=critical,codeSigning
CFG
"$OPENSSL" req -x509 -newkey rsa:2048 -nodes -days 3650 -config "$T/cfg" -keyout "$T/key.pem" -out "$T/cert.pem" 2>/dev/null
PASS="alinea-$$"
"$OPENSSL" pkcs12 -export -inkey "$T/key.pem" -in "$T/cert.pem" -out "$T/id.p12" -passout "pass:$PASS" 2>/dev/null
security import "$T/id.p12" -k "$HOME/Library/Keychains/login.keychain-db" -P "$PASS" -T /usr/bin/codesign
echo "Certificado «${NOMBRE}» creado. Reconstruye con ./mac/construir.sh"
