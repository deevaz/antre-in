# --- tahap 1: build binary Go ---
FROM golang:1.27-alpine AS build
WORKDIR /src

# download dependency dulu biar layer ini ke-cache kalau go.mod nggak berubah
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# driver SQLite (modernc) full Go, jadi bisa CGO_ENABLED=0 -> binary statis
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/booking-backend .

# --- tahap 2: image kecil buat jalanin ---
FROM alpine:3.20
# tzdata: biar "hari ini" dihitung pakai zona waktu TZ (bukan UTC) waktu cek tanggal booking
RUN apk add --no-cache tzdata && adduser -D -u 10001 app && mkdir /data && chown app /data
USER app
WORKDIR /app
COPY --from=build /out/booking-backend /app/booking-backend

# file SQLite disimpan di /data (dipasang volume di docker-compose)
ENV DB_PATH=/data/booking.db \
    PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://localhost:8080/api/services >/dev/null || exit 1

# serve = migrate + seed + nyalain server
ENTRYPOINT ["/app/booking-backend"]
CMD ["serve"]
