import { configureStore } from '@reduxjs/toolkit'
import { api } from './generated/client.js'
import { check } from './wire-check.js'
const store = configureStore({
  reducer: { [api.reducerPath]: api.reducer },
  middleware: (get) => get().concat(api.middleware),
})
const { dispatch } = store
const endpoints = api.endpoints
try {
  const create = await dispatch(endpoints.postApiV1Items.initiate({ create: { name: 'new' } }))
  check('data' in create && create.data.id === '42' && create.data.name === 'new')
  const bad = await dispatch(endpoints.postApiV1Items.initiate({ create: { name: '' } }))
  check('error' in bad && 'status' in bad.error && bad.error.status === 400)
  const item = await dispatch(endpoints.getApiV1ItemsId.initiate({ id: '42' }))
  check(item.data?.name === 'alpha')
  const missing = await dispatch(endpoints.getApiV1ItemsId.initiate({ id: 'no' }))
  check(missing.isError && !!missing.error && 'status' in missing.error && missing.error.status === 404)
  const list = await dispatch(endpoints.getApiV1Items.initiate({ page: '2' }))
  check(list.data?.page === '2' && list.data.items?.[0]?.id === '42')
  const updated = await dispatch(
    endpoints.patchApiV1ItemsId.initiate({ id: '42', patch: { name: 'updated' } }),
  )
  check('data' in updated && updated.data.name === 'updated')
  check('data' in (await dispatch(endpoints.deleteApiV1ItemsId.initiate({ id: '42' }))))
} finally {
  dispatch(api.util.resetApiState())
}
