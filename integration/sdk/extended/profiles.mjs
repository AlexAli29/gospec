import { spawn, execFileSync } from 'node:child_process'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import { copyFileSync, mkdtempSync, writeFileSync, readFileSync, rmSync, mkdirSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'
import { createClient } from 'hey-external'
import { checkModels } from '../contract.mjs'
import { browserCheck } from '../browser.mjs'
import { restore } from '../extra.mjs'
import parser from '@apidevtools/swagger-parser'
process.chdir(import.meta.dirname)
const root = mkdtempSync(resolve('run-'))
const run = (cmd, ...args) => execFileSync(cmd, args, { stdio: 'inherit', timeout: 120000 })
const bin = (name) => resolve('../node_modules/.bin', name)
const input = root + '/api.json'
const low = root + '/low.json'
const profiles = ['legacy', 'zodios', 'swr', 'query', 'solid', 'svelte']
const selected = process.argv.slice(2)
try {
  for (const [spec, path] of [
    ['3.1.2', input],
    ['3.0.4', low],
  ]) {
    run(
      'go',
      '-C',
      '../../..',
      'run',
      './cmd/gospec',
      'generate',
      '-strict',
      '-dir',
      'integration/gin',
      '-spec',
      spec,
      '-o',
      path,
    )
    await parser.validate(path, { resolve: { external: false } })
  }
  const primary = JSON.parse(readFileSync(input)),
    secondary = JSON.parse(readFileSync(low))
  delete primary.openapi
  delete secondary.openapi
  assert.deepEqual(primary, restore(secondary))
  run('go', '-C', '../../gin', 'build', '-o', root + '/server', '.')
  const child = spawn(root + '/server', [], { stdio: ['ignore', 'pipe', 'inherit'] })
  const closed = once(child, 'close')
  try {
    const [url] = await once(createInterface({ input: child.stdout }), 'line', {
      signal: AbortSignal.timeout(10000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    for (const name of selected.length ? selected : profiles) {
      assert.ok(profiles.includes(name))
      console.log('START', name)
      const work = root + '/' + name,
        output = work + '/generated',
        client = work + '/client.ts'
      mkdirSync(work)
      const copy = (from, to = from) => copyFileSync(from, work + '/' + to)
      const browser = !['legacy', 'zodios'].includes(name)
      const plugins = []
      const config = work + '/tsconfig.json'
      const solid = name === 'solid',
        svelte = name === 'svelte'
      writeFileSync(
        work + '/config.ts',
        'export const baseUrl=' + (browser ? 'location.origin' : JSON.stringify(url)),
      )
      let entry = browser ? name + '.tsx' : 'consumer.ts',
        source = client
      if (name === 'legacy') {
        run(
          'node_modules/.bin/openapi',
          '--input',
          input,
          '--output',
          output,
          '--client',
          'axios',
          '--request',
          resolve('legacy-request.ts'),
        )
        source = ['Item', 'Create', 'Page', 'Patch', 'Problem'].map(
          (file) => output + '/models/' + file + '.ts',
        )
        copy('legacy.ts', entry)
      } else if (name === 'zodios') {
        run(
          'node_modules/.bin/openapi-zod-client',
          low,
          '-o',
          client,
          '--export-schemas',
          '--export-types',
        )
        copy('zodios.ts', entry)
      } else if (solid || svelte) {
        await createClient({
          input,
          output,
          plugins: [
            '@hey-api/typescript',
            { name: '@hey-api/client-fetch', bundle: false },
            '@hey-api/sdk',
            {
              name: '@tanstack/' + name + '-query',
              infiniteQueryOptions: false,
              infiniteQueryKeys: false,
            },
          ],
        })
        source = output + '/types.gen.ts'
        copy('../hey-consumer.ts', 'consumer.ts')
        if (solid) {
          plugins.push((await import('vite-plugin-solid')).default())
          copy(entry)
        } else {
          plugins.push((await import('@sveltejs/vite-plugin-svelte')).svelte())
          entry = 'main.ts'
          for (const file of ['main.ts', 'App.svelte', 'Items.svelte']) copy(file)
        }
      } else {
        if (name === 'query') run(bin('openapi-typescript'), input, '-o', client)
        else {
          Object.assign(process.env, { SPEC: input, CLIENT: 'swr', BASE_URL: '', OUTPUT: client })
          run(bin('orval'), '--config', '../orval.config.mjs')
        }
        copy(name === 'query' ? '../typed.ts' : '../consumer.ts', 'consumer.ts')
        copy(entry)
      }
      writeFileSync(
        config,
        JSON.stringify({
          compilerOptions: {
            strict: true,
            strictNullChecks: true,
            exactOptionalPropertyTypes: true,
            noUncheckedIndexedAccess: true,
            skipLibCheck: false,
            types: svelte ? ['svelte'] : [],
            module: 'ESNext',
            moduleResolution: 'bundler',
            target: 'ES2022',
            verbatimModuleSyntax: svelte,
            jsx: solid ? 'preserve' : 'react-jsx',
            jsxImportSource: solid ? 'solid-js' : undefined,
          },
        }),
      )
      run(bin('tsc'), '--noEmit', '-p', config)
      if (svelte)
        run(
          'node_modules/.bin/svelte-check',
          '--workspace',
          work,
          '--tsconfig',
          './tsconfig.json',
          '--fail-on-warnings',
        )
      if (name !== 'zodios') checkModels(config, source, name === 'query')
      if (browser) await browserCheck(work, url, entry, plugins)
      else {
        run(
          bin('esbuild'),
          work + '/' + entry,
          '--bundle',
          '--platform=node',
          '--format=esm',
          '--packages=external',
          '--outfile=' + work + '/run.mjs',
        )
        run(process.execPath, work + '/run.mjs')
      }
      console.log('PASS', name)
    }
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(root, { recursive: true })
}
