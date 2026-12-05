import { Link } from 'react-router-dom'
import { getBookings } from '../api'
import StatusBadge from '../components/StatusBadge'
import { Empty, ErrorBox, Loading } from '../components/StatusView'
import { formatTanggal } from '../format'
import { useApi } from '../hooks/useApi'

export default function BookingList() {
  const { data: bookings, error, loading, reload } = useApi(getBookings, [])

  let content
  if (loading) {
    content = <Loading text="Memuat riwayat..." />
  } else if (error) {
    content = <ErrorBox message={error} onRetry={reload} />
  } else if (bookings.length === 0) {
    content = <Empty message="Belum ada booking." actionTo="/booking" actionLabel="Buat booking" />
  } else {
    content = (
      <ul className="booking-list">
        {bookings.map((b) => (
          <li key={b.id}>
            <Link to={`/bookings/${b.id}`} className="card booking-item">
              <div>
                <p className="booking-code">{b.booking_code}</p>
                <p className="muted">
                  {b.service_name} &middot; {formatTanggal(b.booking_date)}
                </p>
              </div>
              <StatusBadge status={b.status} />
            </Link>
          </li>
        ))}
      </ul>
    )
  }

  return (
    <section className="section">
      <h1>Riwayat Booking</h1>
      {content}
    </section>
  )
}
