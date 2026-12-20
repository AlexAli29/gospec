import {getApiV1Items,getApiV1ItemsId,postApiV1Items,patchApiV1ItemsId,deleteApiV1ItemsId} from './generated/sdk.gen.js'
import {client} from './generated/client.gen.js'
import {baseUrl} from './config.js'
client.setConfig({baseUrl})
function check(value:boolean):asserts value{if(!value)throw Error('unexpected response')}
function wire(response:Response|undefined,code:number,route:string){
 check(response?.status===code && response.headers.get('x-route')===route)
}
const created=await postApiV1Items({body:{name:'alpha'}})
wire(created.response,201,'POST /api/v1/items')
check(created.data?.id==='42' && created.data.name==='alpha')
const invalid=await postApiV1Items({body:{name:''}})
wire(invalid.response,400,'POST /api/v1/items')
check(invalid.error?.message==='name required')
const page=await getApiV1Items({query:{page:'2'}})
wire(page.response,200,'GET /api/v1/items?page=2')
check(page.data?.page==='2' && page.data.items?.[0]?.id==='42')
const path={id:'42'}
const item=await getApiV1ItemsId({path})
wire(item.response,200,'GET /api/v1/items/42')
check(item.data?.name==='alpha')
const missing=await getApiV1ItemsId({path:{id:'no'}})
wire(missing.response,404,'GET /api/v1/items/no')
check(missing.error?.message==='missing')
const update=await patchApiV1ItemsId({path,body:{name:'new'}})
wire(update.response,200,'PATCH /api/v1/items/42')
check(update.data?.name==='new')
wire((await deleteApiV1ItemsId({path})).response,204,'DELETE /api/v1/items/42')
