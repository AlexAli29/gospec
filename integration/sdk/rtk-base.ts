import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query'
import { baseUrl } from './config.js'
import { wire } from './wire-check.js'
const transport = fetchBaseQuery({ baseUrl })
export const api = createApi({
  baseQuery: async (args, context, options) => {
    const result = await transport(args, context, options)
    const response = result.meta?.response
    if (!result.meta || !response) throw Error('No HTTP response')
    const req = result.meta.request
    const url = new URL(req.url)
    wire(response, response.status, req.method + ' ' + url.pathname + url.search)
    return result
  },
  endpoints: () => ({}),
})
