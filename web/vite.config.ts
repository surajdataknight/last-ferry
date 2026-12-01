import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// the page is built into the Go package that embeds it
export default defineConfig({
  plugins: [svelte()],
  build: {
    outDir: '../internal/web/dist',
    emptyOutDir: true,
    reportCompressedSize: false,
  },
})
