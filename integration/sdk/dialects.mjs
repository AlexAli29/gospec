import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, rmSync, readFileSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import parser from '@apidevtools/swagger-parser'
import Ajv from 'ajv/dist/2020.js'
import addFormats from 'ajv-formats'
import assert from 'node:assert/strict'

process.chdir(import.meta.dirname)
const work = mkdtempSync(resolve('run-'))
process.env.REDOCLY_TELEMETRY = 'off'
function validateOAI(doc) {
  const version = doc.openapi.slice(0, 3)
  const schema = resolve('../../.work/clients/oas-' + version + '.json')
  const ajv = new Ajv()
  addFormats(ajv)
  // The OAI schema covers the envelope. Validate the individual DTOs
  // separately against the Draft 2020-12 metaschema.
  for (const value of Object.values(doc.components.schemas))
    assert.ok(ajv.validateSchema(value), JSON.stringify(ajv.errors))
  const tool = work + '/validate'
  execFileSync(tool, [schema, work + '/api.json'])
  const broken = structuredClone(doc)
  delete broken.info.version
  writeFileSync(work + '/invalid.json', JSON.stringify(broken))
  const result = spawnSync(tool, [schema, work + '/invalid.json'], { encoding: 'utf8' })
  assert.equal(result.status, 1)
  assert.match(result.stderr, /version/)
  console.log('PASS OAI schema and Ajv metaschema', JSON.parse(readFileSync(schema)).$id)
}
function diff(file, doc) {
  const tool = '../../.work/bin/oasdiff'
  const other = work + '/revision.json'
  execFileSync(tool, ['breaking', file, file, '--fail-on', 'ERR'])
  const revised = structuredClone(doc)
  const removed = Object.keys(revised.paths)[0]
  delete revised.paths[removed]
  writeFileSync(other, JSON.stringify(revised))
  const external = spawnSync(tool, ['breaking', file, other, '--fail-on', 'ERR'], {
    encoding: 'utf8',
  })
  assert.equal(external.status, 1, external.stderr)
  assert.ok((external.stdout + external.stderr).includes(removed), external.stdout)
  execFileSync('go', ['-C', '../..', 'build', '-o', work + '/gospec', './cmd/gospec'])
  const result = spawnSync(work + '/gospec', ['diff', file, other], { encoding: 'utf8' })
  assert.equal(result.status, 3, result.stderr)
  const native = result.stdout
  assert.ok(native.includes(removed) && native.includes('operation removed'))
  console.log('PASS operation removal', removed, 'GoSpec and oasdiff')
}
try {
  execFileSync('go', ['-C', '../../testdata/validators', 'build', '-o', work + '/validate', '.'])
  for (const version of ['3.1.2', '3.0.4', '2.0', '3.2.1']) {
    const file = work + '/api.json'
    execFileSync('go', [
      '-C',
      '../..',
      'run',
      './cmd/gospec',
      'generate',
      '-dir',
      'testdata/flow',
      '-strict',
      '-spec',
      version,
      '-o',
      file,
    ])
    const doc = JSON.parse(readFileSync(file))
    assert.equal(doc.openapi ?? doc.swagger, version)
    if (version !== '3.2.1') await parser.validate(file, { resolve: { external: false } })
    if (version === '3.1.2' || version === '3.2.1') validateOAI(doc)
    execFileSync('node_modules/.bin/redocly', ['lint', '--extends=spec', file], {
      stdio: 'inherit',
    })
    console.log('PASS version', version)
    if (version === '3.0.4') diff(file, doc)
  }
} finally {
  rmSync(work, { recursive: true })
}
