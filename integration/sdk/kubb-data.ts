import {
  getApiV1Items,
  getApiV1ItemsId,
  postApiV1Items,
  patchApiV1ItemsId,
  deleteApiV1ItemsId,
} from './generated/clients/index'
import type { Problem } from './generated/types/Problem'
import { isAxiosError } from 'axios'
import { check } from './wire-check.js'
async function rejected(call: Promise<unknown>, status: number, message: string) {
  try {
    await call
  } catch (e) {
    check(
      isAxiosError<Problem>(e) && e.response?.status === status && e.response.data.message === message,
    )
    return
  }
  throw Error('Expected rejection')
}
check((await postApiV1Items({ name: 'first' })).id === '42')
await rejected(postApiV1Items({ name: '' }), 400, 'name required')
check((await getApiV1ItemsId('42')).name === 'alpha')
await rejected(getApiV1ItemsId('no'), 404, 'missing')
check((await getApiV1Items({ page: '2' })).items?.[0]?.id === '42')
check((await patchApiV1ItemsId('42', { name: 'new' })).name === 'new')
await deleteApiV1ItemsId('42')
