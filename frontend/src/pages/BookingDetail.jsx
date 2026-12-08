import { useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'
import { cancelBooking, getBooking } from '../api'
import CancelDialog from '../components/CancelDialog'
import StatusBadge from '../components/StatusBadge'
import { ErrorBox, Loading } from '../components/StatusView'
import { formatRupiah, formatTanggal, formatWaktu, todayString } from '../format'
import { useApi } from '../hooks/useApi'

export default function BookingDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { justCreated, rescheduledFrom } = useLocation().state ?? {}
  const { data: b, error, loading, reload } = useApi(() => getBooking(id), [id])

  const [showDialog, setShowDialog] = useState(false)
  const [cancelling, setCancelling] = useState(false)
  const [cancelError, setCancelError] = useState(null)
  const [cancelled, setCancelled] = useState(false)

  if (loading && !b) return <Loading text="Memuat detail booking..." />
  if (error) {
    return (
      <section className="section narrow">
        <ErrorBox message={error} onRetry={reload} />
        <Link to="/bookings">Kembali ke riwayat</Link>
      </section>
    )
  }

  async function handleCancel() {
    setCancelling(true)
    setCancelError(null)
    try {
      await cancelBooking(b.id)
      setCancelled(true)
      reload()
    } catch (err) {
      setCancelError(err.message)
    }
    setCancelling(false)
    setShowDialog(false)
  }

  // pindah jadwal berhasil -> buka detail booking yang baru (kode baru)
  function handleRescheduled(moved) {
    setShowDialog(false)
    navigate(`/bookings/${moved.id}`, { state: { rescheduledFrom: b.booking_code } })
  }

  // sama dengan aturan di backend: cuma booking aktif yang tanggalnya belum lewat
  const canCancel = b.status === 'CONFIRMED' && b.booking_date >= todayString()

  return (
    <section className="section narrow">
      {justCreated && !cancelled && <div className="notice-success">Booking berhasil dibuat.</div>}
      {cancelled && <div className="notice-success">Booking dibatalkan, kuota sudah dikembalikan.</div>}
      {rescheduledFrom && !cancelled && (
        <div className="notice-success">Jadwal berhasil dipindah. Booking lama {rescheduledFrom} sudah dibatalkan.</div>
      )}

      <h1>Detail Booking</h1>
      <div className="card detail">
        <p className="muted">Kode booking</p>
        <p className="detail-code">{b.booking_code}</p>
        <StatusBadge status={b.status} />

        <dl className="summary">
          <dt>Layanan</dt>
          <dd>{b.service_name}</dd>
          <dt>Tanggal</dt>
          <dd>{formatTanggal(b.booking_date)}</dd>
          <dt>Nomor urut</dt>
          <dd>{b.seq_no}</dd>
          <dt>Harga</dt>
          <dd>{formatRupiah(b.price)}</dd>
          <dt>Dibuat</dt>
          <dd>{formatWaktu(b.created_at)}</dd>
        </dl>
      </div>

      {cancelError && <ErrorBox message={cancelError} />}

      <div className="actions">
        <Link to="/bookings" className="btn btn-secondary">
          Lihat riwayat
        </Link>
        {canCancel && (
          <button type="button" className="btn btn-danger-outline" onClick={() => setShowDialog(true)}>
            Batalkan booking
          </button>
        )}
        <Link to="/booking" className="btn btn-primary">
          Booking lagi
        </Link>
      </div>

      {showDialog && (
        <CancelDialog
          booking={b}
          cancelling={cancelling}
          onClose={() => setShowDialog(false)}
          onCancel={handleCancel}
          onRescheduled={handleRescheduled}
        />
      )}
    </section>
  )
}
