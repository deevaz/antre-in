export function formatRupiah(amount) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(amount)
}

// "2026-12-10" -> "Kamis, 10 Desember 2026"
export function formatTanggal(date) {
  const [y, m, d] = date.split('-').map(Number)
  return new Date(y, m - 1, d).toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
}

// created_at dari SQLite itu UTC ("2026-12-04 10:25:02"), ditampilkan dalam jam lokal
export function formatWaktu(timestamp) {
  const date = new Date(timestamp.replace(' ', 'T') + 'Z')
  return date.toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
}

// hari ini + n hari dalam format YYYY-MM-DD (jam lokal)
export function dateFromToday(days) {
  const d = new Date()
  d.setDate(d.getDate() + days)
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

// hari ini dalam format YYYY-MM-DD
export function todayString() {
  return dateFromToday(0)
}
