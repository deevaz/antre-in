const BASE_URL = import.meta.env.VITE_API_URL ?? ''
const STORAGE_KEY = 'booking_auth'

export function getSavedAuth() {
  const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) || 'null')
  if (saved && new Date(saved.expires_at) > new Date()) return saved
  return null
}

export function saveAuth(auth) {
  if (auth) localStorage.setItem(STORAGE_KEY, JSON.stringify(auth))
  else localStorage.removeItem(STORAGE_KEY)
}

// backend selalu balikin { success, data, error }
async function request(path, options = {}) {
  const token = getSavedAuth()?.token
  const headers = { 'Content-Type': 'application/json' }
  if (token) headers.Authorization = `Bearer ${token}`

  let res
  try {
    res = await fetch(BASE_URL + path, { ...options, headers })
  } catch {
    throw new Error('Tidak bisa terhubung ke server.')
  }

  const body = await res.json().catch(() => null)
  if (!body) throw new Error('Tidak bisa terhubung ke server.')

  // token kedaluwarsa -> logout lalu ke halaman login
  if (res.status === 401 && token) {
    saveAuth(null)
    window.location.href = '/login'
  }

  if (!body.success) throw new Error(body.error)
  return body.data
}

export const login = (data) => request('/api/auth/login', { method: 'POST', body: JSON.stringify(data) })
export const register = (data) => request('/api/auth/register', { method: 'POST', body: JSON.stringify(data) })
export const logout = () => request('/api/auth/logout', { method: 'POST' })
export const getMember = () => request('/api/members/me')

export const getServices = (date) => request(`/api/services?date=${date}`)
export const getBookings = () => request('/api/bookings')
export const getBooking = (id) => request(`/api/bookings/${id}`)
export const createBooking = (data) => request('/api/bookings', { method: 'POST', body: JSON.stringify(data) })
export const cancelBooking = (id) => request(`/api/bookings/${id}/cancel`, { method: 'PATCH' })
export const rescheduleBooking = (id, date) =>
  request(`/api/bookings/${id}/reschedule`, { method: 'PATCH', body: JSON.stringify({ booking_date: date }) })
