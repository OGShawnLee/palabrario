#!/usr/bin/env bash
# Post-deploy HTTP smoke test for Caddy + core-service + PostgreSQL + optional JWT auth.
# Usage:
#   bash scripts/smoke.sh [BASE_URL]
# Defaults:
#   BASE_URL: http://localhost:8080
#   SMOKE_EMAIL / SMOKE_PASSWORD: optional credentials for /api/v1/auth/sign-in and /api/v1/auth/me
#     (on localhost/127.0.0.1, falls back to dev seed credentials when unset; skipped elsewhere).
set -euo pipefail

BASE_URL="${1:-http://localhost:8080}"
BASE_URL="${BASE_URL%/}"

curl -fsS --max-time 10 -o /dev/null "$BASE_URL/"
echo "PASS: GET $BASE_URL/ (200)"

curl -fsS --max-time 10 -o /dev/null "$BASE_URL/api/v1/regions"
echo "PASS: GET $BASE_URL/api/v1/regions (200)"

AUTH_EMAIL="${SMOKE_EMAIL:-}"
AUTH_PASSWORD="${SMOKE_PASSWORD:-}"

if [ -z "$AUTH_EMAIL" ] || [ -z "$AUTH_PASSWORD" ]; then
  case "$BASE_URL" in
    http://localhost*|http://127.0.0.1*)
      AUTH_EMAIL="gael@palabrario.org"
      AUTH_PASSWORD="password123"
      ;;
    *)
      echo "SKIP: auth smoke (set SMOKE_EMAIL/SMOKE_PASSWORD to test)"
      exit 0
      ;;
  esac
fi

SIGN_IN_BODY="$(curl -fsS --max-time 10 \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$AUTH_EMAIL\",\"password\":\"$AUTH_PASSWORD\"}" \
  "$BASE_URL/api/v1/auth/sign-in")"

TOKEN="$(printf '%s' "$SIGN_IN_BODY" | sed -n 's/.*"access_token"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
if [ -z "$TOKEN" ]; then
  echo "FAIL: POST $BASE_URL/api/v1/auth/sign-in did not return access_token" >&2
  exit 1
fi
echo "PASS: POST $BASE_URL/api/v1/auth/sign-in (access_token received)"

curl -fsS --max-time 10 \
  -H "Authorization: Bearer $TOKEN" \
  -o /dev/null \
  "$BASE_URL/api/v1/auth/me"
echo "PASS: GET $BASE_URL/api/v1/auth/me (200)"
