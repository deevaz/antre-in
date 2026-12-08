import { useEffect, useState } from 'react'
import { getServices, rescheduleBooking } from '../api'
import { dateFromToday, formatTanggal, todayString } from '../format'
import { useApi } from '../hooks/useApi'
import { ErrorBox } from './StatusView'

const MAX_DAYS_AHEAD = 30 // sama dengan batas di backend

// Muncul waktu tombol "Batalkan booking" diklik: tawarkan pindah tanggal dulu sebelum benar-benar batal.
export default function CancelDialog({ booking, cancelling, onClose, onCancel, onRescheduled }) {
  const [date, setDate] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState(null)

  // sisa kuota layanan ini diambil ulang tiap tanggal tujuan ganti
  const { data: services, error: quotaError } = useApi(
    () => (date ? getServices(date) : Promise.resolve(null)),
    [date],
  )
  // cek s.date biar angka kuota tanggal sebelumnya nggak ikut tampil
  const target = services?.find((s) => s.id === booking.service_id && s.date === date)

  const busy = saving || cancelling
  const sameDate = date === booking.booking_date
  const isFull = target && target.remaining_quota <= 0
  const canMove = date && !sameDate && target && !isFull && !busy

  // tombol Esc menutup dialog (kecuali sedang menyimpan)
  useEffect(() => {
    function handleKey(e) {
      if (e.key === 'Escape' && !busy) onClose()
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [busy, onClose])

  async function handleReschedule() {
    setSaving(true)
    setError(null)
    try {
      onRescheduled(await rescheduleBooking(booking.id, date))
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  let quotaText = null
  if (date && sameDate) quotaText = 'Pilih tanggal yang berbeda dari jadwal sekarang.'
  else if (date && !target) quotaText = 'Mengecek kuota...'
  else if (isFull) quotaText = 'Kuota untuk tanggal ini sudah penuh.'
  else if (target) quotaText = `Sisa kuota: ${target.remaining_quota} dari ${target.daily_quota}`

  return (
    <div className="dialog-backdrop" onClick={() => !busy && onClose()}>
      <div
        className="card dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="cancel-dialog-title"
        onClick={(e) => e.stopPropagation()}
      >
        <h2 id="cancel-dialog-title">Batalkan booking?</h2>
        <p className="muted">
          Jadwalmu {formatTanggal(booking.booking_date)}. Kalau tanggalnya tidak cocok, kamu bisa pindah ke tanggal lain
          tanpa membatalkan.
        </p>

        <div className="form">
          <label htmlFor="reschedule-date">Pindah ke tanggal</label>
          <input
            id="reschedule-date"
            type="date"
            min={todayString()}
            max={dateFromToday(MAX_DAYS_AHEAD)}
            value={date}
            onChange={(e) => setDate(e.target.value)}
            disabled={busy}
          />
          {quotaText && <p className={isFull || sameDate ? 'quota quota-full' : 'quota'}>{quotaText}</p>}
        </div>

        {(error || quotaError) && <ErrorBox message={error || quotaError} />}

        <div className="actions">
          <button type="button" className="btn btn-secondary" onClick={onClose} disabled={busy}>
            Tutup
          </button>
          <button type="button" className="btn btn-danger-outline" onClick={onCancel} disabled={busy}>
            {cancelling ? 'Membatalkan...' : 'Tetap batalkan'}
          </button>
          <button type="button" className="btn btn-primary" onClick={handleReschedule} disabled={!canMove}>
            {saving ? 'Memindahkan...' : 'Pindahkan jadwal'}
          </button>
        </div>
      </div>
    </div>
  )
}
