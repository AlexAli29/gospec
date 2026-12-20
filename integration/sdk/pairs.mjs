// Factor coverage is calculated from named successful wire subtests, tool
// versions and validated documents, independently of the 44 x 22 SDK product.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { mkdtempSync, rmSync, readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { resolve } from 'node:path'
import parser from '@apidevtools/swagger-parser'
import assert from 'node:assert/strict'

const media = {
  json: 'application/json',
  jsoniter: 'application/json',
  sonic: 'application/json',
  fastjson: 'application/json',
  easyjson: 'application/json',
  jsonv2: 'application/json',
  protojson: 'application/json',
  yaml: 'application/yaml',
  xml: 'application/xml',
  msgpack: 'application/msgpack',
  proto: 'application/protobuf',
}
const middleware = ['plain', 'cors', 'gzip', 'basic', 'recovery']
const versions = ['3.0.4', '3.1.2', '3.2.1']
const deps = resolve(import.meta.dirname, 'node_modules/.bin')
const excluded = [
  'Swagger 2 cannot describe different media per response in this sample. The Go test requires explicit rejection.',
  'encoding/json/v2 is compiled only on Go 1.27 in this fixture.',
  'Swagger Parser 13.1.0 is not a 3.2 validator. The dated OAI schema check targets only 3.1 and 3.2.',
]
const vars = ['os', 'go', 'node', 'dialect', 'validator', 'middleware', 'codec']
function pairs(rows) {
  const seen = new Set()
  for (const row of rows)
    for (const [i, first] of vars.entries())
      for (const second of vars.slice(i + 1))
        seen.add(first + '=' + row[first] + ' ' + second + '=' + row[second])
  return seen
}
async function validate(work, version) {
  const file = work + '/' + version + '.json'
  const source = readFileSync(file)
  const doc = JSON.parse(source)
  assert.equal(doc.openapi, version)
  for (const [path, entry] of Object.entries(doc.paths)) {
    const m = media[path.slice(1)]
    assert.ok(m && entry.post.requestBody.content[m] && entry.post.responses[201].content[m], path)
  }
  const results = ['Redocly']
  process.env.REDOCLY_TELEMETRY = 'off'
  execFileSync(deps + '/redocly', ['lint', '--extends=spec', file], { timeout: 90000 })
  if (!version.startsWith('3.2')) {
    await parser.validate(file, { resolve: { external: false } })
    results.push('Swagger Parser')
  }
  if (!version.startsWith('3.0')) {
    execFileSync(work + '/validator', [
      resolve('.work/clients/oas-' + version.slice(0, 3) + '.json'),
      file,
    ])
    results.push('OAI schema')
  }
  return {
    node: process.version,
    dialect: version,
    validators: results,
    sha256: createHash('sha256').update(source).digest('hex'),
    paths: Object.keys(doc.paths),
  }
}
function rows(os, go, node) {
  const rows = []
  for (const dialect of versions) {
    for (const validator of [
      'Redocly',
      dialect === '3.2.1' ? 'OAI schema' : 'Swagger Parser',
      ...(dialect === '3.1.2' ? ['OAI schema'] : []),
    ]) {
      for (const mode of middleware)
        for (const codec of Object.keys(media)) {
          if (codec === 'jsonv2' && go.startsWith('go1.26')) continue
          rows.push({ os, go, node, dialect, validator, middleware: mode, codec })
        }
    }
  }
  return rows
}
async function run() {
  const root = mkdtempSync(resolve('.work/pairs-'))
  const reports = [],
    expected = [],
    passed = []
  const nodes = [
    process.execPath,
    ...(process.env.NODE_PREVIOUS ? [resolve(process.env.NODE_PREVIOUS)] : []),
  ]
  const targets = [
    process.env.GOTOOLCHAIN || 'local',
    ...(process.env.GO_PREVIOUS ? [process.env.GO_PREVIOUS] : []),
  ]
  try {
    for (const [idx, target] of targets.entries()) {
      const work = root + '/' + idx
      mkdirSync(work)
      const env = { ...process.env, GOTOOLCHAIN: target, GOSPEC_CODEC_EXPORT: work }
      const go = execFileSync('go', ['env', 'GOVERSION'], { env, encoding: 'utf8' }).trim()
      const raw = execFileSync(
        'go',
        ['-C', 'testdata/codecs', 'test', '-json', '-count=1', '-run', '^TestCodecs$', '.'],
        { env, encoding: 'utf8' },
      )
      const cases = raw
        .trim()
        .split('\n')
        .map((l) => JSON.parse(l))
        .filter((e) => e.Action === 'pass' && e.Test?.split('/').length === 3)
        .map((e) => e.Test)
        .sort()
      const names = new Set(cases)
      assert.equal(names.size, cases.length)
      execFileSync('go', ['-C', 'testdata/validators', 'build', '-o', work + '/validator', '.'], {
        env,
      })
      for (const binary of nodes) {
        const node = execFileSync(binary, ['--version'], { encoding: 'utf8' }).trim()
        expected.push(...rows(process.platform, go, node))
        const docs = JSON.parse(
          execFileSync(binary, [import.meta.filename, '--validate', work], {
            encoding: 'utf8',
            timeout: 240000,
          }),
        )
        for (const doc of docs) {
          assert.equal(doc.node, node)
          for (const validator of doc.validators)
            for (const key of cases) {
              const [, mode, codec] = key.split('/')
              assert.ok(doc.paths.includes('/' + codec))
              passed.push({
                os: process.platform,
                go,
                node,
                dialect: doc.dialect,
                validator,
                middleware: mode,
                codec,
              })
            }
        }
        reports.push({ go, node, wireCases: cases, docs })
      }
    }
    const ids = (entries) => entries.map((row) => JSON.stringify(row)).sort()
    assert.deepEqual(ids(passed), ids(expected))
    assert.equal(new Set(ids(passed)).size, passed.length)
    const wanted = pairs(expected),
      actual = pairs(passed)
    const missing = [...wanted].filter((key) => !actual.has(key))
    const report = {
      scope:
        'Codec fixture. One live wire run per Go version, cross-checked against each document and Node validator run.',
      excluded,
      os: process.platform,
      combinations: passed.length,
      expectedPairs: wanted.size,
      coveredPairs: actual.size,
      missing,
      reports,
    }
    mkdirSync('reports', { recursive: true })
    writeFileSync('reports/codec-pairs.json', JSON.stringify(report, null, 2) + '\n')
    assert.equal(missing.length, 0)
    console.log('PASS', actual.size, 'pairs across', passed.length, 'checks')
  } finally {
    rmSync(root, { recursive: true })
  }
}
if (process.argv[2] === '--validate') {
  const docs = []
  for (const version of versions) docs.push(await validate(process.argv[3], version))
  console.log(JSON.stringify(docs))
} else await run()
