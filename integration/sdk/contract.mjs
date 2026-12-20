import { capture } from './surface.mjs'
import ts from 'typescript'
import assert from 'node:assert/strict'
import { dirname, resolve } from 'node:path'

// Check the public model types independently from the transport's internal
// request options, which may legitimately accept an opaque body.
export function checkModels(configPath, source, nested = false) {
  const config = ts.readConfigFile(configPath, ts.sys.readFile)
  assert.equal(config.error, undefined)
  const parsed = ts.parseJsonConfigFileContent(config.config, ts.sys, dirname(configPath))
  assert.deepEqual(parsed.errors, [])
  const program = ts.createProgram(parsed.fileNames, parsed.options)
  const checker = program.getTypeChecker()
  if (process.env.GOSPEC_SURFACE) capture(program, checker, configPath, process.env.GOSPEC_SURFACE)
  for (const file of program.getSourceFiles()) {
    if (!file.fileName.startsWith(dirname(configPath) + '/')) continue
    assert.doesNotMatch(file.text, /@ts-(ignore|nocheck)|\bas\s+(?:any|unknown\s+as)\b/, file.fileName)
  }
  const models = new Map()
  const paths = Array.isArray(source) ? source : [source]
  for (const path of paths) {
    const file = program.getSourceFile(resolve(path))
    assert.ok(file, 'missing generated model file ' + path)
    for (const decl of file.statements) {
      if (!ts.isInterfaceDeclaration(decl) && !ts.isTypeAliasDeclaration(decl)) continue
      const type = checker.getTypeAtLocation(decl)
      if (nested && decl.name.text === 'components') {
        const schemas = type.getProperty('schemas')
        for (const sym of checker.getTypeOfSymbolAtLocation(schemas, decl).getProperties()) {
          models.set(sym.name, checker.getTypeOfSymbolAtLocation(sym, decl))
        }
      } else models.set(decl.name.text, type)
    }
  }
  const shape = {
    Create: { name: 'string' },
    Item: { id: 'string', name: 'string' },
    Page: { page: 'string', items: 'Item[] | null' },
    Patch: { name: 'string | null' },
    Problem: { message: 'string' },
  }
  for (const [name, fields] of Object.entries(shape)) {
    const model = models.get(name)
    assert.ok(model, 'missing ' + name)
    for (const [field, expected] of Object.entries(fields)) {
      const sym = model.getProperty(field)
      const id = name + '.' + field
      assert.ok(sym, 'missing ' + id)
      assert.equal(Boolean(sym.flags & ts.SymbolFlags.Optional), name === 'Patch', id)
      const fieldType = checker.getTypeOfSymbolAtLocation(sym, sym.valueDeclaration)
      assert.equal(fieldType.flags & (ts.TypeFlags.Any | ts.TypeFlags.Unknown), 0, id)
      if (id === 'Page.items') {
        assert.ok(fieldType.isUnion() && fieldType.types.some((t) => t.flags & ts.TypeFlags.Null), id)
        const items = checker.getNonNullableType(fieldType)
        assert.ok(checker.isArrayType(items), id)
        const item = checker.getIndexTypeOfType(items, ts.IndexKind.Number)
        assert.ok(item && !(item.flags & (ts.TypeFlags.Any | ts.TypeFlags.Unknown)), id)
        for (const key of ['id', 'name']) {
          const member = item.getProperty(key)
          assert.ok(member && !(member.flags & ts.SymbolFlags.Optional), key)
          assert.equal(
            checker.typeToString(checker.getTypeOfSymbolAtLocation(member, member.valueDeclaration)),
            'string',
          )
        }
        continue
      }
      const actual = checker.typeToString(fieldType)
      assert.deepEqual(actual.split(' | ').sort(), expected.split(' | ').sort(), id)
    }
  }
}
