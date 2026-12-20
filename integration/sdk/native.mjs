import { execFileSync } from 'node:child_process'
import { join, resolve } from 'node:path'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'

const tools = resolve(import.meta.dirname, '../../.work/clients')
const jar = join(tools, 'generator.jar')
const java = join(tools, 'jre/jdk-21.0.13.1+2-jre/bin/java')
const dotnet = join(tools, 'net/dotnet')
const nswag = join(tools, 'tools/Net100/dotnet-nswag.dll')
const command = (file, args) => execFileSync(file, args, { timeout: 60000, stdio: 'inherit' })

// Use the generator's -t option with the pinned distribution's original
// transport templates. Adjust optional configuration, never the input DTOs.
export function openapiGenerator(input, output, profile, wireKeys = false) {
  const kind = { 'F07-fetch': 'fetch', 'F08-axios': 'axios', 'F09-angular': 'angular' }[profile]
  const target = 'typescript-' + kind
  const templates = join(output, 'templates')
  mkdirSync(templates, { recursive: true })
  function template(name, change) {
    const filename = name + '.mustache'
    const original = execFileSync('unzip', ['-p', jar, target + '/' + filename], {
      encoding: 'utf8',
    })
    const strict = change(original.replaceAll('// @ts-ignore', ''))
    if (original === strict) throw Error('Template did not match ' + name)
    writeFileSync(join(templates, filename), strict)
  }
  if (kind === 'fetch') {
    if (wireKeys) {
      // Keep the original property spelling, including non-ASCII keys. The
      // default identifier conversion can return an empty identifier.
      template('modelGenericInterfaces', (s) =>
        s.replace('{{name}}{{^required}}', "'{{baseName}}'{{^required}}"),
      )
      template('modelGeneric', (s) =>
        s
          .replace(
            /^(\s*)'{{name}}': (.+),$/gm,
            (_, indent, expr) =>
              indent +
              "{{^required}}...(Object.hasOwn(json, '{{baseName}}') ? { {{/required}}" +
              "'{{baseName}}': " +
              expr +
              '{{^required}} } : {}){{/required}},',
          )
          .replaceAll("'{{name}}'", "'{{baseName}}'"),
      )
    }
    template('runtime', (src) =>
      src
        .replace(
          'this.configuration = configuration;',
          'this.configuration = configuration.configuration;',
        )
        .replaceAll("Array<Middleware['pre']>", "Array<NonNullable<Middleware['pre']>>")
        .replaceAll("Array<Middleware['post']>", "Array<NonNullable<Middleware['post']>>")
        .replace(
          'credentials: this.configuration.credentials,',
          '...(this.configuration.credentials === undefined ? {} : {credentials: this.configuration.credentials}),',
        )
        .replace(
          'response: response ? response.clone() : undefined,',
          '...(response ? {response: response.clone()} : {}),',
        )
        .replace('this.constructor as any', 'this.constructor as new (config: Configuration) => T'),
    )
  } else if (kind === 'axios') {
    template('configuration', (src) =>
      src.replace(/this\.(\w+) = param\.\1;/g, 'if (param.$1 !== undefined) this.$1 = param.$1;'),
    )
    template('api', (s) => s)
    template('apiInner', (src) =>
      src
        .replace(
          'localVarHeaderParameter = {} as any',
          'localVarHeaderParameter: Record<string,string> = {}',
        )
        .replace(
          'localVarQueryParameter = {} as any',
          'localVarQueryParameter: Record<string,unknown> = {}',
        ),
    )
    template('api', (s) => s)
    template('baseApi', (s) => s)
    template('common', (s) => s.replace('(parameter as any[])', 'parameter'))
  } else template('api.service', (s) => s)
  command(java, [
    '-XX:ActiveProcessorCount=2',
    '-Xmx384m',
    '-jar',
    jar,
    'generate',
    '-g',
    target,
    '-t',
    templates,
    '-i',
    input,
    '-o',
    output,
    '--additional-properties=supportsES6=true,hideGenerationTimestamp=true' +
      (kind === 'angular' ? ',ngVersion=22.3.4' : ''),
  ])
}

export function nswagFetch(input, output, discriminate = false) {
  const templates = join(output, 'templates')
  mkdirSync(templates, { recursive: true })
  function template(file, render) {
    const data = readFileSync(join(tools, file), 'utf8')
    writeFileSync(join(templates, file), render(data))
  }
  // NSwag 14 selects the first inline oneOf response. The extra profile
  // derives the complete union from named members before template rendering.
  const unions = []
  if (discriminate) {
    const doc = JSON.parse(readFileSync(input, 'utf8'))
    for (const item of Object.values(doc.paths)) {
      for (const op of Object.values(item)) {
        const schema = op.responses?.['200']?.content?.['application/json']?.schema
        if (!schema?.oneOf) continue
        const names = schema.oneOf.map((s) => {
          const match = /^#\/components\/schemas\/([A-Za-z_]\w*)$/.exec(s.$ref)
          if (!match || !doc.components.schemas[match[1]]) throw Error('Expected named union')
          return match[1]
        })
        if (!/^[a-zA-Z_]\w*$/.test(op.operationId)) throw Error('Invalid operation ID')
        unions.push([op.operationId, names.join(' | ')])
      }
    }
  }
  function bindUnion(src, token, wrap) {
    let result = token
    for (const [op, members] of unions) {
      const condition =
        "operation.ActualOperationName == '" +
        op +
        "'" +
        (wrap ? '' : " and response.StatusCode == '200'")
      const type = wrap ? 'SwaggerResponse<' + members + '>' : members
      result = '{% if ' + condition + ' %}' + type + '{% else %}' + result + '{% endif %}'
    }
    return src.replaceAll(token, result)
  }
  template('FetchClient.liquid', (s) =>
    bindUnion(s.replace('window as any', 'globalThis'), '{{ operation.ResultType }}', true),
  )
  template('Client.ProcessResponse.HandleStatusCode.liquid', (s) =>
    bindUnion(
      s.replaceAll('status, _headers, null as any', 'status, _headers, undefined'),
      '{{ response.Type }}',
      false,
    ),
  )
  writeFileSync(
    join(templates, 'Client.ProcessResponse.Return.liquid'),
    'throw new Error("Undocumented status " + status);',
  )
  command(dotnet, [
    nswag,
    'openapi2tsclient',
    '/Input:' + input,
    '/Output:' + join(output, 'client.ts'),
    '/TemplateDirectory:' + templates,
    '/Template:Fetch',
    '/TypeScriptVersion:5.0',
    '/ClassName:Client',
    '/TypeStyle:Interface',
    ...(discriminate ? ['/DateTimeType:String'] : []),
    '/GenerateOptionalParameters:true',
    '/MarkOptionalProperties:true',
    '/NullValue:Null',
    '/WrapResponses:true',
    '/GenerateResponseClasses:true',
    '/WrapDtoExceptions:true',
  ])
}
