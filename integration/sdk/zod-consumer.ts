import * as schema from './schemas.js'
import * as api from './client.js'
import './consumer.js'
for (const value of [{}, {name:1},{name:''},{name:null}]) {
 if(schema.PostApiV1ItemsBody.safeParse(value).success)throw Error('accepted invalid request')
}
const body=schema.PostApiV1ItemsBody.parse({name:'alpha'})
const item=schema.PostApiV1ItemsResponse.parse((await api.postApiV1Items(body)).data)
if (schema.PostApiV1ItemsResponse.safeParse({...item,id:null}).success)throw Error('accepted null id')
schema.GetApiV1ItemsIdResponse.parse((await api.getApiV1ItemsId(item.id)).data)
schema.GetApiV1ItemsResponse.parse((await api.getApiV1Items({page:'2'})).data)
const change=schema.PatchApiV1ItemsIdBody.parse({name:'other'})
schema.PatchApiV1ItemsIdResponse.parse((await api.patchApiV1ItemsId(item.id,{name:change.name??null})).data)
const deleted=await api.deleteApiV1ItemsId(item.id)
if (deleted.status!==204)throw Error('expected 204')
schema.DeleteApiV1ItemsIdResponse.parse(undefined)
