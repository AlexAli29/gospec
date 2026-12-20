// Build the documented custom template input before invoking the generator.
// Fail on upstream template drift. Generated files and installed packages are immutable.
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

export function strictTemplates(output, transport) {
  const root = dirname(fileURLToPath(import.meta.resolve('swagger-typescript-api/package.json')))
  const templates = join(output, 'templates')
  mkdirSync(templates, { recursive: true })
  let http = readFileSync(
    join(root, 'templates/base/http-clients', transport + '-http-client.ejs'),
    'utf8',
  )
  const replace = (before, after) => {
    if (http.split(before).length !== 2)
      throw Error('Unexpected upstream ' + transport + ' template: ' + before)
    http = http.replace(before, after)
  }
  // The request helper accepts an omitted query and explicit undefined.
  // The DTOs themselves still have exact optional properties.
  replace('query?: QueryParamsType;', 'query?: QueryParamsType | undefined;')
  if (transport === 'axios') {
    replace('private secure?: boolean;', 'private secure: boolean | undefined;')
    replace('private format?: ResponseType;', 'private format: ResponseType | undefined;')
    replace('params: query,', '...(query === undefined ? {} : { params: query }),')
    replace(
      'responseType: responseFormat,',
      '...(responseFormat === undefined ? {} : { responseType: responseFormat }),',
    )
  } else {
    // Only populate the branch returned by the actual response parser.
    replace('r.data = (null as unknown) as T;', '')
    replace('r.error = (null as unknown) as E;', '')
  }
  writeFileSync(join(templates, 'http-client.ejs'), http)
  return templates
}
