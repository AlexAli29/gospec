import { chromium } from '@playwright/test'
import { build, preview } from 'vite'
import assert from 'node:assert/strict'
import { writeFileSync } from 'node:fs'

export async function browserCheck(root, url, entry, plugins = [], completion) {
  writeFileSync(
    root + '/index.html',
    `<!doctype html><title>Items</title><link rel="icon" href="data:,"><body><items-app></items-app><script type="module" src="/${entry}"></script></body>`,
  )
  await build({ root, plugins, build: { target: 'esnext' } })
  const server = await preview({
    root,
    preview: {
      port: 0,
      host: '127.0.0.1',
      proxy: completion ? { '/values': url, '/events': url } : { '/api': url },
    },
  })
  try {
    const browser = await chromium.launch({ executablePath: process.env.CHROMIUM })
    try {
      const page = await browser.newPage()
      page.setDefaultTimeout(10000)
      const errors = [],
        statuses = []
      page.on('pageerror', (e) => errors.push(e.message))
      page.on('console', (m) => {
        if (m.type() === 'error') errors.push(m.text())
      })
      page.on('response', (r) => {
        if (r.status() >= 400) statuses.push(r.status())
      })
      await page.goto(server.resolvedUrls.local[0])
      if (completion) {
        await page.getByText(completion, { exact: true }).waitFor()
        assert.deepEqual(statuses, [])
        assert.deepEqual(errors, [])
        console.log('Chromium', browser.version(), completion)
        return
      }
      await page.getByText('Page 3').waitFor()
      for (const name of ['client', '']) {
        await page.getByRole('textbox').fill(name)
        await page.getByRole('button').click()
        await page.getByText(name || 'name required', { exact: true }).waitFor()
      }
      assert.deepEqual(statuses, [400, 404, 400])
      assert.deepEqual(
        errors,
        statuses.map(
          (s) =>
            'Failed to load resource: the server responded with a status of ' +
            (s === 400 ? '400 (Bad Request)' : '404 (Not Found)'),
        ),
      )
      console.log('Chromium', browser.version())
    } finally {
      await browser.close()
    }
  } finally {
    await server.close()
  }
}
