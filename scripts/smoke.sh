#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${1:-http://localhost:8080}"
BASE_URL="${BASE_URL%/}"

curl -fsS --max-time 10 -o /dev/null "$BASE_URL/"
echo "PASS: GET $BASE_URL/ (200)"

curl -fsS --max-time 10 -o /dev/null "$BASE_URL/api/v1/dictionary/word-of-the-day"
echo "PASS: GET $BASE_URL/api/v1/dictionary/word-of-the-day (200)"

SIGN_IN_BODY="$(curl -fsS --max-time 10 \
  -H "Content-Type: application/json" \
  -d '{"email":"gael@palabrario.org","password":"password123"}' \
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
