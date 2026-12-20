# Axios browser transfer example

This independent F08 check generates a TypeScript Axios client directly from the Go browser server and its transport package. It exercises repeated query values, Unicode, a literal plus sign, bearer credentials, multiple files, a 206 download and cancellation. Three real browsers use a production Vite build on another loopback origin. The server must observe CORS preflight and request cancellation.

The pinned OpenAPI Generator emits casts in multipart append calls. This example reproduces those casts, prepares a separate template with typed arguments and generates the tested client from scratch. The binary mapping uses Blob for the browser response. Both SDK directories remain untouched after generation.

Run after the Linux bootstrap and Playwright installation in [testing](testing.md). The shell extracts the JavaScript example below. It runs the checked-in example with the dependencies installed in integration/sdk. Use CHROMIUM to select a system Chromium binary if needed.

```sh
cd integration/sdk
sed -n '/^```js$/,/^```$/p' ../../docs/axios.md | sed '1d;$d' | node --input-type=module
```

```js
import {execFileSync,spawn} from 'node:child_process'
import {once} from 'node:events'
import {createInterface} from 'node:readline'
import {mkdtempSync,rmSync,readFileSync,writeFileSync,cpSync,readdirSync} from 'node:fs'
import {resolve} from 'node:path'
import assert from 'node:assert/strict'
import {build,preview} from 'vite'
import {chromium,firefox,webkit} from '@playwright/test'
import {openapiGenerator} from './native.mjs'

const root=mkdtempSync(resolve('run-'))
const tools=resolve('../../.work/clients')
const run=(cmd,...args)=>execFileSync(cmd,args,{stdio:'inherit',timeout:180000})
const api=root+'/api.json'
const templates=root+'/templates'
try {
 run('go','-C','../..','run','./cmd/gospec','generate','-strict','-packages','./testdata/browser,./testdata/transport','-o',api)
 run('go','-C','../..','build','-o',root+'/server','./testdata/browser')
 const example=root+'/before'
 openapiGenerator(api,example,'F08-axios')
 assert.match(readFileSync(example+'/api.ts','utf8'),/localVarFormParams\.append\(.* as any\)/)
 cpSync(example+'/templates',templates,{recursive:true})
 const input=templates+'/apiInner.mustache'
 const original=readFileSync(input,'utf8')
 const typed=original.split('\n').map(line=>line.includes('localVarFormParams.')?line.replaceAll(' as any',''):line).join('\n')
 assert.notEqual(original,typed)
 writeFileSync(input,typed)
 run(tools+'/jre/jdk-21.0.13.1+2-jre/bin/java','-XX:ActiveProcessorCount=2','-Xmx384m',
   '-jar',tools+'/generator.jar','generate','-g','typescript-axios','-t',templates,'-i',api,
   '-o',root+'/client','--type-mappings','file=Blob','--additional-properties=supportsES6=true,hideGenerationTimestamp=true')
 for(const name of readdirSync(root+'/client',{recursive:true}).filter(n=>n.endsWith('.ts'))){
   assert.doesNotMatch(readFileSync(root+'/client/'+name,'utf8'),/@ts-(ignore|nocheck)|\bas\s+(?:any|unknown\s+as)\b/)
 }
 const child=spawn(root+'/server',[],{stdio:['ignore','pipe','inherit']})
 const closed=once(child,'close')
 try{
   const lines=createInterface({input:child.stdout})
   const [url]=await once(lines,'line',{signal:AbortSignal.timeout(15000)})
   assert.match(url,/^http:\/\/127\.0\.0\.1:\d+$/)
   writeFileSync(root+'/index.html','<!doctype html><title>Files</title><link rel="icon" href="data:,"><body><script type="module" src="/app.ts"></script></body>')
   writeFileSync(root+'/app.ts',`
 import {Configuration,DefaultApi} from './client/index.js'
 import {isCancel} from 'axios'
 const api = new DefaultApi(new Configuration({basePath:${JSON.stringify(url)},accessToken:'browser-test'}))
 function check(ok:boolean):asserts ok{if(!ok)throw Error('F08 transport mismatch')}
 const records=await api.getRecords(['a b','+','/','я',''])
 check(records.status===200 && records.data.count===5)
 check(records.headers['x-route']==='GET /records?label=a+b&label=%2B&label=%2F&label=%D1%8F&label=')
 const auth=await api.getPrivate()
 check(auth.data.allowed)
 const result=await api.postUpload([new File(['a'],'first'),new File(['b'],'second')],'two')
 check(result.status===201&&result.data.count===2&&result.headers['x-route']==='POST /upload')
 const download=await api.getDownload('bytes=1-2',undefined,undefined,undefined,undefined,undefined,{responseType:'blob'})
 check(download.status===206&&download.headers['content-disposition'].includes('example.bin'))
 check(new Uint8Array(await download.data.arrayBuffer()).join(',')==='1,2')
 const controller=new AbortController()
 const button=document.createElement('button')
 button.textContent='Cancel'
 button.onclick=()=>controller.abort()
 document.body.append(button)
 try{await api.getWait({signal:controller.signal});throw Error('Server did not receive cancellation')}
 catch(e){check(isCancel(e))}
 document.body.textContent='Done'
`)
   writeFileSync(root+'/tsconfig.json',JSON.stringify({compilerOptions:{
     module:'ESNext',moduleResolution:'Bundler',target:'ES2022',types:[],
     strict:true,strictNullChecks:true,exactOptionalPropertyTypes:true,
     noUncheckedIndexedAccess:true,skipLibCheck:false},include:['app.ts','client/**/*.ts']}))
   run('node_modules/.bin/tsc','--noEmit','-p',root)
   await build({root,build:{target:'esnext'}})
   const site=await preview({root,preview:{host:'127.0.0.1',port:0}})
   try{
     for(const engine of [chromium,firefox,webkit]){
       const browser=await engine.launch(engine===chromium?{executablePath:process.env.CHROMIUM}:{})
       const events=[],errors=[]
       const observe=line=>events.push(line)
       lines.on('line',observe)
       try{
         const page=await browser.newPage()
         page.on('pageerror',err=>errors.push(err.message))
         page.on('console',m=>{if(m.type()==='error')errors.push(m.text())})
         await page.goto(site.resolvedUrls.local[0],{waitUntil:'domcontentloaded'})
         const expectEvent=async name=>{
           for(let i=0;i<300&&!events.includes(name)&&!errors.length;i++)
             await new Promise(r=>setTimeout(r,50))
           assert.deepEqual(errors,[])
           assert.ok(events.includes(name),name)
         }
         await expectEvent('waiting')
         assert.ok(events.includes('preflight'))
         await page.getByRole('button',{name:'Cancel'}).click()
         await page.getByText('Done').waitFor({timeout:8000})
         await expectEvent('canceled')
         assert.ok(!events.includes('timeout'))
         console.log('PASS F08 files, credentials, query, range, cancellation',engine.name(),browser.version())
       }finally{lines.off('line',observe);await browser.close()}
     }
   }finally{await site.close()}
 }finally{child.kill();await closed}
}finally{rmSync(root,{recursive:true})}
```
