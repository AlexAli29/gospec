import { chromium, firefox, webkit } from '@playwright/test'
import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { mkdtempSync, copyFileSync, readFileSync, writeFileSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import { createInterface } from 'node:readline'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'

process.chdir(import.meta.dirname)
const run = (file, ...args) => execFileSync(file, args, { timeout: 120000, stdio: 'inherit' })
const work = mkdtempSync(resolve('run-'))
const spec = work + '/groups.json'
const client = work + '/group.ts'
const server = work + '/server'
const bin = (name) => resolve('node_modules/.bin', name)
try {
  run(
    'go',
    '-C',
    '../..',
    'run',
    './cmd/gospec',
    'generate',
    '-strict',
    '-dir',
    'examples/groups',
    '-o',
    spec,
  )
  await parser.validate(spec, { resolve: { external: false } })
  assert.ok(
    JSON.parse(readFileSync(spec)).components.schemas.ProductGroupOutput.properties.children.anyOf,
  )
  copyFileSync('groups.tsx', work + '/groups.tsx')
  writeFileSync(
    work + '/index.html',
    '<!doctype html><title>Product groups</title><link rel="icon" href="data:,"><div id="root"></div><script type="module" src="/groups.tsx"></script>',
  )
  writeFileSync(
    work + '/tsconfig.json',
    JSON.stringify({
      compilerOptions: {
        target: 'ES2022',
        module: 'ESNext',
        moduleResolution: 'Bundler',
        jsx: 'react-jsx',
        strict: true,
        strictNullChecks: true,
        exactOptionalPropertyTypes: true,
        noUncheckedIndexedAccess: true,
        skipLibCheck: false,
        types: [],
      },
    }),
  )
  let stable
  for (const tags of ['', 'archive']) {
    writeFileSync(
      spec,
      execFileSync('go', ['-C', '../../examples/group-tool', 'run', '.', '-tags', tags]),
    )
    await parser.validate(spec, { resolve: { external: false } })
    Object.assign(process.env, { BASE_URL: '', OUTPUT: client, CLIENT: 'react-query', SPEC: spec })
    run(bin('orval'), '--config', 'orval.config.mjs')
    run(bin('tsc'), '--noEmit', '-p', work)
    const text = readFileSync(client, 'utf8')
    const api = text.match(
      /export interface ProductGroup(Input|Output) \{[^}]+\}|export const (usePostGroups|getPostGroupsMutationKey).*$/gm,
    )
    assert.equal(api.length, 4)
    if (stable) assert.deepEqual(api, stable)
    stable = api
  }
  run(bin('vite'), 'build', work)
  run('go', '-C', '../../examples/groups', 'build', '-tags', 'archive', '-o', server, '.')
  const child = spawn(server, [], {
    stdio: ['ignore', 'pipe', 'inherit'],
    env: { ...process.env, WEB_DIST: work + '/dist' },
  })
  const closed = once(child, 'close')
  try {
    const [url] = await once(createInterface({ input: child.stdout }), 'line', {
      signal: AbortSignal.timeout(10000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    for (const engine of process.env.ALL_BROWSERS === '1'
      ? [chromium, firefox, webkit]
      : [chromium]) {
      const browser = await engine.launch(
        engine === chromium ? { executablePath: process.env.CHROMIUM } : {},
      )
      try {
        const page = await browser.newPage()
        const errors = []
        page.on('pageerror', (e) => errors.push(e.message))
        page.on('console', (m) => {
          if (m.type() === 'error') errors.push(m.text())
        })
        await page.goto(url)
        const create = page.getByRole('button')
        await create.click()
        await page.getByText('alpha · 0 children · root').waitFor()
        await page.getByRole('textbox').fill('')
        const bad = page.waitForResponse((r) => r.url() === url + '/groups' && r.status() === 400)
        await create.click()
        await bad
        await page.getByText('id required').waitFor()
        assert.deepEqual(
          errors,
          engine !== firefox
            ? ['Failed to load resource: the server responded with a status of 400 (Bad Request)']
            : [],
        )
        console.log('PASS groups React', engine.name(), browser.version())
      } finally {
        await browser.close()
      }
    }
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(work, { recursive: true })
}
