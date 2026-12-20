import base from './orval.config.mjs'
export default {
  api: {
    ...base.api,
    output: { ...base.api.output, override: { zod: { generateReusableSchemas: true } } },
  },
}
