import { createContext, useContext, useState } from 'react'
import * as api from '../api'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [auth, setAuth] = useState(api.getSavedAuth())

  function save(data) {
    api.saveAuth(data)
    setAuth(data)
  }

  async function login(email, password) {
    save(await api.login({ email, password }))
  }

  async function register(data) {
    save(await api.register(data))
  }

  async function logout() {
    await api.logout().catch(() => {})
    save(null)
  }

  const value = { member: auth?.member, isLoggedIn: !!auth, login, register, logout }
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth() {
  return useContext(AuthContext)
}
