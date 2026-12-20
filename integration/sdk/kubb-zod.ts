import { createSchema, itemSchema, pageSchema, patchSchema, problemSchema } from './generated/zod/index'
import {
  getApiV1Items,
  getApiV1ItemsId,
  postApiV1Items,
  patchApiV1ItemsId,
} from './generated/clients/index'
import { isAxiosError } from 'axios'
import { check } from './wire-check.js'
import './consumer.js'

for (const invalid of [{}, { name: '' }, { name: null }]) {
  check(!createSchema.safeParse(invalid).success)
}
const body = createSchema.parse({ name: 'alpha' })
const item = itemSchema.parse((await postApiV1Items(body)).data)
check(item.id === '42' && !itemSchema.safeParse({ ...item, name: null }).success)
pageSchema.parse((await getApiV1Items({ page: '2' })).data)
const patch = patchSchema.parse({ name: 'edited' })
itemSchema.parse((await patchApiV1ItemsId('42', { name: patch.name ?? null })).data)
try {
  await getApiV1ItemsId('no')
  throw Error('Expected 404')
} catch (e) {
  check(isAxiosError(e) && problemSchema.parse(e.response?.data).message === 'missing')
}
