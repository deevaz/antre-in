import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Semua request ke /api diterusin ke backend Go di port 8080.
// Jadi di kode React cukup panggil "/api/..." tanpa nulis alamat backend.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
