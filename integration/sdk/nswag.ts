import { Client, ApiException } from './generated/client.js'
import { baseUrl } from './config.js'
import { check } from './wire-check.js'
const api = new Client(baseUrl)
function wire(r: { status: number; headers: Record<string, unknown> }, code: number, route: string) {
  check(r.status === code && r.headers['x-route'] === route)
  if (code !== 204) check(String(r.headers['content-type']).startsWith('application/json'))
}
async function rejected(call: Promise<unknown>, code: number, route: string, message: string) {
  try {
    await call
  } catch (e) {
    check(e instanceof ApiException)
    wire(e, code, route)
    const result: unknown = e.result
    check(
      typeof result === 'object' &&
        result !== null &&
        'message' in result &&
        result.message === message,
    )
    return
  }
  throw Error('Expected HTTP rejection')
}
const created = await api.postApiV1Items({ name: 'new' })
wire(created, 201, 'POST /api/v1/items')
check(created.result.id === '42' && created.result.name === 'new')
await rejected(api.postApiV1Items({ name: '' }), 400, 'POST /api/v1/items', 'name required')
const item = await api.getApiV1ItemsId('42')
wire(item, 200, 'GET /api/v1/items/42')
check(item.result.name === 'alpha')
await rejected(api.getApiV1ItemsId('no'), 404, 'GET /api/v1/items/no', 'missing')
const list = await api.getApiV1Items('2')
wire(list, 200, 'GET /api/v1/items?page=2')
check(list.result.page === '2' && list.result.items?.[0]?.id === '42')
const update = await api.patchApiV1ItemsId('42', { name: 'new' })
wire(update, 200, 'PATCH /api/v1/items/42')
check(update.result.name === 'new')
wire(await api.deleteApiV1ItemsId('42'), 204, 'DELETE /api/v1/items/42')
