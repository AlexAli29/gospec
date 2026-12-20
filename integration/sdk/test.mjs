import { createHash } from 'node:crypto'
import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { mkdtempSync, copyFileSync, readFileSync, writeFileSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import { createInterface } from 'node:readline'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'
import { checkModels } from './contract.mjs'
import { generate } from './generators.mjs'

process.chdir(import.meta.dirname)
const run = (cmd, ...args) => execFileSync(cmd, args, { stdio: 'inherit', timeout: 120000 })
const bin = (name) => resolve('node_modules/.bin', name)
const target = process.argv[2] ?? 'gin'
const profile = process.argv[3] ?? 'F01-fetch'
assert.match(target, /^[a-z0-9-]+$/)
const orvalAngular = profile === 'extra-angular'
const additional =
  orvalAngular ||
  /^F(06-client|06-zod|06-react-query|07-fetch|08-axios|09-angular|10-rtk|12-fetch)$/.test(profile)
assert.ok(
  additional ||
    [
      'F01-fetch',
      'F01-tags',
      'F02-axios',
      'F02-react-query',
      'F03-vue-query',
      'F03-zod',
      'F04-openapi-fetch',
      'F05-zod',
      'F05-sdk',
      'F05-tanstack',
      'F11-fetch',
      'F11-axios',
      'F11-modular-fetch',
      'F11-modular-axios',
    ].includes(profile),
)
const typed = profile === 'F04-openapi-fetch'
const axios = profile === 'F02-axios'
const zod = profile.endsWith('-zod')
const hey = profile.startsWith('F05-')
const swagger = profile.startsWith('F11-')
const external = swagger || (hey && !zod)
const hook = profile.endsWith('-query') || profile === 'F05-tanstack'
const entry =
  profile === 'F05-tanstack'
    ? 'hey-react.tsx'
    : profile === 'F02-react-query'
      ? 'react.tsx'
      : 'vue.ts'
const tags = profile === 'F01-tags'
const work = mkdtempSync(
  resolve(
    orvalAngular || profile.startsWith('F09')
      ? 'angular/run-'
      : profile.startsWith('F10')
        ? 'rtk/run-'
        : 'run-',
  ),
)
const spec = work + '/api.json'
const server = work + '/server'
const client = work + '/client.ts'
const consumer = work + '/consumer.ts'
try {
  run('go', '-C', '../' + target, 'build', '-o', server, '.')
  run(
    'go',
    '-C',
    '../..',
    'run',
    './cmd/gospec',
    'generate',
    '-strict',
    '-dir',
    'integration/' + target,
    '-o',
    spec,
  )
  const doc = JSON.parse(readFileSync(spec))
  console.log('Contract SHA256', createHash('sha256').update(readFileSync(spec)).digest('hex'))
  assert.equal(doc.openapi, '3.1.2')
  assert.deepEqual(Object.keys(doc.paths), ['/api/v1/items', '/api/v1/items/{id}'])
  assert.deepEqual(doc.components.schemas.Create.required, ['name'])
  if (process.env.GOSPEC_BREAKING_CONTROL === '1' && process.env.GOSPEC_SURFACE) {
    assert.deepEqual(doc.components.schemas.Item.required, ['identifier', 'name'])
    assert.equal(doc.components.schemas.Item.properties.id, undefined)
  } else assert.deepEqual(doc.components.schemas.Item.required, ['id', 'name'])
  await parser.validate(spec, { resolve: { external: false } })
  process.env.REDOCLY_TELEMETRY = 'off'
  run(bin('redocly'), 'lint', '--extends=spec', spec)
  const child = spawn(server, [], { stdio: ['ignore', 'pipe', 'inherit'] })
  const closed = once(child, 'close')
  try {
    const [url] = await once(createInterface({ input: child.stdout }), 'line', {
      signal: AbortSignal.timeout(10000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    if (additional) {
      await (await import('./extra.mjs')).extra({ profile, work, target, spec, url, run, bin })
    } else {
      Object.assign(process.env, {
        SPEC: spec,
        OUTPUT: client,
        BASE_URL: hook ? '' : url,
        CLIENT: hook ? profile.slice(4) : axios ? 'axios' : 'fetch',
        MODE: 'single',
      })
      if (external) {
        await generate(spec, work + '/generated', profile)
        if (swagger) {
          const module = profile.includes('modular') ? '' : '.api'
          const prop = profile.endsWith('axios') ? 'baseURL' : 'baseUrl'
          writeFileSync(
            work + '/config.ts',
            `import { Api } from './generated/Api.js'
export const api = new Api({${prop}:${JSON.stringify(url)}})${module}`,
          )
        } else
          writeFileSync(
            work + '/config.ts',
            'export const baseUrl=' + (hook ? 'location.origin' : JSON.stringify(url)),
          )
      } else if (typed) {
        run(bin('openapi-typescript'), spec, '-o', client)
        writeFileSync(work + '/config.ts', 'export const baseUrl=' + JSON.stringify(url))
      } else {
        if (tags) Object.assign(process.env, { MODE: 'tags', OUTPUT: work + '/api.ts' })
        run(bin('orval'), '--config', 'orval.config.mjs')
        if (tags) copyFileSync('tags.ts', client)
      }
      if (zod && hey) {
        await generate(spec, work + '/hey', profile)
        copyFileSync('hey-schemas.ts', work + '/schemas.ts')
        copyFileSync('zod-consumer.ts', work + '/zod-consumer.ts')
      } else if (zod) {
        Object.assign(process.env, { CLIENT: 'zod', OUTPUT: work + '/schemas.ts' })
        run(bin('orval'), '--config', 'orval.config.mjs')
        copyFileSync('zod-consumer.ts', work + '/zod-consumer.ts')
      }
      if (hook) copyFileSync(entry, work + '/' + entry)
      copyFileSync(
        swagger
          ? 'swagger-consumer.ts'
          : hey && !zod
            ? 'hey-consumer.ts'
            : typed
              ? 'typed.ts'
              : axios
                ? 'axios-consumer.ts'
                : 'consumer.ts',
        consumer,
      )
      const config = work + '/tsconfig.json'
      writeFileSync(
        config,
        JSON.stringify({
          compilerOptions: {
            jsx: 'react-jsx',
            module: 'ESNext',
            moduleResolution: 'Bundler',
            target: 'ES2022',
            strict: true,
            strictNullChecks: true,
            exactOptionalPropertyTypes: true,
            noUncheckedIndexedAccess: true,
            skipLibCheck: false,
            types: [],
          },
        }),
      )
      run(bin('tsc'), '-p', config, '--noEmit')
      const source = external
        ? work +
          '/generated/' +
          (hey ? 'types.gen.ts' : profile.includes('modular') ? 'data-contracts.ts' : 'Api.ts')
        : tags
          ? work + '/api.schemas.ts'
          : client
      checkModels(config, source, typed)
      if (hook) await (await import('./browser.mjs')).browserCheck(work, url, entry)
      else {
        run(
          bin('esbuild'),
          zod ? work + '/zod-consumer.ts' : consumer,
          '--bundle',
          '--platform=node',
          '--format=esm',
          '--packages=external',
          '--outfile=' + work + '/compiled.mjs',
        )
        run(process.execPath, work + '/compiled.mjs')
      }
    }
    console.log('Validated models, strict compiler flags and live consumer')
    console.log('PASS ' + target + '/' + profile)
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(work, { recursive: true })
}
