import createClient from 'openapi-fetch'
import type {paths, components} from './client.js'
import {baseUrl} from './config.js'
const api=createClient<paths>({baseUrl})
const collection='/api/v1/items'
const one='/api/v1/items/{id}'
const params={path:{id:'42'}}
// @ts-expect-error Name is mandatory for creation.
const invalid:components["schemas"]["Create"]={}
function check(ok:boolean):asserts ok {if(!ok)throw Error('wire mismatch')}
function wire(r:Response,code:number,route:string){
 check(r.status===code && r.headers.get('X-Route')===route)
 if(code!==204)check(r.headers.get('content-type')?.startsWith('application/json')===true)
}
const create=await api.POST(collection,{body:{name:'alpha'}})
wire(create.response,201,'POST /api/v1/items')
check(create.data?.id==='42' && create.data.name==='alpha')
const error=await api.POST(collection,{body:invalid})
wire(error.response,400,'POST /api/v1/items')
check(error.error?.message==='name required')
const item=await api.GET(one,{params})
wire(item.response,200,'GET /api/v1/items/42')
check(item.data?.name==='alpha')
const missing=await api.GET(one,{params:{path:{id:'no'}}})
wire(missing.response,404,'GET /api/v1/items/no')
check(missing.error?.message==='missing')
const page=await api.GET(collection,{params:{query:{page:'2'}}})
wire(page.response,200,'GET /api/v1/items?page=2')
check(page.data?.page==='2' && page.data.items?.[0]?.id==='42')
const change=await api.PATCH(one,{params,body:{name:'new'}})
wire(change.response,200,'PATCH /api/v1/items/42')
check(change.data?.name==='new')
const remove=await api.DELETE(one,{params})
wire(remove.response,204,'DELETE /api/v1/items/42')
