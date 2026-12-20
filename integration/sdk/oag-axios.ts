import { DefaultApi, Configuration, type Create, type Problem } from './generated/index.js'
import { baseUrl } from './config.js'
import { isAxiosError, type AxiosResponse } from 'axios'
const api = new DefaultApi(new Configuration({ basePath: baseUrl }))
function check(ok: boolean): asserts ok {
  if (!ok) throw Error('unexpected Axios response')
}
function wire(r: AxiosResponse<unknown>, code: number, route: string) {
  check(r.status === code && r.headers['x-route'] === route)
  if (code !== 204) check(String(r.headers['content-type']).startsWith('application/json'))
}
async function rejected(call: Promise<unknown>, status: number, route: string, message: string) {
  try {
    await call
  } catch (e) {
    check(isAxiosError<Problem>(e) && !!e.response)
    wire(e.response, status, route)
    check(e.response.data.message === message)
    return
  }
  throw Error('expected rejection')
}
// @ts-expect-error Name is mandatory.
const invalid: Create = {}
const created = await api.postApiV1Items({ name: 'new' })
wire(created, 201, 'POST /api/v1/items')
check(created.data.id === '42' && created.data.name === 'new')
await rejected(api.postApiV1Items(invalid), 400, 'POST /api/v1/items', 'name required')
const item = await api.getApiV1ItemsId('42')
wire(item, 200, 'GET /api/v1/items/42')
check(item.data.name === 'alpha')
await rejected(api.getApiV1ItemsId('no'), 404, 'GET /api/v1/items/no', 'missing')
const page = await api.getApiV1Items('2')
wire(page, 200, 'GET /api/v1/items?page=2')
check(page.data.page === '2' && page.data.items?.[0]?.id === '42')
const update = await api.patchApiV1ItemsId('42', { name: 'new' })
wire(update, 200, 'PATCH /api/v1/items/42')
check(update.data.name === 'new')
wire(await api.deleteApiV1ItemsId('42'), 204, 'DELETE /api/v1/items/42')
