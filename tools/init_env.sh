#!/bin/bash
set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
KEYS_DIR="$ROOT/pgpkeys"

if [ ! -f "$KEYS_DIR/public.asc" ] || [ ! -f "$KEYS_DIR/private.asc" ]; then
  echo "Генерация PGP-ключей..."
  (cd "$ROOT" && go run ./tools/gen_pgp/)
fi

cat > "$ROOT/.env" << EOF
DATABASE_URL=postgres://rubank:rubank@localhost:5433/rubank?sslmode=disable
JWT_SECRET=rubank-dev-jwt-secret
HMAC_SECRET=rubank-dev-hmac-secret
PGP_PUBLIC_KEY_FILE=$KEYS_DIR/public.asc
PGP_PRIVATE_KEY_FILE=$KEYS_DIR/private.asc
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
LOG_LEVEL=info
SERVER_PORT=8081
EOF

echo "Файл .env создан: $ROOT/.env"
