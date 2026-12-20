// Each invocation owns its output and exercises the pinned generator, with the
// same configuration as the common product, against the boundary application.
import { execFileSync } from 'node:child_process'
import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { resolve, relative } from 'node:path'
import assert from 'node:assert/strict'
import { generate } from './generators.mjs'
import { consumer } from './advanced-consumer.mjs'
import { openapiGenerator, nswagFetch } from './native.mjs'
process.chdir(import.meta.dirname)
const [profile, spec, url] = process.argv.slice(2)
assert.match(profile, /^F\d\d-[a-z-]+$/)
assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
const angular = profile.startsWith('F09')
const rtk = profile.startsWith('F10')
const work = mkdtempSync(resolve(angular ? 'angular/run-' : rtk ? 'rtk/run-' : 'run-'))
const folder = work + '/generated'
const run = (cmd, ...args) => execFileSync(cmd, args, { stdio: 'inherit', timeout: 120000 })
const bin = (name) => resolve('node_modules/.bin', name)
const models = ['CatalogItem', 'Branch', 'Created', 'Removed', 'EnvelopeListListCatalogItem']
const line = (from) => 'export type { ' + models.join(', ') + " } from './" + from + ".js'\n"
try {
  mkdirSync(folder)
  writeFileSync(work + '/config.ts', 'export const baseUrl=' + JSON.stringify(url))
  let types
  if (/^F0[123]-/.test(profile)) {
    const tags = profile === 'F01-tags'
    const client = profile === 'F01-tags' || profile === 'F03-zod' ? 'fetch' : profile.slice(4)
    Object.assign(process.env, {
      SPEC: spec,
      BASE_URL: url,
      OUTPUT: work + (tags ? '/api.ts' : '/client.ts'),
      CLIENT: client,
      MODE: tags ? 'tags' : 'single',
    })
    run(bin('orval'), '--config', 'orval.config.mjs')
    if (profile === 'F03-zod') {
      Object.assign(process.env, { OUTPUT: work + '/schemas.ts', CLIENT: 'zod' })
      run(bin('orval'), '--config', 'advanced-orval.config.mjs')
    }
    types = line(tags ? 'api.schemas' : 'client')
  } else if (profile === 'F04-openapi-fetch') {
    run(bin('openapi-typescript'), spec, '-o', work + '/client.ts')
    types =
      "import type {components} from './client.js'\n" +
      models.map((n) => 'export type ' + n + "=components['schemas']['" + n + "']").join('\n')
  } else if (profile.startsWith('F05-') || profile.startsWith('F11-')) {
    await generate(spec, folder, profile, true, true)
    if (profile === 'F05-zod') run(bin('openapi-typescript'), spec, '-o', work + '/client.ts')
    types = line(
      'generated/' +
        (profile.startsWith('F05-')
          ? 'types.gen'
          : profile.includes('modular')
            ? 'data-contracts'
            : 'Api'),
    )
  } else if (profile.startsWith('F06-')) {
    const { kubb } = await import('./kubb.mjs')
    await kubb({ profile, work, folder, spec, url, consumers: false, offset: true })
    types = models
      .map((n) => 'export type { ' + n + " } from './generated/types/" + n + ".js'")
      .join('\n')
  } else if (rtk) {
    const { generateEndpoints } = await import('@rtk-query/codegen-openapi')
    copyFileSync('rtk-base.ts', work + '/base.ts')
    copyFileSync('wire-check.ts', work + '/wire-check.ts')
    await generateEndpoints({
      schemaFile: spec,
      apiFile: './' + relative(process.cwd(), work + '/base.ts'),
      apiImport: 'api',
      outputFile: folder + '/client.ts',
      exportName: 'api',
      hooks: false,
    })
    types = line('generated/client')
  } else if (profile === 'F12-fetch') {
    nswagFetch(spec, folder, true)
    types = line('generated/client')
  } else {
    openapiGenerator(spec, folder, profile, true)
    types = line('generated/index')
  }
  writeFileSync(work + '/models.ts', types)
  copyFileSync('advanced.ts', work + '/checks.ts')
  writeFileSync(work + '/consumer.ts', consumer(profile))
  const config = work + '/tsconfig.json'
  writeFileSync(
    config,
    JSON.stringify({
      compilerOptions: {
        strict: true,
        strictNullChecks: true,
        exactOptionalPropertyTypes: true,
        noUncheckedIndexedAccess: true,
        skipLibCheck: false,
        target: 'ES2022',
        module: 'ESNext',
        moduleResolution: 'Bundler',
        types: [],
        jsx: 'react-jsx',
        allowImportingTsExtensions: profile.startsWith('F06-'),
        experimentalDecorators: angular,
        outDir: 'build',
        rootDir: '.',
      },
      angularCompilerOptions: { strictTemplates: true },
    }),
  )
  for (const path of readdirSync(work, { recursive: true }).filter((p) => p.endsWith('.ts'))) {
    assert.doesNotMatch(
      readFileSync(work + '/' + path, 'utf8'),
      /@ts-(ignore|nocheck)|\bas\s+(?:any|unknown\s+as)\b/,
      path,
    )
  }
  run(angular ? 'angular/node_modules/.bin/tsc' : bin('tsc'), '-p', config, '--noEmit')
  if (angular) {
    run('angular/node_modules/.bin/ngc', '-p', config)
    const { browserCheck } = await import('./browser.mjs')
    await browserCheck(work, url, 'build/consumer.js', [], 'Advanced HTTP passed')
  } else {
    run(
      bin('esbuild'),
      work + '/consumer.ts',
      '--bundle',
      '--platform=node',
      '--format=esm',
      ...(rtk ? [] : ['--packages=external']),
      '--outfile=' + work + '/checks.mjs',
    )
    run(process.execPath, work + '/checks.mjs')
  }
  console.log('PASS advanced/' + profile)
} finally {
  if (process.env.GOSPEC_KEEP_ADVANCED === '1') console.log('Work', work)
  else rmSync(work, { recursive: true })
}
