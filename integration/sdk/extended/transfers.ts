import { getRecords, postUpload, getDownload, getPrivate, getWait } from './client.js'

function check(ok: boolean): asserts ok {
  if (!ok) throw Error('transfer mismatch')
}
const status = document.createElement('output')
document.body.append(status)
status.textContent = 'Loading'
const page = await getRecords({ label: ['a b', '+', '/', 'я', ''] })
check(page.status === 200 && page.data.count === 5)
check(
  page.headers.get('X-Route') === 'GET /records?label=a+b&label=%2B&label=%2F&label=%D1%8F&label=',
)
const access = await getPrivate({ headers: { Authorization: 'Bearer browser-test' } })
check(access.status === 200 && access.data.allowed)
const uploaded = await postUpload({
  label: 'α',
  files: [new File(['a'], 'one.txt'), new File(['b'], 'two.txt')],
})
check(uploaded.status === 201 && uploaded.data.count === 2)
const file = await getDownload()
check(
  file.status === 200 && file.headers.get('Content-Disposition')?.includes('example.bin') === true,
)
check(new Uint8Array(await file.data.arrayBuffer()).join(',') === '0,1,2,3,255')
const partial = await getDownload({ headers: { Range: 'bytes=1-2' } })
check(
  partial.status === 206 && new Uint8Array(await partial.data.arrayBuffer()).join(',') === '1,2',
)
const controller = new AbortController()
const button = document.createElement('button')
button.textContent = 'Cancel'
button.onclick = () => controller.abort()
document.body.append(button)
status.textContent = 'Waiting'
try {
  await getWait({ signal: controller.signal })
  throw Error('request unexpectedly finished')
} catch (e) {
  check(e instanceof DOMException && e.name === 'AbortError')
  status.textContent = 'Canceled'
}
