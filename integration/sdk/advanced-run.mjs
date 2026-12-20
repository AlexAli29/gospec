import { spawn, execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { once } from 'node:events'
import { createInterface } from 'node:readline'
import { mkdtempSync, mkdirSync, rmSync, readFileSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import assert from 'node:assert/strict'
import Ajv from 'ajv/dist/2020.js'
import formats from 'ajv-formats'
import parser from '@apidevtools/swagger-parser'
import { restore } from './extra.mjs'

process.chdir(import.meta.dirname)
const output = (cmd, ...args) =>
  execFileSync(cmd, args, { timeout: 180000, encoding: 'utf8' }).trim()
const go = (...args) => output('go', '-C', '../..', ...args)
const all = go('run', './cmd/matrix')
  .split('\n')
  .filter((id) => id.startsWith('gin/'))
  .map((id) => id.slice(4))
assert.equal(new Set(all).size, 22)
const selected = process.argv.slice(2)
const profiles = selected.length ? selected : all
assert.equal(profiles.length, new Set(profiles).size)
for (const name of profiles) assert.ok(all.includes(name), name)
const reports = resolve(selected.length ? '../../.work/advanced' : '../../reports/advanced')
mkdirSync(reports, { recursive: true })
const work = mkdtempSync(resolve('run-'))
const high = work + '/high.json',
  low = work + '/low.json'
const sha = (file) => createHash('sha256').update(readFileSync(file)).digest('hex')

function restoreByte(value) {
  if (!value || typeof value !== 'object') return
  if (value.format === 'byte') {
    delete value.format
    value.contentEncoding = 'base64'
  }
  for (const v of Object.values(value)) restoreByte(v)
}
try {
  for (const [version, path] of [
    ['3.1.2', high],
    ['3.0.4', low],
  ]) {
    go('run', './testdata/eventtool', version, path)
    await parser.validate(path, { resolve: { external: false } })
    output('node_modules/.bin/redocly', 'lint', '--extends=spec', path)
  }
  const upper = JSON.parse(readFileSync(high))
  const lower = restore(JSON.parse(readFileSync(low)))
  assert.equal(upper.openapi, '3.1.2')
  assert.equal(lower.openapi, '3.0.4')
  delete lower.openapi
  delete upper.openapi
  restoreByte(lower)
  assert.deepEqual(lower, upper)
  const ajv = new Ajv({ strict: true })
  formats(ajv)
  ajv.addKeyword('discriminator')
  ajv.addKeyword('components')
  const validate = {}
  for (const key of ['/events', '/values']) {
    const schema = upper.paths[key].get.responses['200'].content['application/json'].schema
    validate[key] = ajv.compile({ ...schema, components: upper.components })
  }
  go('build', '-o', work + '/server', './testdata/boundaries')
  const child = spawn(work + '/server', [], { stdio: ['ignore', 'pipe', 'inherit'] })
  const closed = once(child, 'close')
  try {
    const [url] = await once(createInterface({ input: child.stdout }), 'line', {
      signal: AbortSignal.timeout(15000),
    })
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+$/)
    const fetchExample = async (route, key, value) => {
      const path = route + '?' + key + '=' + value
      const res = await fetch(url + path, { signal: AbortSignal.timeout(8000) })
      assert.equal(res.status, 200)
      assert.equal(res.headers.get('x-route'), 'GET ' + path)
      const data = await res.json()
      assert.ok(validate[route](data), JSON.stringify(validate[route].errors))
      return data
    }
    const created = await fetchExample('/events', 'kind', 'created')
    const removed = await fetchExample('/events', 'kind', 'removed')
    assert.deepEqual(created, {
      kind: 'created',
      root: {
        name: 'root',
        children: [
          { name: 'empty', children: [] },
          { name: 'nil', children: null },
        ],
      },
    })
    assert.deepEqual(removed, { kind: 'removed', reason: 'expired' })
    for (const invalid of [
      { ...created, kind: 'removed' },
      { ...removed, kind: 'wrong' },
      { kind: 'created', root: { name: 'x', children: [{}] } },
    ])
      assert.ok(!validate['/events'](invalid))
    for (const value of ['absent', 'null', 'set']) {
      const page = await fetchExample('/values', 'value', value)
      const row = page.data[0][0]
      assert.equal('label' in row, value !== 'absent')
      assert.equal(row.label, value === 'absent' ? undefined : value === 'set' ? 'yes' : null)
    }
    const results = {
      tree: go('run', './cmd/matrix', '-fingerprint'),
      os: process.platform + '/' + process.arch,
      node: process.version,
      go: go('version'),
      documents: { '3.1.2': sha(high), '3.0.4': sha(low) },
      profiles: {},
    }
    for (const profile of profiles) {
      const spec = /^F(10|12)-/.test(profile) ? low : high
      const start = Date.now()
      const run = spawnSync(process.execPath, ['advanced.mjs', profile, spec, url], {
        timeout: 240000,
        encoding: 'utf8',
        maxBuffer: 4000000,
      })
      const log = (run.stdout + '\n' + run.stderr + (run.error ?? ''))
        .replaceAll(work, '<input>')
        .replaceAll(url, '<origin>')
        .replaceAll(process.cwd(), '<sdk>')
        .replace(/run-[a-zA-Z0-9]{6}\b/g, 'run-TEMP')
      const pass = run.status === 0 && log.includes('PASS advanced/' + profile)
      const entry = {
        status: pass ? 'PASS' : 'FAIL',
        dialect: spec === low ? '3.0.4' : '3.1.2',
        seconds: (Date.now() - start) / 1000,
        log: profile + '.log',
        command: 'node integration/sdk/advanced-run.mjs ' + profile,
      }
      const evidence = pass
        ? log
            .split('\n')
            .filter((s) => /^(PASS advanced|Checked two|Chromium |🍻 orval)/.test(s))
            .join('\n') + '\n'
        : log
      writeFileSync(reports + '/' + entry.log, evidence)
      results.profiles[profile] = entry
      writeFileSync(reports + '/results.json', JSON.stringify(results, null, 2) + '\n')
      console.log(entry.status, profile, entry.seconds)
      if (!pass) process.exitCode = 1
    }
  } finally {
    child.kill()
    await closed
  }
} finally {
  rmSync(work, { recursive: true })
}
