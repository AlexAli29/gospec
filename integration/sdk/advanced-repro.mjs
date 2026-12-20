// Hand-written, independently validated contracts for strict client regressions.
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'
import parser from '@apidevtools/swagger-parser'
import ts from 'typescript'
import { generate } from './generators.mjs'
import { kubb } from './kubb.mjs'
import { nswagFetch, openapiGenerator } from './native.mjs'
process.chdir(import.meta.dirname)
const work = mkdtempSync(resolve('run-'))
const ref = (name) => ({ $ref: '#/components/schemas/' + name })
const record = (properties) => ({ type: 'object', required: Object.keys(properties), properties })
async function fixture(name, schemas, schema, version = '3.1.2') {
  const file = work + '/' + name + '.json'
  const get = {
    operationId: 'get' + name,
    responses: { 200: { description: 'OK', content: { 'application/json': { schema } } } },
  }
  const doc = {
    openapi: version,
    info: { title: 'Boundary', version: '1' },
    paths: { ['/' + name]: { get } },
    components: { schemas },
  }
  writeFileSync(file, JSON.stringify(doc))
  await parser.validate(file, { resolve: { external: false } })
  return file
}
async function evaluate(path) {
  const target = path + '.mjs'
  execFileSync(
    'node_modules/.bin/esbuild',
    [
      path,
      '--platform=node',
      '--format=esm',
      '--bundle',
      '--packages=external',
      '--outfile=' + target,
    ],
    { timeout: 30000 },
  )
  return import(target)
}
try {
  const instant = await fixture(
    'Clock',
    { Reading: record({ at: { type: 'string', format: 'date-time' } }) },
    ref('Reading'),
  )
  const tree = await fixture(
    'Tree',
    {
      Branch: record({
        name: { type: 'string' },
        children: { type: 'array', items: ref('Branch') },
      }),
    },
    ref('Branch'),
  )
  const label = await fixture(
    'Label',
    { Label: record({ метка: { type: 'string' } }) },
    ref('Label'),
  )
  const kinds = {
    First: record({ kind: { type: 'string', enum: ['first'] } }),
    Second: record({ kind: { type: 'string', enum: ['second'] } }),
  }
  const events = await fixture(
    'Event',
    kinds,
    {
      oneOf: [ref('First'), ref('Second')],
      discriminator: {
        propertyName: 'kind',
        mapping: { first: ref('First').$ref, second: ref('Second').$ref },
      },
    },
    '3.0.4',
  )
  for (const fixed of [false, true]) {
    const prefix = work + '/' + (fixed ? 'configured' : 'defaults')
    await generate(instant, prefix + '-hey', 'F05-zod', true, fixed)
    await kubb({
      profile: 'F06-zod',
      work,
      folder: prefix + '-kubb',
      spec: instant,
      url: '',
      consumers: false,
      offset: fixed,
    })
    const hey = (await evaluate(prefix + '-hey/zod.gen.ts')).zReading
    const check = (await evaluate(prefix + '-kubb/zod/readingSchema.ts')).readingSchema
    for (const model of [hey, check]) {
      assert.equal(model.safeParse({ at: '2024-02-29T00:00:00+03:00' }).success, fixed)
      assert.equal(model.safeParse({ at: '2024-02-29T00:00:00Z' }).success, true)
      assert.equal(model.safeParse({ at: '2024-02-29T00:00:00' }).success, false)
    }
    const output = prefix + '-tree.ts'
    execFileSync(
      'node_modules/.bin/orval',
      ['--config', fixed ? 'advanced-orval.config.mjs' : 'orval.config.mjs'],
      {
        timeout: 90000,
        env: { ...process.env, OUTPUT: output, SPEC: tree, CLIENT: 'zod', MODE: 'single' },
      },
    )
    const z = (await evaluate(output)).GetTreeResponse
    assert.equal(z.safeParse({ name: 'root', children: [{}] }).success, !fixed)
    assert.equal(
      z.safeParse({ name: 'root', children: [{ name: 'leaf', children: [] }] }).success,
      true,
    )
    openapiGenerator(label, prefix + '-fetch', 'F07-fetch', fixed)
    const file = prefix + '-fetch/models/Label.ts'
    const result = ts.transpileModule(readFileSync(file, 'utf8'), {
      fileName: file,
      reportDiagnostics: true,
    })
    assert.deepEqual(
      result.diagnostics.map((d) => d.code),
      fixed ? [] : [1131],
    )
    nswagFetch(events, prefix + '-nswag', fixed)
    const client = readFileSync(prefix + '-nswag/client.ts', 'utf8')
    assert.match(
      client,
      fixed
        ? /getEvent\(.*\): Promise<SwaggerResponse<First \| Second>>/
        : /getEvent\(.*\): Promise<SwaggerResponse<First>>/,
    )
    console.log('PASS', fixed ? 'configured generation' : 'upstream regressions reproduced')
  }
} finally {
  rmSync(work, { recursive: true })
}
