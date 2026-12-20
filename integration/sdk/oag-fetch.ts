import {
  Configuration,
  DefaultApi,
  ResponseError,
  ItemFromJSON,
  ItemToJSON,
} from './generated/index.js'
import { baseUrl } from './config.js'
import { check, wire } from './wire-check.js'

const api = new DefaultApi(new Configuration({ basePath: baseUrl }))
async function reject(request: Promise<unknown>, status: number, route: string, message: string) {
  try {
    await request
  } catch (e) {
    check(e instanceof ResponseError)
    wire(e.response, status, route)
    check((await e.response.json()).message === message)
    return
  }
  throw Error('Expected HTTP rejection')
}
const created = await api.postApiV1ItemsRaw({ create: { name: 'test' } })
wire(created.raw, 201, 'POST /api/v1/items')
const result = ItemFromJSON(ItemToJSON(await created.value()))
check(result.id === '42' && result.name === 'test')
await reject(api.postApiV1Items({ create: { name: '' } }), 400, 'POST /api/v1/items', 'name required')
const item = await api.getApiV1ItemsIdRaw({ id: '42' })
wire(item.raw, 200, 'GET /api/v1/items/42')
check((await item.value()).name === 'alpha')
await reject(api.getApiV1ItemsId({ id: 'no' }), 404, 'GET /api/v1/items/no', 'missing')
const page = await api.getApiV1ItemsRaw({ page: '2' })
wire(page.raw, 200, 'GET /api/v1/items?page=2')
const list = await page.value()
check(list.items?.[0]?.id === '42' && list.page === '2')
const change = await api.patchApiV1ItemsIdRaw({ id: '42', patch: { name: 'new' } })
wire(change.raw, 200, 'PATCH /api/v1/items/42')
check((await change.value()).name === 'new')
wire((await api.deleteApiV1ItemsIdRaw({ id: '42' })).raw, 204, 'DELETE /api/v1/items/42')
