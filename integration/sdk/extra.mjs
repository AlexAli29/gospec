import { copyFileSync, writeFileSync, mkdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { openapiGenerator, nswagFetch } from './native.mjs'
import { checkModels } from './contract.mjs'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'

// Invert the nullable projection only for the shared HTTP profile.
// A changed constraint, status or key fails the comparison.
export function restore(value) {
  if (Array.isArray(value)) return value.map(restore)
  if (value === null || typeof value !== 'object') return value
  const { nullable, ...rest } = value
  const schema = Object.fromEntries(Object.entries(rest).map(([k, v]) => [k, restore(v)]))
  if (!nullable) return schema
  const { description, ...base } = schema
  const union = { anyOf: [base, { type: 'null' }] }
  return description === undefined ? union : { ...union, description }
}

export async function extra({ profile, work, target, spec, url, run, bin }) {
  const folder = work + '/generated'
  const angular = profile.startsWith('F09') || profile === 'extra-angular'
  const rtk = profile.startsWith('F10')
  const nswag = profile.startsWith('F12')
  const tsc = angular ? 'angular/node_modules/.bin/tsc' : bin('tsc')
  const files = ['Create', 'Item', 'Page', 'Patch', 'Problem']
  const config = work + '/tsconfig.json'
  mkdirSync(folder)
  if (rtk || nswag) {
    const json = work + '/oas30.json'
    run(
      'go',
      '-C',
      '../..',
      'run',
      './cmd/gospec',
      'generate',
      '-strict',
      '-spec',
      '3.0.4',
      '-dir',
      'integration/' + target,
      '-o',
      json,
    )
    const low = JSON.parse(readFileSync(json))
    const high = JSON.parse(readFileSync(spec))
    assert.equal(low.openapi, '3.0.4')
    delete low.openapi
    delete high.openapi
    assert.deepEqual(restore(low), high)
    await parser.validate(json, { resolve: { external: false } })
    run(bin('redocly'), 'lint', '--extends=spec', json)
    spec = json
  }
  copyFileSync('wire-check.ts', work + '/wire-check.ts')
  writeFileSync(work + '/config.ts', 'export const baseUrl=' + JSON.stringify(url))
  let source,
    entry = 'consumer.ts'
  const kubb = profile.startsWith('F06')
  if (kubb) {
    entry = await (await import('./kubb.mjs')).kubb({ profile, work, folder, spec, url })
    source = files.map((f) => join(folder, 'types', f + '.ts'))
  } else if (rtk) {
    const { generateEndpoints } = await import('@rtk-query/codegen-openapi')
    copyFileSync('rtk-base.ts', work + '/base.ts')
    await generateEndpoints({
      schemaFile: spec,
      apiFile: './' + relative(process.cwd(), work + '/base.ts'),
      apiImport: 'api',
      outputFile: folder + '/client.ts',
      exportName: 'api',
      hooks: false,
    })
    copyFileSync('rtk-consumer.ts', work + '/consumer.ts')
    source = folder + '/client.ts'
  } else if (nswag) {
    nswagFetch(spec, folder)
    copyFileSync('nswag.ts', work + '/consumer.ts')
    source = folder + '/client.ts'
  } else if (profile === 'extra-angular') {
    source = work + '/client.ts'
    Object.assign(process.env, { SPEC: spec, BASE_URL: '', OUTPUT: source, CLIENT: 'angular' })
    run(bin('orval'), '--config', 'orval.config.mjs')
    copyFileSync('angular-orval.ts', work + '/angular-app.ts')
  } else {
    openapiGenerator(spec, folder, profile)
    if (angular) {
      source = files.map((f) => join(folder, 'model', f.toLowerCase() + '.ts'))
      entry = 'angular-app.ts'
    } else {
      const axios = profile.endsWith('axios')
      source = axios ? folder + '/api.ts' : files.map((f) => join(folder, 'models', f + '.ts'))
    }
    copyFileSync(angular ? entry : 'oag-' + profile.slice(4) + '.ts', work + '/' + entry)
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
        target: 'ES2022',
        module: 'ESNext',
        moduleResolution: 'Bundler',
        types: [],
        jsx: 'react-jsx',
        allowImportingTsExtensions: kubb,
        experimentalDecorators: angular,
        outDir: 'build',
        rootDir: '.',
      },
      angularCompilerOptions: { strictTemplates: true },
    }),
  )
  run(tsc, '-p', config, '--noEmit')
  checkModels(config, source)
  if (profile === 'F06-react-query') {
    await (await import('./browser.mjs')).browserCheck(work, url, entry)
  } else if (angular) {
    run('angular/node_modules/.bin/ngc', '-p', config)
    await (await import('./browser.mjs')).browserCheck(work, url, 'build/angular-app.js')
  } else {
    run(
      bin('esbuild'),
      work + '/' + entry,
      '--bundle',
      '--platform=node',
      '--format=esm',
      ...(rtk ? [] : ['--packages=external']),
      '--outfile=' + work + '/compiled.mjs',
    )
    run(process.execPath, work + '/compiled.mjs')
  }
}
