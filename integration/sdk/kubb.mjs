import { build } from '@kubb/core'
import { pluginOas } from '@kubb/plugin-oas'
import { pluginTs } from '@kubb/plugin-ts'
import { pluginClient } from '@kubb/plugin-client'
import { pluginZod } from '@kubb/plugin-zod'
import { pluginReactQuery } from '@kubb/plugin-react-query'
import { mutationGenerator } from '@kubb/plugin-react-query/generators'
import { copyFileSync } from 'node:fs'

export async function kubb({ profile, work, folder, spec, url, consumers = true, offset = false }) {
  const react = profile === 'F06-react-query'
  const client = {
    importPath: '../../transport',
    dataReturnType: react ? 'data' : 'full',
    baseURL: react ? '' : url,
  }
  const plugins = [pluginOas({ validate: true }), pluginTs(), pluginClient(client)]
  if (react) plugins.push(pluginReactQuery({ client, generators: [mutationGenerator] }))
  if (profile === 'F06-zod') plugins.push(pluginZod(offset ? { dateType: 'stringOffset' } : {}))
  const result = await build({
    config: {
      root: process.cwd(),
      input: { path: spec },
      output: { path: folder, clean: true },
      plugins,
    },
  })
  if (result.error) throw result.error
  for (const failed of result.failedPlugins) throw failed.error
  copyFileSync('kubb-transport.ts', work + '/transport.ts')
  if (!consumers) return
  copyFileSync(react ? 'kubb-data.ts' : 'kubb-client.ts', work + '/consumer.ts')
  if (react) copyFileSync('kubb-react.tsx', work + '/kubb-react.tsx')
  if (profile === 'F06-zod') copyFileSync('kubb-zod.ts', work + '/kubb-zod.ts')
  return react ? 'kubb-react.tsx' : profile === 'F06-zod' ? 'kubb-zod.ts' : 'consumer.ts'
}
