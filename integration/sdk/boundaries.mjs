import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import { mkdtempSync, rmSync, readFileSync, writeFileSync, copyFileSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'
import Ajv from 'ajv/dist/2020.js'
import formats from 'ajv-formats'
import parser from '@apidevtools/swagger-parser'
process.chdir(import.meta.dirname)
const work = mkdtempSync(resolve('run-'))
const run = (cmd, ...args) => execFileSync(cmd, args, { timeout: 120000, stdio: 'inherit' })
try {
  const spec = work + '/api.json'
  run(
    'go',
    '-C',
    '../..',
    'run',
    './cmd/gospec',
    'generate',
    '-strict',
    '-dir',
    'testdata/boundaries',
    '-o',
    spec,
  )
  await parser.validate(spec, { resolve: { external: false } })
  const doc = JSON.parse(readFileSync(spec))
  const schema = doc.components.schemas.CatalogItem
  const ajv = new Ajv()
  formats(ajv)
  const verify = ajv.compile(schema)
  run('go', '-C', '../..', 'build', '-o', work + '/server', './testdata/boundaries')
  const child = spawn(work + '/server', [], { stdio: ['ignore', 'pipe', 'inherit'] })
  const closed = once(child, 'close')
  try {
    const [url] = await once(createInterface({ input: child.stdout }), 'line', {
      signal: AbortSignal.timeout(10000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    for (const value of ['absent', 'null', 'set']) {
      const body = await (await fetch(url + '/values?value=' + value)).json()
      const entry = body.data[0][0]
      assert.ok(verify(entry), JSON.stringify(verify.errors))
      for (const key of ['required', 'parent']) {
        const incomplete = { ...entry }
        delete incomplete[key]
        assert.ok(!verify(incomplete))
      }
      for (const patch of [
        { required: null },
        { note: null },
        { label: 1 },
        { signed: 1 },
        { unsigned: 1 },
        { 'x-extra': 0 },
        { occurred: '2023-02-29T12:00:00Z' },
      ])
        assert.ok(!verify({ ...entry, ...patch }))
    }
    const output = work + '/client.ts'
    Object.assign(process.env, { SPEC: spec, OUTPUT: output, BASE_URL: url, CLIENT: 'fetch' })
    run('node_modules/.bin/orval', '--config', 'orval.config.mjs')
    assert.doesNotMatch(
      readFileSync(output, 'utf8'),
      /@ts-(ignore|nocheck)|\bas\s+(?:any|unknown\s+as)\b/,
    )
    copyFileSync('boundaries.ts', work + '/consumer.ts')
    writeFileSync(
      work + '/tsconfig.json',
      JSON.stringify({
        compilerOptions: {
          module: 'ESNext',
          target: 'ES2022',
          moduleResolution: 'Bundler',
          types: [],
          strict: true,
          exactOptionalPropertyTypes: true,
          noUncheckedIndexedAccess: true,
          strictNullChecks: true,
          skipLibCheck: false,
        },
      }),
    )
    run('node_modules/.bin/tsc', '--noEmit', '-p', work)
    run(
      'node_modules/.bin/esbuild',
      work + '/consumer.ts',
      '--bundle',
      '--platform=node',
      '--format=esm',
      '--outfile=' + work + '/app.mjs',
    )
    run(process.execPath, work + '/app.mjs')
    console.log(
      'PASS presence, pointer depth, nested aliases, special keys, JS bounds and wire negatives',
    )
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(work, { recursive: true })
}
