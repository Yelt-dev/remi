import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  build: {
    // Go embeds this folder into the binary (remi-server/main.go, go:embed).
    outDir: '../remi-server/web',
    emptyOutDir: true,
    // One screen, loaded once: a single ~180 KB gzip bundle (mostly Naive UI)
    // beats splitting. See docs/ARCHITECTURE.md.
    chunkSizeWarningLimit: 800,
  },
  // Dev: `go run .` in remi-server (:8000) + `pnpm dev` here (:5173).
  server: { proxy: { '/api': 'http://localhost:8000' } },
})
