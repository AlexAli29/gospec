import { getApiV1Items, postApiV1Items, patchApiV1ItemsId, deleteApiV1ItemsId, getApiV1ItemsId, type Create } from './client.js'

// @ts-expect-error Missing required name must fail.
const invalid: Create = {}

function check(ok: boolean, message: string): asserts ok {
 if (!ok) throw Error(message)
}

function wire(res: {headers:Headers,status:number}, code:number, route:string) {
 check(res.status === code, route)
 check(res.headers.get('X-Route') === route, 'method or URL')
 if (code !== 204) check(res.headers.get('content-type')?.startsWith('application/json') === true, 'media')
}

const created = await postApiV1Items({name:"test"})
wire(created,201,'POST /api/v1/items')
check(created.status === 201 && created.data.name === 'test' && created.data.id === '42','create')
const bad = await postApiV1Items(invalid)
wire(bad,400,'POST /api/v1/items')
check(bad.status === 400 && bad.data.message === 'name required','bind')
const item = await getApiV1ItemsId("42")
wire(item,200,'GET /api/v1/items/42')
check(item.status === 200 && item.data.name === 'alpha','get')
const missing = await getApiV1ItemsId("no")
wire(missing,404,'GET /api/v1/items/no')
check(missing.status === 404 && missing.data.message === 'missing','error')
const list = await getApiV1Items({page:"2"})
wire(list,200,'GET /api/v1/items?page=2')
check(Array.isArray(list.data.items),'expected a non-null array from the fixture')
check(list.data.page === '2' && list.data.items[0]?.id === '42','page')
const changed = await patchApiV1ItemsId("42",{name:'new'})
wire(changed,200,'PATCH /api/v1/items/42')
check(changed.status === 200 && changed.data.name === 'new','patch')
wire(await deleteApiV1ItemsId("42"),204,'DELETE /api/v1/items/42')
