import {api} from './config.js'
function check(value:boolean): asserts value {if(!value)throw Error('unexpected response')}
async function reject(call:Promise<unknown>,status:number,message:string){
 try{await call}catch(e){
  if(typeof e!=='object'||e===null)throw e
  const res='response' in e?e.response:e
  check(typeof res==='object' && res!==null && 'status' in res && res.status===status)
  const data='error' in res?res.error:'data' in res?res.data:null
  check(typeof data==='object'&&data!==null&&'message' in data && data.message===message)
  return
 }
 throw Error('expected rejection')
}
const created=await api.postApiV1Items({name:'alpha'})
check(created.status===201&&created.data.id==='42'&&created.data.name==='alpha')
await reject(api.postApiV1Items({name:''}),400,'name required')
const page=await api.getApiV1Items({page:'2'})
check(page.status===200 && page.data.page==='2' && page.data.items?.[0]?.id==='42')
const item=await api.getApiV1ItemsId('42')
check(item.status===200&&item.data.name==='alpha')
await reject(api.getApiV1ItemsId('no'),404,'missing')
const update=await api.patchApiV1ItemsId('42',{name:'new'})
check(update.status===200&&update.data.name==='new')
check((await api.deleteApiV1ItemsId('42')).status===204)
