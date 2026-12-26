import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  publicDir: false,
  resolve: {
    alias: {
      '@packages': fileURLToPath(new URL('./packages', import.meta.url)),
      '@admin': fileURLToPath(new URL('./packages/admin/resources/views', import.meta.url))
    }
  },
  build: {
    outDir: 'public/build',
    rolldownOptions: {
      input: 'packages/admin/resources/views/main.jsx',
      output: { entryFileNames: 'admin.js', assetFileNames: 'admin.[ext]' }
    }
  }
})
