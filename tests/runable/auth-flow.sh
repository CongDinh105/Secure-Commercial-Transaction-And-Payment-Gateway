#!/usr/bin/env bash
set -euo pipefail

base_url="${API_URL:-http://localhost:3001}"
email="auth-test-$(date +%s)@example.test"
password='test-password-123'
cookie_jar="$(mktemp)"
trap 'rm -f "$cookie_jar"' EXIT

curl --fail-with-body -sS -X POST "$base_url/api/users" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$email\",\"password\":\"$password\",\"role\":\"buyer\"}" >/dev/null

login_status="$(curl -sS -o /dev/null -w '%{http_code}' -c "$cookie_jar" \
  -H 'Content-Type: application/json' -X POST "$base_url/api/auth/login" \
  -d "{\"email\":\"$email\",\"password\":\"$password\"}")"
[[ "$login_status" == 204 ]]
grep -q 'access_token' "$cookie_jar"
grep -q 'refresh_token' "$cookie_jar"

refresh_status="$(curl -sS -o /dev/null -w '%{http_code}' -b "$cookie_jar" -c "$cookie_jar" \
  -X POST "$base_url/api/auth/refresh")"
[[ "$refresh_status" == 204 ]]

logout_status="$(curl -sS -o /dev/null -w '%{http_code}' -b "$cookie_jar" -c "$cookie_jar" \
  -X POST "$base_url/api/auth/logout")"
[[ "$logout_status" == 204 ]]

refresh_after_logout="$(curl -sS -o /dev/null -w '%{http_code}' -b "$cookie_jar" \
  -X POST "$base_url/api/auth/refresh")"
[[ "$refresh_after_logout" == 401 ]]
printf 'Auth login, refresh, and logout flow passed.\n'
