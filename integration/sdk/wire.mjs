// Independent live wire checks. SDK runtime is tested separately by test.mjs.
import Ajv from 'ajv/dist/2020.js'
import {spawn,execFileSync} from 'node:child_process'
import {createInterface} from 'node:readline'
import {once} from 'node:events'
import {mkdtempSync,readdirSync,rmSync,existsSync} from 'node:fs'
import {resolve} from 'node:path'
import assert from 'node:assert/strict'

process.chdir(import.meta.dirname)
const root=mkdtempSync(resolve('run-'))
const checks = [
 ['POST','','{"name":"first"}',201,{name:'first',id:'42'}],
 ['POST','','{}',400,{message:'name required'}],
 ['GET','/42',null,200,{id:'42',name:'alpha'}],
 ['GET','/unknown',null,404,{message:'missing'}],
 ['GET','?page=2',null,200,{page:'2',items:[{id:'42',name:'alpha'}]}],
 ['PATCH','/42','{"name":"second"}',200,{id:'42',name:'second'}],
 ['DELETE','/42',null,204,null],
]
try{
 execFileSync('go',['-C','../..','build','-o',root+'/gospec','./cmd/gospec'])
 for (const name of readdirSync('..').sort()){
  const dir=resolve('..',name)
  if(!existsSync(dir+'/main.go'))continue
  const doc=JSON.parse(execFileSync(root+'/gospec',['generate','-dir',dir,'-strict','-o','-']))
  const ajv=new Ajv()
  const defs=doc.components.schemas
  const compile=schema=>ajv.compile({$defs:defs,...schema})
  const mapped=schema=>JSON.parse(JSON.stringify(schema).replaceAll('#/components/schemas/','#/$defs/'))
  for(const [k,v] of Object.entries(defs))defs[k]=mapped(v)
  const model=compile(defs.Item)
  assert.ok(!model({name:'alpha'}) && !model({id:null,name:'alpha'}) && !model({id:42,name:'alpha'}))
  execFileSync('go',['-C',dir,'build','-o',root+'/app','.'])
  const child=spawn(root+'/app',[],{stdio:['ignore','pipe','inherit']})
  const close=once(child,'close')
  try{
   const [url]=await once(createInterface({input:child.stdout}),'line',{signal:AbortSignal.timeout(10000)})
   assert.match(url,/^http:\/\/127\.0\.0\.1:\d+$/)
   for(const [method,suffix,body,status,result] of checks){
    const path='/api/v1/items'+(suffix.startsWith('/')?'/{id}':'')
    const op=doc.paths[path][method.toLowerCase()]
    if(body!==null){
     const schema=op.requestBody.content['application/json'].schema
     assert.equal(compile(mapped(schema))(JSON.parse(body)),status<400)
    }
    const res=await fetch(url+'/api/v1/items'+suffix,{method,body,headers:{'Content-Type':'application/json'}})
    assert.equal(res.status,status)
    assert.equal(res.headers.get('X-Route'),method+' /api/v1/items'+suffix)
    const raw=await res.text()
    if(status===204){assert.equal(raw,'');continue}
    const data=JSON.parse(raw)
    assert.deepEqual(data,result)
    const schema=op.responses[status].content['application/json'].schema
    assert.ok(compile(mapped(schema))(data))
   }
   console.log('PASS',name)
  }finally{child.kill();await close}
 }
}finally{rmSync(root,{recursive:true})}
