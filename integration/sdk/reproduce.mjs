import { mkdtempSync, writeFileSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import { spawnSync } from 'node:child_process'
import { generate } from './generators.mjs'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'

process.chdir(import.meta.dirname)
const work = mkdtempSync(resolve('run-'))
try {
  const input = work + '/minimal.json'
  const spec = {
    openapi: '3.1.2',
    info: { title: 'Minimal', version: '1.0.0' },
    paths: {
      '/items': {
        get: {
          operationId: 'listItems',
          parameters: [{ name: 'page', in: 'query', required: false, schema: { type: 'string' } }],
          responses: {
            200: {
              description: 'List',
              content: { 'application/json': { schema: { type: 'array', items: { type: 'string' } } } },
            },
          },
        },
      },
    },
  }
  writeFileSync(input, JSON.stringify(spec))
  await parser.validate(input, { resolve: { external: false } })
  for (const profile of [
    'F05-sdk',
    'F05-tanstack',
    'F11-fetch',
    'F11-axios',
    'F11-modular-fetch',
    'F11-modular-axios',
  ]) {
    const output = work + '/' + profile
    await generate(input, output, profile, false)
    writeFileSync(output + '/tsconfig.json', JSON.stringify({ compilerOptions: { types: [] } }))
    const tsc = spawnSync(
      'node_modules/.bin/tsc',
      [
        '--noEmit',
        '--strict',
        '--strictNullChecks',
        '--exactOptionalPropertyTypes',
        '--noUncheckedIndexedAccess',
        '--skipLibCheck',
        'false',
        '--target',
        'ES2022',
        '--module',
        'ESNext',
        '--moduleResolution',
        'Bundler',
        '-p',
        output,
      ],
      { encoding: 'utf8' },
    )
    const errors = tsc.stdout.split('\n').filter((line) => line.includes('error TS'))
    console.log(profile, tsc.status, errors[0]?.slice(0, 180))
    assert.equal(tsc.status, 2)
    assert.ok(errors.some((line) => /TS(2379|2412)/.test(line)))
    const fixed = work + '/compatible-' + profile
    await generate(input, fixed, profile)
    writeFileSync(
      fixed + '/tsconfig.json',
      JSON.stringify({
        compilerOptions: {
          types: [],
          target: 'ES2022',
          module: 'ESNext',
          moduleResolution: 'Bundler',
          strict: true,
          exactOptionalPropertyTypes: true,
          noUncheckedIndexedAccess: true,
          skipLibCheck: false,
        },
      }),
    )
    const compiled = spawnSync('node_modules/.bin/tsc', ['--noEmit', '-p', fixed], { encoding: 'utf8' })
    assert.equal(compiled.status, 0, compiled.stdout + compiled.stderr)
  }
} finally {
  rmSync(work, { recursive: true })
}
