#!/usr/bin/env bash
# Smoke test end-to-end: build server -> jalankan dengan database sementara -> cek semua skenario lewat curl.
# Pakai: ./scripts/smoke.sh   (PORT bisa diganti: PORT=19000 ./scripts/smoke.sh)
# Database sementara, jadi booking.db milikmu tidak tersentuh. Exit code 1 kalau ada yang FAIL.

set -u
cd "$(dirname "$0")/.." || exit 1

PORT="${PORT:-18089}"
BASE="http://localhost:$PORT"
WORK="$(mktemp -d)"
DB="$WORK/smoke.db"
PASS=0
FAIL=0
SERVER_PID=""
RES_CODE=""
RES_BODY=""

cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null
  rm -rf "$WORK"
}
trap cleanup EXIT

# macOS (date -v) dan Linux (date -d)
date_plus() { date -v+"$1"d +%Y-%m-%d 2>/dev/null || date -d "+$1 days" +%Y-%m-%d; }
date_minus() { date -v-"$1"d +%Y-%m-%d 2>/dev/null || date -d "-$1 days" +%Y-%m-%d; }

section() { printf '\n== %s ==\n' "$1"; }

# check <nama> <harapan> <hasil>
check() {
  if [ "$3" = "$2" ]; then
    PASS=$((PASS + 1))
    printf 'PASS  %s\n' "$1"
  else
    FAIL=$((FAIL + 1))
    printf 'FAIL  %s (harapan: %s, dapat: %s)\n' "$1" "$2" "$3"
  fi
}

# req <METHOD> <PATH> [TOKEN] [BODY]  -> isi RES_CODE dan RES_BODY
req() {
  local args=(-s -w '\n%{http_code}' -X "$1" "$BASE$2")
  [ -n "${3:-}" ] && args+=(-H "Authorization: Bearer $3")
  [ "$#" -ge 4 ] && args+=(-H 'Content-Type: application/json' -d "$4")
  local out
  out=$(curl "${args[@]}")
  RES_CODE=${out##*$'\n'}
  RES_BODY=${out%$'\n'*}
}

# expect <nama> <kode> <METHOD> <PATH> [TOKEN] [BODY]
expect() {
  local name=$1 want=$2
  shift 2
  req "$@"
  check "$name" "$want" "$RES_CODE"
}

# contains <nama> <teks>  -> cek RES_BODY memuat teks
contains() {
  if [[ "$RES_BODY" == *"$2"* ]]; then check "$1" ya ya; else check "$1" "memuat $2" "tidak ada: ${RES_BODY:0:120}"; fi
}

book() { req POST /api/bookings "$1" "{\"service_id\":$2,\"booking_date\":\"$3\"}"; }
token_of() { echo "$RES_BODY" | sed -E 's/.*"token":"([^"]+)".*/\1/'; }
id_of() { echo "$RES_BODY" | sed -E 's/.*"data":\{"id":([0-9]+).*/\1/'; }

# ---------- siapkan server ----------
if curl -s -o /dev/null "$BASE/api/services"; then
  echo "Port $PORT sudah dipakai. Matikan servernya atau pakai PORT=xxxx ./scripts/smoke.sh"
  exit 1
fi

echo "Build server..."
go build -o "$WORK/server" . || exit 1
DB_PATH="$DB" PORT="$PORT" "$WORK/server" serve >"$WORK/server.log" 2>&1 &
SERVER_PID=$!

for _ in $(seq 50); do
  curl -s -o /dev/null "$BASE/api/services" && break
  sleep 0.1
done
if ! curl -s -o /dev/null "$BASE/api/services"; then
  echo "Server tidak mau nyala:"
  cat "$WORK/server.log"
  exit 1
fi

TODAY=$(date +%Y-%m-%d)
YESTERDAY=$(date_minus 1)
D1=$(date_plus 7)
D2=$(date_plus 8)
D3=$(date_plus 9)
D4=$(date_plus 10)
C1=${D1//-/}
C2=${D2//-/}
C3=${D3//-/}

# ---------- login ----------
req POST /api/auth/login "" '{"email":"budi@example.com","password":"password123"}'
BUDI=$(token_of)
req POST /api/auth/register "" '{"name":"Sari Dewi","email":"sari@example.com","password":"rahasia123"}'
SARI=$(token_of)
[ -n "$BUDI" ] && [ -n "$SARI" ] || { echo "Login/register gagal, berhenti."; exit 1; }

# ---------- 2. GET /api/services ----------
section "2. Daftar layanan"
expect "2.1 tanpa date" 200 GET /api/services
expect "2.2 dengan date" 200 GET "/api/services?date=$D1"
req GET "/api/services?date=$D1"
contains "2.3 isi: harga" '"price":150000'
contains "2.3 isi: kuota harian" '"daily_quota":3'
contains "2.3 isi: sisa kuota" '"remaining_quota":3'
contains "2.3 isi: tanggal" "\"date\":\"$D1\""
expect "2.6 format salah" 400 GET "/api/services?date=10-12-2026"
expect "2.7 tanggal tidak ada di kalender" 400 GET "/api/services?date=2026-02-30"
expect "2.7 tanpa nol di depan" 400 GET "/api/services?date=2026-1-5"

# ---------- 3. booking & kuota ----------
section "3. Booking dan kuota"
for i in 1 2 3; do
  book "$BUDI" 1 "$D1"
  check "3.1 Express ke-$i" 201 "$RES_CODE"
  [ "$i" = 1 ] && FIRST_ID=$(id_of)
  contains "4.2 nomor urut ke-$i" "EXP-$C1-0$i"
done
book "$BUDI" 1 "$D1"
check "3.3 Express ke-4 ditolak" 409 "$RES_CODE"
contains "3.3 pesan menyebut tanggal" "$D1"
book "$BUDI" 2 "$D1"
check "3.5 Reguler tetap bisa saat Express penuh" 201 "$RES_CODE"
contains "4.4 nomor Reguler mulai 01" "REG-$C1-01"
book "$BUDI" 1 "$D2"
check "3.4 Express tanggal lain bisa" 201 "$RES_CODE"
contains "4.3 nomor tanggal lain mulai 01" "EXP-$C2-01"
book "$BUDI" 999 "$D1"
check "3.8 layanan tidak ada" 404 "$RES_CODE"
req GET "/api/services?date=$D1"
contains "2.4 sisa kuota Express jadi 0" '"remaining_quota":0'

# ---------- 4. nomor urut & barengan ----------
section "4. Barengan"
PIDS=()
for i in $(seq 10); do
  curl -s -o /dev/null -w '%{http_code}\n' -X POST "$BASE/api/bookings" -H "Authorization: Bearer $BUDI" \
    -H 'Content-Type: application/json' -d "{\"service_id\":1,\"booking_date\":\"$D3\"}" >"$WORK/c$i" &
  PIDS+=($!)
done
wait "${PIDS[@]}" # jangan "wait" polos: itu ikut menunggu server
check "4.6 10 request barengan: tepat 3 sukses" 3 "$(cat "$WORK"/c* | grep -c '^201$')"
check "4.6 10 request barengan: 7 ditolak" 7 "$(cat "$WORK"/c* | grep -c '^409$')"
req GET /api/bookings "$BUDI"
CODES=$(echo "$RES_BODY" | grep -o "EXP-$C3-[0-9]*" | sort | tr '\n' ' ')
check "4.6 nomor persis 01-03 tanpa lompat" "EXP-$C3-01 EXP-$C3-02 EXP-$C3-03 " "$CODES"

PIDS=()
for s in 2 3; do
  for i in $(seq 5); do
    curl -s -o /dev/null -w '%{http_code}\n' -X POST "$BASE/api/bookings" -H "Authorization: Bearer $BUDI" \
      -H 'Content-Type: application/json' -d "{\"service_id\":$s,\"booking_date\":\"$D4\"}" >"$WORK/s${s}_$i" &
    PIDS+=($!)
  done
done
wait "${PIDS[@]}"
check "4.7 barengan 2 layanan: 10 sukses" 10 "$(cat "$WORK"/s*_* | grep -c '^201$')"
req GET /api/bookings "$BUDI"
C4=${D4//-/}
check "4.7 nomor Reguler 01-05" "REG-$C4-01 REG-$C4-02 REG-$C4-03 REG-$C4-04 REG-$C4-05 " \
  "$(echo "$RES_BODY" | grep -o "REG-$C4-[0-9]*" | sort | tr '\n' ' ')"
check "4.7 nomor Premium 01-05" "PRM-$C4-01 PRM-$C4-02 PRM-$C4-03 PRM-$C4-04 PRM-$C4-05 " \
  "$(echo "$RES_BODY" | grep -o "PRM-$C4-[0-9]*" | sort | tr '\n' ' ')"

# ---------- batal booking ----------
section "Batal booking"
expect "7.7 member lain batalin booking orang: 404" 404 PATCH "/api/bookings/$FIRST_ID/cancel" "$SARI"
expect "7.5 batal booking sendiri" 200 PATCH "/api/bookings/$FIRST_ID/cancel" "$BUDI"
contains "7.5 status CANCELLED" '"status":"CANCELLED"'
expect "7.6 batal dua kali" 409 PATCH "/api/bookings/$FIRST_ID/cancel" "$BUDI"
req GET "/api/services?date=$D1"
contains "2.5 sisa kuota Express kembali 1" '"remaining_quota":1'
book "$BUDI" 1 "$D1"
check "3.6 booking setelah batal bisa" 201 "$RES_CODE"
contains "4.8/4.9 nomor -04, bukan pakai ulang -01" "EXP-$C1-04"
expect "7.5 id batal bukan angka" 400 PATCH /api/bookings/abc/cancel "$BUDI"
expect "7.5 id batal tidak ada" 404 PATCH /api/bookings/99999/cancel "$BUDI"

# ---------- 5. riwayat & detail ----------
section "5. Riwayat dan detail"
req GET /api/bookings "$SARI"
contains "5.2 riwayat kosong berupa []" '"data":[]'
req GET /api/bookings "$BUDI"
FIRST_LISTED=$(echo "$RES_BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
MAX_ID=$(echo "$RES_BODY" | grep -o '"id":[0-9]*' | cut -d: -f2 | sort -n | tail -1)
check "5.1 urutan terbaru di atas" "$MAX_ID" "$FIRST_LISTED"
req GET "/api/bookings/$FIRST_ID" "$BUDI"
check "5.3 detail milik sendiri" 200 "$RES_CODE"
contains "5.3 detail: kode" "EXP-$C1-01"
contains "5.3 detail: layanan" '"service_name":"Layanan Express"'
contains "5.3 detail: tanggal" "\"booking_date\":\"$D1\""
contains "5.3 detail: nomor urut" '"seq_no":1'
expect "5.4 detail booking member lain" 404 GET "/api/bookings/$FIRST_ID" "$SARI"
expect "5.6 id tidak ada" 404 GET /api/bookings/99999 "$BUDI"
expect "5.7 id bukan angka" 400 GET /api/bookings/abc "$BUDI"
expect "5.7 id nol" 400 GET /api/bookings/0 "$BUDI"
expect "5.8 id negatif" 400 GET /api/bookings/-5 "$BUDI"
expect "5.8 id overflow" 400 GET /api/bookings/99999999999999999999 "$BUDI"

# ---------- 6. validasi & standar API ----------
section "6. Validasi dan standar API"
bad() { expect "6. ditolak: $1" 400 POST /api/bookings "$BUDI" "$2"; }
bad "bukan JSON" 'halo'
bad "body kosong" ''
bad "service_id bertipe string" "{\"service_id\":\"1\",\"booking_date\":\"$D1\"}"
bad "service_id kosong" "{\"booking_date\":\"$D1\"}"
bad "service_id negatif" "{\"service_id\":-1,\"booking_date\":\"$D1\"}"
bad "booking_date kosong" '{"service_id":1}'
bad "format tanggal salah" '{"service_id":1,"booking_date":"10/12/2026"}'
bad "tanggal kemarin" "{\"service_id\":1,\"booking_date\":\"$YESTERDAY\"}"
expect "6.6 booking hari ini boleh" 201 POST /api/bookings "$BUDI" "{\"service_id\":2,\"booking_date\":\"$TODAY\"}"

req GET /api/apaan
check "6.8 endpoint tidak dikenal" 404 "$RES_CODE"
contains "6.8 tetap berformat JSON" '"success":false'
req DELETE /api/bookings "$BUDI"
contains "6.9 method salah tetap berformat JSON" '"success":false'
req GET /api/bookings/99999 "$BUDI"
contains "6.10 error: data null" '"data":null'
req GET "/api/services?date=$D1"
contains "6.10 sukses: error null" '"error":null'
HDR=$(curl -s -D - -o /dev/null "$BASE/api/services")
[[ "$HDR" == *[Cc]ontent-[Tt]ype:\ application/json* ]] && check "6.11 Content-Type JSON" ya ya || check "6.11 Content-Type JSON" ya tidak
expect "6.12 CORS preflight" 204 OPTIONS /api/bookings
HDR=$(curl -s -D - -o /dev/null -X OPTIONS "$BASE/api/bookings")
[[ "$HDR" == *[Aa]ccess-[Cc]ontrol-[Aa]llow-[Oo]rigin:\ \** ]] && check "6.12 header CORS" ya ya || check "6.12 header CORS" ya tidak

# ---------- auth ----------
section "Auth"
for p in "GET /api/members/me" "GET /api/bookings" "POST /api/bookings" "GET /api/bookings/1" "PATCH /api/bookings/1/cancel" "POST /api/auth/logout"; do
  set -- $p
  expect "9. tanpa token: $p" 401 "$1" "$2"
  expect "9. token ngawur: $p" 401 "$1" "$2" "token-ngawur"
done
expect "7.2 password salah" 401 POST /api/auth/login "" '{"email":"budi@example.com","password":"salah12345"}'
expect "7.2 email tidak terdaftar" 401 POST /api/auth/login "" '{"email":"siapa@example.com","password":"password123"}'
expect "7.2 field kosong" 400 POST /api/auth/login "" '{"email":"","password":""}'
expect "7.1 nama kosong" 400 POST /api/auth/register "" '{"name":"","email":"a@b.co","password":"rahasia123"}'
expect "7.1 email ngawur" 400 POST /api/auth/register "" '{"name":"A","email":"bukan-email","password":"rahasia123"}'
expect "7.1 password pendek" 400 POST /api/auth/register "" '{"name":"A","email":"a@b.co","password":"123"}'
expect "7.1 email sudah dipakai" 409 POST /api/auth/register "" '{"name":"A","email":"budi@example.com","password":"rahasia123"}'
expect "7.3 logout" 200 POST /api/auth/logout "$SARI"
expect "7.3 token dipakai setelah logout" 401 GET /api/members/me "$SARI"

# ---------- 1. constraint database ----------
section "1. Constraint database"
if command -v sqlite3 >/dev/null; then
  db_rejects() {
    local out
    out=$(sqlite3 "$DB" "$2" 2>&1)
    if [[ "$out" == *"constraint failed"* ]]; then check "$1" ya ya; else check "$1" "ditolak constraint" "dapat: ${out:-sukses}"; fi
  }
  db_rejects "1.2 nomor urut dobel (UNIQUE)" \
    "INSERT INTO bookings (booking_code, member_id, service_id, booking_date, seq_no) VALUES ('X-1', 1, 1, '$D1', 1);"
  db_rejects "1.3 status ngawur (CHECK)" \
    "INSERT INTO bookings (booking_code, member_id, service_id, booking_date, seq_no, status) VALUES ('X-2', 1, 1, '2030-01-01', 1, 'ASAL');"
  db_rejects "1.4 kuota 0 / harga negatif (CHECK)" \
    "INSERT INTO services (code, name, price, daily_quota) VALUES ('BAD', 'Bad', -1, 0);"
  db_rejects "1.5 foreign key tidak ada (FOREIGN KEY)" \
    "PRAGMA foreign_keys=ON; INSERT INTO bookings (booking_code, member_id, service_id, booking_date, seq_no) VALUES ('X-3', 999, 999, '2030-01-01', 1);"
  check "4.10 kode booking tidak ada yang dobel" 0 "$(sqlite3 "$DB" 'SELECT COUNT(*) - COUNT(DISTINCT booking_code) FROM bookings;')"
  check "4.10 (layanan, tanggal, nomor) tidak ada yang dobel" 0 \
    "$(sqlite3 "$DB" "SELECT COUNT(*) - COUNT(DISTINCT service_id || '|' || booking_date || '|' || seq_no) FROM bookings;")"
else
  echo "SKIP  sqlite3 tidak ditemukan, bagian constraint database dilewati"
fi

# ---------- ringkasan ----------
printf '\n%s PASS, %s FAIL\n' "$PASS" "$FAIL"
if [ "$FAIL" -gt 0 ]; then
  echo "--- log server (akhir) ---"
  tail -5 "$WORK/server.log"
  exit 1
fi
