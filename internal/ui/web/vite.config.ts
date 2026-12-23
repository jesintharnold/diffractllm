import { readdir, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { promisify } from 'node:util'
import { constants, gzip } from 'node:zlib'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// Writes a .gz next to each text file, so the gateway never compresses anything itself.
const precompress = {
  name: 'precompress',
  apply: 'build' as const,
  async writeBundle({ dir = '' }: { dir?: string }) {
    const names = await readdir(dir, { recursive: true })
    await Promise.all(
      names
        .filter((name) => /\.(html|js|css|svg)$/.test(name))
        .map(async (name) => {
          const file = path.join(dir, name)
          const level = constants.Z_BEST_COMPRESSION
          await writeFile(`${file}.gz`, await promisify(gzip)(await readFile(file), { level }))
        }),
    )
  },
}

// Builds into ../dist, which the Go package embeds. In dev, API calls go to the gateway.
export default defineConfig({
  base: '/ui/', // the same as Path in internal/ui/ui.go
  plugins: [react(), tailwindcss(), precompress],
  resolve: {
    alias: { '@': path.resolve(import.meta.dirname, './src') },
  },
  server: {
    proxy: {
      '/v1': 'http://localhost:8085',
      '/ready': 'http://localhost:8085',
    },
  },
  build: {
    outDir: '../dist',
    emptyOutDir: true,
  },
  test: {
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
  },
})
