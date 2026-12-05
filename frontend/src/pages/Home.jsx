import { Link } from 'react-router-dom'
import { getMember, getServices } from '../api'
import { useAuth } from '../auth/AuthContext'
import { Empty, ErrorBox, Loading } from '../components/StatusView'
import { formatRupiah, formatTanggal, todayString } from '../format'
import { useApi } from '../hooks/useApi'

export default function Home() {
  const { isLoggedIn, member } = useAuth()
  const today = todayString()

  return (
    <>
      <section className="section">
        <h1>Halo{isLoggedIn ? `, ${member.name}` : ''}</h1>
        {isLoggedIn ? <Profile /> : <GuestCard />}
      </section>

      <section className="section">
        <h2>Layanan hari ini</h2>
        <p className="muted">{formatTanggal(today)}</p>
        <ServiceList date={today} />
      </section>
    </>
  )
}

function GuestCard() {
  return (
    <div className="card guest">
      <p>Masuk atau daftar sebagai member untuk mulai booking layanan.</p>
      <div className="guest-actions">
        <Link to="/login" className="btn btn-primary">
          Masuk
        </Link>
        <Link to="/register" className="btn btn-secondary">
          Daftar
        </Link>
      </div>
    </div>
  )
}

function Profile() {
  const { data: member, error, loading, reload } = useApi(getMember, [])

  if (loading) return <Loading text="Memuat profil..." />
  if (error) return <ErrorBox message={error} onRetry={reload} />

  return (
    <div className="card profile">
      <div className="avatar">{member.name.charAt(0)}</div>
      <dl className="profile-info">
        <dt>Nama</dt>
        <dd>{member.name}</dd>
        <dt>Email</dt>
        <dd>{member.email}</dd>
        <dt>No. HP</dt>
        <dd>{member.phone || '-'}</dd>
      </dl>
    </div>
  )
}

function ServiceList({ date }) {
  const { data: services, error, loading, reload } = useApi(() => getServices(date), [date])

  if (loading) return <Loading text="Memuat layanan..." />
  if (error) return <ErrorBox message={error} onRetry={reload} />
  if (services.length === 0) return <Empty message="Belum ada layanan." />

  return (
    <ul className="service-grid">
      {services.map((s) => (
        <li key={s.id} className="card service">
          <div className="service-head">
            <h3>{s.name}</h3>
            <span className="code">{s.code}</span>
          </div>
          <p className="price">{formatRupiah(s.price)}</p>
          {s.remaining_quota > 0 ? (
            <p className="quota">
              Sisa kuota: {s.remaining_quota} dari {s.daily_quota}
            </p>
          ) : (
            <p className="quota quota-full">Kuota hari ini habis</p>
          )}
          <Link to={`/booking?service=${s.id}`} className="btn btn-primary">
            Booking
          </Link>
        </li>
      ))}
    </ul>
  )
}
