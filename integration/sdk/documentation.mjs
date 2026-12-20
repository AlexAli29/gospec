import { chromium, firefox, webkit } from '@playwright/test'
import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import { mkdtempSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'

process.chdir(import.meta.dirname)
const root = mkdtempSync(resolve('run-'))
try {
  execFileSync('go', ['-C', '../..', 'build', '-o', root + '/gospec', './cmd/gospec'])
  const app = spawn(
    root + '/gospec',
    ['serve', '-dir', '../gin', '-addr', '127.0.0.1:0', '-format', 'yaml', '-strict'],
    { stdio: ['ignore', 'ignore', 'pipe'] },
  )
  const closed = once(app, 'close')
  try {
    const [url] = await once(createInterface({ input: app.stderr }), 'line', {
      signal: AbortSignal.timeout(30000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    const spec = await fetch(url + '/spec')
    assert.equal(spec.headers.get('content-type'), 'application/yaml')
    assert.match(await spec.text(), /openapi: 3.1.2/)
    for (const engine of process.env.ALL_BROWSERS === '1'
      ? [chromium, firefox, webkit]
      : [chromium]) {
      const browser = await engine.launch(
        engine === chromium ? { executablePath: process.env.CHROMIUM } : {},
      )
      try {
        const page = await browser.newPage()
        const issues = []
        page.on('pageerror', (error) => issues.push(error.message))
        page.on('console', (m) => {
          if (m.type() === 'error') issues.push(m.text())
        })
        page.on('request', (req) => {
          if (!req.url().startsWith(url + '/')) issues.push(req.url())
        })
        for (const width of [1440, 1024, 768, 320]) {
          await page.setViewportSize({ width, height: 840 })
          await page.goto(url)
          await page.getByRole('heading', { name: 'getApiV1Items', exact: true }).waitFor()
          assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
          if (process.env.DOC_PREVIEW && engine === chromium)
            await page.screenshot({
              path: resolve(process.env.DOC_PREVIEW, 'view-' + width + '.png'),
            })
          await page.keyboard.press('/')
          const filter = page.getByRole('searchbox')
          await filter.fill('nomatch')
          await page.getByText('No matching names or paths.').waitFor()
          await filter.fill('post')
          await page.keyboard.press('Enter')
          await page.getByRole('heading', { name: 'Create a new item.' }).waitFor()
          await page
            .locator('main a')
            .getByText('Create', { exact: true })
            .or(page.locator('main a').filter({ hasText: /^Create$/ }))
            .first()
            .click()
          await page.getByRole('heading', { name: 'Create', exact: true }).waitFor()
          await page.getByText('Display name.').first().waitFor()
          await page.getByRole('button', { name: 'Copy' }).click()
          await page.getByRole('button', { name: /Copied|Selected/ }).waitFor()
          await page.goBack()
          await page.getByRole('heading', { name: 'Create a new item.' }).waitFor()
          assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
          assert.deepEqual(issues, [])
          console.log('PASS local documentation', engine.name(), width)
        }
        await page.getByRole('link', { name: 'Swagger UI' }).click()
        await page.locator('.swagger-ui .opblock').first().waitFor()
        assert.equal(await page.locator('.opblock').count(), 5)
        await page.locator('.opblock-post .opblock-summary-control').click()
        await page.locator('.opblock-post .responses-table').waitFor()
        assert.equal(await page.locator('.try-out__btn').count(), 0)
        assert.deepEqual(issues, [])
        console.log('PASS read-only CLI Swagger UI', engine.name())
      } finally {
        await browser.close()
      }
    }
  } finally {
    app.kill('SIGTERM')
    const [status] = await closed
    assert.equal(status, 0)
  }
} finally {
  rmSync(root, { recursive: true })
}
