import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "^/(healthz|queue|matches|leaderboard|debug)": "http://localhost:8080"
    }
  }
});
