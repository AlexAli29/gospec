// Exercise the compiled application from an empty directory with no Go tools,
// source tree, CDN, secondary listener or separate documentation process.
import { chromium, firefox, webkit } from '@playwright/test'
import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'

process.chdir(import.meta.dirname)
const example = 'examples/swaggerui'
const assets = 'extended/node_modules/swagger-ui-dist/'
const files = [
  'swagger-ui-bundle.js',
  'swagger-ui.css',
  'LICENSE',
  'NOTICE',
  'swagger-ui-bundle.js.LICENSE.txt',
]
for (const file of files) {
  const source = readFileSync(assets + file)
  // The upstream notices contain four comment lines with trailing spaces.
  const expected = file.endsWith('.LICENSE.txt')
    ? Buffer.from(source.toString().replace(/[ \t]+$/gm, ''))
    : source
  assert.deepEqual(readFileSync('../../swaggerui/assets/' + file), expected, file)
}
const work = mkdtempSync(resolve('run-'))
const spec = readFileSync('../../' + example + '/openapi.json')
const go = (...args) => execFileSync('go', ['-C', '../..', ...args])
try {
  assert.deepEqual(
    go('run', './cmd/gospec', 'generate', '-dir', example, '-strict', '-o', '-'),
    spec,
  )
  go('build', '-o', work + '/app', './' + example)
  const app = spawn(work + '/app', ['-addr', '127.0.0.1:0'], {
    cwd: work,
    env: { PATH: '' },
    stdio: ['ignore', 'pipe', 'inherit'],
  })
  const closed = once(app, 'close')
  try {
    const [docs] = await once(createInterface({ input: app.stdout }), 'line', {
      signal: AbortSignal.timeout(15000),
    })
    assert.match(docs, /^http:\/\/127\.0\.0\.1:\d+\/docs\/$/)
    const { origin } = new URL(docs)
    const document = await fetch(origin + '/openapi.json')
    assert.equal(document.status, 200)
    assert.deepEqual(Buffer.from(await document.arrayBuffer()), spec)
    for (const engine of process.env.ALL_BROWSERS === '1'
      ? [chromium, firefox, webkit]
      : [chromium]) {
      const browser = await engine.launch(
        engine === chromium ? { executablePath: process.env.CHROMIUM } : {},
      )
      try {
        const page = await browser.newPage()
        page.setDefaultTimeout(15000)
        const issues = []
        page.on('pageerror', (error) => issues.push(error.message))
        page.on('console', (msg) => {
          if (msg.type() === 'error') issues.push(msg.text())
        })
        await page.route('**/*', (route) => {
          const request = new URL(route.request().url())
          if (request.origin === origin && request.pathname !== '/unexpected')
            return route.continue()
          issues.push(request.href)
          return route.abort()
        })
        for (const width of [1440, 320]) {
          await page.setViewportSize({ width, height: 840 })
          await page.goto(docs + '?url=/unexpected&configUrl=/unexpected')
          await page.locator('.swagger-ui .opblock-get .opblock-summary-control').click()
          await page.locator('.try-out__btn').click()
          await page.locator('.parameters input[type=text]').fill('Ada')
          const reply = page.waitForResponse(origin + '/hello/Ada')
          await page.locator('.execute').click()
          const response = await reply
          assert.equal(response.status(), 200)
          assert.deepEqual(await response.json(), { message: 'Hello, Ada!' })
          await page
            .locator('.live-responses-table')
            .getByText(/Hello, Ada!/)
            .first()
            .waitFor()
          assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
          assert.deepEqual(issues, [])
          console.log('PASS embedded Swagger UI and live GET', engine.name(), width)
        }
      } finally {
        await browser.close()
      }
    }
  } finally {
    app.kill('SIGTERM')
    await closed
  }
} finally {
  rmSync(work, { recursive: true })
}
