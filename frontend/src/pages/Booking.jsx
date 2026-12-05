import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { createBooking, getServices } from '../api'
import { ErrorBox, Loading } from '../components/StatusView'
import { formatRupiah, formatTanggal, todayString } from '../format'
import { useApi } from '../hooks/useApi'

export default function Booking() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const today = todayString()

  const [serviceId, setServiceId] = useState(searchParams.get('service') ?? '')
  const [date, setDate] = useState(today)
  const [confirming, setConfirming] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState(null)

  // sisa kuota beda tiap tanggal, jadi diambil ulang kalau tanggal ganti
  const { data: services, error, loading, reload } = useApi(() => getServices(date), [date])

  if (loading && !services) return <Loading text="Memuat layanan..." />
  if (error && !services) return <ErrorBox message={error} onRetry={reload} />

  const selected = services.find((s) => String(s.id) === serviceId)
  const isFull = selected && selected.remaining_quota <= 0

  async function handleConfirm() {
    setSaving(true)
    setSaveError(null)
    try {
      const booking = await createBooking({ service_id: selected.id, booking_date: date })
      navigate(`/bookings/${booking.id}`, { state: { justCreated: true } })
    } catch (err) {
      setSaveError(err.message)
      setSaving(false)
      reload()
    }
  }

  if (confirming) {
    return (
      <section className="section narrow">
        <h1>Konfirmasi Booking</h1>
        <div className="card">
          <dl className="summary">
            <dt>Layanan</dt>
            <dd>{selected.name}</dd>
            <dt>Tanggal</dt>
            <dd>{formatTanggal(date)}</dd>
            <dt>Harga</dt>
            <dd>{formatRupiah(selected.price)}</dd>
          </dl>
        </div>

        {saveError && <ErrorBox message={saveError} />}

        <div className="actions">
          <button type="button" className="btn btn-secondary" onClick={() => setConfirming(false)} disabled={saving}>
            Ubah
          </button>
          <button type="button" className="btn btn-primary" onClick={handleConfirm} disabled={saving}>
            {saving ? 'Menyimpan...' : 'Konfirmasi Booking'}
          </button>
        </div>
      </section>
    )
  }

  return (
    <section className="section narrow">
      <h1>Booking Layanan</h1>
      <form
        className="card form"
        onSubmit={(e) => {
          e.preventDefault()
          setSaveError(null)
          setConfirming(true)
        }}
      >
        <label htmlFor="service">Layanan</label>
        <select id="service" value={serviceId} onChange={(e) => setServiceId(e.target.value)}>
          <option value="">-- Pilih layanan --</option>
          {services.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name} ({formatRupiah(s.price)})
            </option>
          ))}
        </select>

        <label htmlFor="date">Tanggal</label>
        <input id="date" type="date" min={today} value={date} onChange={(e) => setDate(e.target.value)} />

        {selected && (
          <p className={isFull ? 'quota quota-full' : 'quota'}>
            {isFull
              ? 'Kuota untuk tanggal ini sudah penuh'
              : `Sisa kuota: ${selected.remaining_quota} dari ${selected.daily_quota}`}
          </p>
        )}
        {error && <ErrorBox message={error} onRetry={reload} />}

        <button type="submit" className="btn btn-primary" disabled={!selected || !date || date < today || isFull}>
          Lanjut
        </button>
      </form>
    </section>
  )
}
