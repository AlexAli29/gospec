import { chromium, firefox, webkit } from '@playwright/test'
import { build, preview } from 'vite'
import { mkdtempSync, rmSync, readFileSync, writeFileSync, copyFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { execFileSync, spawn } from 'node:child_process'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'

process.chdir(import.meta.dirname)
const root = mkdtempSync(resolve('run-'))
const file = root + '/api.json'
const run = (cmd, ...args) => execFileSync(cmd, args, { stdio: 'inherit', timeout: 120000 })
try {
  run(
    'go',
    '-C',
    '../../..',
    'run',
    './cmd/gospec',
    'generate',
    '-packages',
    './testdata/browser,./testdata/transport',
    '-strict',
    '-o',
    file,
  )
  const doc = await parser.validate(file, { resolve: { external: false } })
  assert.equal(Object.keys(doc.paths).length, 5)
  assert.deepEqual(doc.paths['/private'].get.security, [{ Bearer: [] }])
  run('go', '-C', '../../..', 'build', '-o', root + '/server', './testdata/browser')
  const child = spawn(root + '/server', [], { stdio: ['ignore', 'pipe', 'inherit'] })
  const closed = once(child, 'close')
  try {
    const lines = createInterface({ input: child.stdout })
    const [url] = await once(lines, 'line', { signal: AbortSignal.timeout(10000) })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    Object.assign(process.env, {
      SPEC: file,
      BASE_URL: url,
      OUTPUT: root + '/client.ts',
      CLIENT: 'fetch',
    })
    run('../node_modules/.bin/orval', '--config', '../orval.config.mjs')
    assert.doesNotMatch(
      readFileSync(root + '/client.ts', 'utf8'),
      /@ts-(ignore|nocheck)|\bas\s+(?:any|unknown\s+as)\b/,
    )
    copyFileSync('transfers.ts', root + '/transfers.ts')
    writeFileSync(
      root + '/index.html',
      '<!doctype html><title>Transfers</title><link rel="icon" href="data:,"><body><script type="module" src="/transfers.ts"></script></body>',
    )
    writeFileSync(
      root + '/tsconfig.json',
      JSON.stringify({
        compilerOptions: {
          strict: true,
          strictNullChecks: true,
          exactOptionalPropertyTypes: true,
          noUncheckedIndexedAccess: true,
          skipLibCheck: false,
          types: [],
          module: 'ESNext',
          target: 'ES2022',
          moduleResolution: 'Bundler',
        },
      }),
    )
    run('../node_modules/.bin/tsc', '--noEmit', '-p', root)
    await build({ root, build: { target: 'esnext' } })
    const ui = await preview({ root, preview: { host: '127.0.0.1', port: 0 } })
    try {
      for (const engine of process.env.ALL_BROWSERS === '1'
        ? [chromium, firefox, webkit]
        : [chromium]) {
        const browser = await engine.launch(
          engine === chromium ? { executablePath: process.env.CHROMIUM } : {},
        )
        const events = []
        const capture = (line) => events.push(line)
        lines.on('line', capture)
        try {
          const page = await browser.newPage()
          const errors = []
          page.on('pageerror', (e) => errors.push(e.message))
          page.on('console', (m) => {
            if (m.type() === 'error') errors.push(m.text())
          })
          await page.goto(ui.resolvedUrls.local[0], { waitUntil: 'domcontentloaded' })
          const wait = async (event) => {
            for (let i = 0; i < 300 && !events.includes(event) && !errors.length; i++)
              await new Promise((r) => setTimeout(r, 50))
            assert.deepEqual(errors, [])
            assert.ok(events.includes(event), event + ' missing ' + events.join(','))
          }
          await wait('waiting')
          assert.ok(events.includes('preflight'))
          await page.getByRole('button', { name: 'Cancel' }).click()
          await page.getByText('Canceled').waitFor({ timeout: 5000 })
          await wait('canceled')
          assert.ok(!events.includes('timeout'))
          console.log(
            'PASS query, CORS, bearer, files, partial download, cancellation',
            engine.name(),
            browser.version(),
          )
        } finally {
          lines.off('line', capture)
          await browser.close()
        }
      }
    } finally {
      await ui.close()
    }
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(root, { recursive: true })
}
