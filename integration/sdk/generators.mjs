import { strictTemplates } from './templates.mjs'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

export async function generate(input, output, profile, compat = true, offset = false) {
  if (profile.startsWith('F05-')) {
    const external = compat && profile !== 'F05-zod'
    const { createClient } = external
      ? await import('hey-external')
      : await import('@hey-api/openapi-ts')
    const plugins = ['@hey-api/typescript']
    if (profile === 'F05-zod')
      plugins.push(offset ? { name: 'zod', dates: { offset: true } } : 'zod')
    else plugins.push({ name: '@hey-api/client-fetch', bundle: !external }, '@hey-api/sdk')
    if (profile === 'F05-tanstack')
      plugins.push({
        name: '@tanstack/react-query',
        infiniteQueryOptions: false,
        infiniteQueryKeys: false,
      })
    await createClient({ input, output, plugins })
  } else if (profile.startsWith('F11-')) {
    const { generateApi } = await import('swagger-typescript-api')
    const httpClientType = profile.endsWith('axios') ? 'axios' : 'fetch'
    const templates = compat ? strictTemplates(output, httpClientType) : undefined
    const { files } = await generateApi({
      input,
      output: false,
      httpClientType,
      templates,
      modular: profile.includes('modular'),
      generateResponses: true,
    })
    mkdirSync(output, { recursive: true })
    for (const file of files) {
      const name = file.fileName + file.fileExtension
      if (!/^[a-zA-Z0-9._-]+\.ts$/.test(name)) throw Error('unexpected SDK file name')
      writeFileSync(join(output, name), file.fileContent)
    }
  } else throw Error('unrecognized profile ' + profile)
}
