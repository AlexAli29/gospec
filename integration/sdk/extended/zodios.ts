import { createApiClient, schemas } from './client.js'
import { isAxiosError } from 'axios'
import { baseUrl } from './config.js'
const items = createApiClient(baseUrl)
function check(ok: boolean): asserts ok {
  if (!ok) throw Error('Zodios client mismatch')
}
check(!schemas.Create.safeParse({ name: '' }).success && !schemas.Create.safeParse({}).success)
check(
  !schemas.Item.safeParse({ id: 1, name: 'a' }).success &&
    schemas.Patch.safeParse({ name: null }).success,
)
const list = await items.getApiV1Items({ queries: { page: '2' } })
check(list.items?.[0]?.id === '42' && list.page === '2')
check((await items.postApiV1Items({ name: 'elm' })).name === 'elm')
const params = { id: '42' }
check((await items.getApiV1ItemsId({ params })).name === 'alpha')
check((await items.patchApiV1ItemsId({ name: 'oak' }, { params })).name === 'oak')
try {
  await items.getApiV1ItemsId({ params: { id: 'no' } })
  throw Error('expected 404')
} catch (err) {
  check(
    isAxiosError<unknown>(err) &&
      err.response?.status === 404 &&
      schemas.Problem.parse(err.response.data).message === 'missing',
  )
}
await items.deleteApiV1ItemsId(undefined, { params })
