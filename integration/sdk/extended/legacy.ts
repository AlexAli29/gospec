import { DefaultService as items, OpenAPI, ApiError } from './generated/index.js'
import { baseUrl } from './config.js'
OpenAPI.BASE = baseUrl
function check(ok: boolean): asserts ok {
  if (!ok) throw Error('legacy client mismatch')
}
const list = await items.getApiV1Items('2')
check(list.items?.[0]?.id === '42' && list.page === '2')
check((await items.postApiV1Items({ name: 'elm' })).name === 'elm')
check((await items.getApiV1ItemsId('42')).name === 'alpha')
check((await items.patchApiV1ItemsId('42', { name: 'oak' })).name === 'oak')
async function expectRejection(code: 400 | 404, request: PromiseLike<unknown>) {
  try {
    await request
    throw Error('error response expected')
  } catch (err) {
    check(err instanceof ApiError && err.status === code)
    const body: unknown = err.body
    check(
      typeof body === 'object' &&
        body !== null &&
        'message' in body &&
        body.message === (code === 400 ? 'name required' : 'missing'),
    )
  }
}
// Attach both rejection handlers immediately. Either HTTP response can arrive first.
await Promise.all([
  expectRejection(400, items.postApiV1Items({ name: '' })),
  expectRejection(404, items.getApiV1ItemsId('no')),
])
await items.deleteApiV1ItemsId('42')
