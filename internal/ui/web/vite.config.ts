import { readdir, readFile, stat, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { promisify } from 'node:util'
import { constants, gzip } from 'node:zlib'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// The first page may load this much JavaScript (gzip). The build fails above it.
const FIRST_LOAD_LIMIT_KB = 180

// Writes a .gz next to each asset, so the gateway never compresses anything itself. index.html has
// none: the gateway writes a new nonce into it for each response.
const precompress = {
  name: 'precompress',
  apply: 'build' as const,
  async writeBundle({ dir = '' }: { dir?: string }) {
    const names = await readdir(dir, { recursive: true })
    await Promise.all(
      names
        .filter((name) => /\.(js|css|svg)$/.test(name))
        .map(async (name) => {
          const file = path.join(dir, name)
          const level = constants.Z_BEST_COMPRESSION
          await writeFile(`${file}.gz`, await promisify(gzip)(await readFile(file), { level }))
        }),
    )
    const page = await readFile(path.join(dir, 'index.html'), 'utf8')
    const first = [...page.matchAll(/\/ui\/(assets\/[^"]+\.js)"/g)].map(([, name = '']) => name)
    const sizes = await Promise.all(
      first.map(async (name) => (await stat(path.join(dir, `${name}.gz`))).size),
    )
    const total = sizes.reduce((sum, size) => sum + size, 0) / 1000
    if (total > FIRST_LOAD_LIMIT_KB) {
      throw new Error(
        `first load is ${total.toFixed(0)} kB, limit ${String(FIRST_LOAD_LIMIT_KB)} kB`,
      )
    }
  },
}

// sonner adds its CSS with a <style> tag, which the content security policy refuses. index.css
// imports the same CSS as a file, so the call is removed here.
const sonnerWithoutStyleTag = {
  name: 'sonner-without-style-tag',
  apply: 'build' as const,
  transform(code: string, id: string) {
    if (!/sonner[\\/]dist[\\/]index\.mjs/.test(id)) return null
    const next = code.replace(/^__insertCSS\(.*\);?$/m, '')
    if (next === code) throw new Error('sonner changed how it adds its CSS: check vite.config.ts')
    return { code: next, map: null }
  },
}

// Builds into ../dist, which the Go package embeds. In dev, API calls go to the gateway.
export default defineConfig({
  base: '/ui/', // the same as Path in internal/ui/ui.go
  html: { cspNonce: '__CSP_NONCE__' }, // replaced per response in internal/ui/ui.go
  plugins: [react(), tailwindcss(), sonnerWithoutStyleTag, precompress],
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
