import { useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { ErrorBox } from '../components/StatusView'

export default function Register() {
  const { register, isLoggedIn } = useAuth()
  const navigate = useNavigate()

  const [form, setForm] = useState({ name: '', email: '', phone: '', password: '', confirm: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  if (isLoggedIn) return <Navigate to="/" replace />

  function handleChange(e) {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  async function handleSubmit(e) {
    e.preventDefault()
    if (form.password !== form.confirm) {
      setError('Konfirmasi password tidak sama.')
      return
    }

    setLoading(true)
    setError(null)
    try {
      await register({ name: form.name, email: form.email, phone: form.phone, password: form.password })
      navigate('/')
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <section className="section narrow">
      <h1>Daftar Member</h1>
      <form className="card form" onSubmit={handleSubmit}>
        <label htmlFor="name">Nama lengkap</label>
        <input id="name" name="name" required value={form.name} onChange={handleChange} />

        <label htmlFor="email">Email</label>
        <input id="email" name="email" type="email" required value={form.email} onChange={handleChange} />

        <label htmlFor="phone">No. HP (opsional)</label>
        <input id="phone" name="phone" type="tel" value={form.phone} onChange={handleChange} />

        <label htmlFor="password">Password (minimal 8 karakter)</label>
        <input
          id="password"
          name="password"
          type="password"
          required
          minLength={8}
          value={form.password}
          onChange={handleChange}
        />

        <label htmlFor="confirm">Ulangi password</label>
        <input id="confirm" name="confirm" type="password" required value={form.confirm} onChange={handleChange} />

        {error && <ErrorBox message={error} />}

        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Memproses...' : 'Daftar'}
        </button>
        <p className="muted form-footer">
          Sudah punya akun? <Link to="/login">Masuk</Link>
        </p>
      </form>
    </section>
  )
}
