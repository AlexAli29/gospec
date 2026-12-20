// Render the actual document in each standalone distribution. Only loopback
// requests are allowed, including scripts, fonts, styles, and spec loading.
import { chromium } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { once } from 'node:events'
import assert from 'node:assert/strict'

process.chdir(import.meta.dirname)
const spec = execFileSync('go', [
  '-C',
  '../../..',
  'run',
  './cmd/gospec',
  'generate',
  '-dir',
  'integration/gin',
  '-strict',
  '-o',
  '-',
])
const target = JSON.parse(spec)
const uis = [
  [
    'Swagger UI',
    'swagger-ui-dist/swagger-ui-bundle.js',
    'SwaggerUIBundle({spec, dom_id:"#doc",validatorUrl:null,docExpansion:"full"})',
  ],
  [
    'Redoc',
    'redoc/bundles/redoc.standalone.js',
    'const {init}=await import("/bundle.js");init(spec,{disableSearch:true},document.getElementById("doc"))',
  ],
  [
    'Scalar',
    '@scalar/api-reference/dist/browser/standalone.js',
    'Scalar.createApiReference("#doc",{content:spec,withDefaultFonts:false,telemetry:false,showDeveloperTools:"never",hideClientButton:true})',
  ],
]
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM })
try {
  for (const [name, file, setup] of uis) {
    const bundle = readFileSync('node_modules/' + file)
    const server = createServer((req, res) => {
      if (req.url === '/bundle.js') {
        res.setHeader('Content-Type', 'text/javascript')
        res.end(bundle)
        return
      }
      if (req.url === '/spec') {
        res.setHeader('Content-Type', 'application/json')
        res.end(spec)
        return
      }
      if (req.url !== '/') {
        res.writeHead(404)
        res.end()
        return
      }
      res.setHeader('Content-Type', 'text/html; charset=utf-8')
      res.end(`<!doctype html><html><head><title>GoSpec</title><link rel="icon" href="data:,"></head>
    <body><div id="doc"></div>${name === 'Redoc' ? '' : '<script src="/bundle.js"></script>'}
    <script type="module">const spec=await (await fetch('/spec')).json();${setup}</script></body></html>`)
    })
    server.listen(0, '127.0.0.1')
    await once(server, 'listening')
    const url = 'http://127.0.0.1:' + server.address().port
    const page = await browser.newPage()
    const errors = []
    page.on('pageerror', (e) => errors.push(e.message))
    page.on('console', (m) => {
      if (m.type() === 'error') errors.push(m.text())
    })
    await page.route('**/*', (route) => {
      if (
        route
          .request()
          .url()
          .startsWith(url + '/')
      )
        return route.continue()
      // Redoc 3 embeds a CDN logo URL, independent of the API document. Decline
      // this decorative image locally and fail every other non-loopback request.
      if (
        name === 'Redoc' &&
        route.request().resourceType() === 'image' &&
        /^https:\/\/cdn\.redoc\.ly\/redoc\/logo-mini(-full)?\.svg$/.test(route.request().url())
      ) {
        console.log('Offline mode declined Redoc logo', route.request().url())
        return route.fulfill({ status: 204 })
      }
      errors.push('External request ' + route.request().url().split('?')[0])
      return route.abort()
    })
    try {
      await page.goto(url)
      await page.waitForFunction(
        (paths) => paths.every((p) => document.body.innerText.includes(p)),
        Object.keys(target.paths),
        { timeout: 20000 },
      )
      const text = (await page.locator('#doc').innerText()).toUpperCase()
      for (const method of ['GET', 'POST', 'PATCH', 'DELETE'])
        assert.ok(text.includes(method), name + ' ' + method)
      assert.deepEqual(errors, [])
      console.log('PASS', name, browser.version(), Object.keys(target.paths))
    } catch (e) {
      console.error(name, errors, (await page.locator('#doc').innerText()).slice(0, 480))
      throw e
    } finally {
      await page.close()
      server.closeAllConnections()
      server.close()
    }
  }
} finally {
  await browser.close()
}
