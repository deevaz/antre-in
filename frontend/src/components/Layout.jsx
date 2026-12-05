import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'

export default function Layout() {
  const { isLoggedIn, member, logout } = useAuth()
  const navigate = useNavigate()

  async function handleLogout() {
    await logout()
    navigate('/login')
  }

  return (
    <>
      <header className="header">
        <div className="container header-inner">
          <Link to="/" className="brand">
            Booking Member
          </Link>
          <nav className="nav">
            <NavLink to="/" end>
              Beranda
            </NavLink>
            <NavLink to="/booking">Booking</NavLink>
            <NavLink to="/bookings">Riwayat</NavLink>
          </nav>
          <div className="account">
            {isLoggedIn ? (
              <>
                <span className="account-name">{member.name}</span>
                <button type="button" className="btn btn-secondary btn-small" onClick={handleLogout}>
                  Keluar
                </button>
              </>
            ) : (
              <Link to="/login" className="btn btn-primary btn-small">
                Masuk
              </Link>
            )}
          </div>
        </div>
      </header>
      <main className="container main">
        <Outlet />
      </main>
    </>
  )
}
