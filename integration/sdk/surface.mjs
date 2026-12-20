// Capture exported names and import paths without depending on generated
// timestamps, the working directory, or the port allocated for this server.
import ts from 'typescript'
import { writeFileSync } from 'node:fs'
import { dirname, relative } from 'node:path'

export function capture(program, checker, config, path) {
  const surface = {}
  const root = dirname(config)
  for (const file of program.getSourceFiles()) {
    if (!file.fileName.startsWith(root + '/') || file.isDeclarationFile) continue
    const symbol = checker.getSymbolAtLocation(file)
    if (!symbol) continue
    const key = relative(root, file.fileName)
    const exports = checker
      .getExportsOfModule(symbol)
      .map((item) => item.name)
      .sort()
    const imports = file.statements
      .filter(ts.isImportDeclaration)
      .map((node) => node.moduleSpecifier.getText())
      .sort()
    const hooks = []
    for (const statement of file.statements) {
      if (ts.isVariableStatement(statement))
        for (const variable of statement.declarationList.declarations) {
          const name = variable.name.getText()
          if (!/^(get|use).*?(QueryKey|MutationKey)$/.test(name)) continue
          hooks.push(variable.getText().replaceAll(/http:\/\/127\.0\.0\.1:\d+/g, '$origin'))
        }
    }
    surface[key] = { exports, imports, hooks }
  }
  writeFileSync(path, JSON.stringify(surface, null, 2))
}
