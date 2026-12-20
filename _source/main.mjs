import {base,origin,gh,ver,file,out,h,highlight,ico,copy,installBar,video,prose,searchIndex,pages,publish} from './core.mjs'
import {readFileSync as read} from 'node:fs'
import {guides} from './manual.mjs'
const get=path=>read(new URL(path,import.meta.url),'utf8')
const shots=JSON.parse(get('timing.json'))
const spec=JSON.parse(file('assets/example/openapi.json'))
const text=file('assets/example/openapi.yaml')
const src=file('assets/example/main.go')
const sdk=file('assets/example/client.ts')
const routes=[
 {verb:'GET',path:'/api/v1/items/{id}',name:'get',model:'Item',schema:'Item',response:'200',message:'The path parameter is required. The handler can return an Item or a 404 Problem.'},
 {verb:'POST',path:'/api/v1/items',name:'create',model:'Create',schema:'Create',response:'201',message:'The binding tag makes name required. The handler returns 201 on success and 400 for invalid input.'},
 {verb:'PATCH',path:'/api/v1/items/{id}',name:'patch',model:'Patch',schema:'Patch',response:'200',message:'The pointer and omitempty tag allow name to be omitted. The JSON input also admits null.'},
]
function example(r){
 const model=src.match(new RegExp('type '+r.model+' struct \\{[\\s\\S]*?\\n\\}'))[0]
 const handler=src.match(new RegExp('func '+r.name+'\\([^\\n]+\\{[\\s\\S]*?\\n\\}'))[0]
 const registration=src.split('\n').find(l=>l.includes('v.'+r.verb+'(')).trim()
 const go=[registration,model,handler].join('\n\n').replaceAll('\t','  ')
 if(!spec.paths[r.path]?.[r.verb.toLowerCase()]?.responses[r.response])throw Error('Invalid operation '+r.verb+' '+r.path)
 const data=spec.components.schemas[r.schema]
 const yaml=text.match(new RegExp('^        '+r.model+':\\n(?:^            [^\\n]+\\n)+','m'))[0].trimEnd().split('\n').map(l=>l.slice(8)).join('\n').replace(/^ +/gm,m=>' '.repeat(m.length/2))
 const ts=sdk.match(new RegExp('export interface '+r.model+' \\{[\\s\\S]*?\\n\\}'))[0]
 return {go,YAML:yaml,JSON:JSON.stringify({[r.model]:data},null,2),TypeScript:ts}
}
const sampleData=routes.map(example)
const watch=`<a href="${base}watch/" class="btn ghost watch-open"><span class="play">${ico('play',15)}</span>Watch overview<span class="duration">1:35</span></a>`
const modal=`<dialog class="movie" aria-label="GoSpec video overview"><div class="film-bar"><span>GoSpec overview</span><a href="${base}watch/">Chapters &amp; transcript</a><button type="button" aria-label="Close video" class="dismiss">${ico('close',24)}</button></div>${video}</dialog>`
const starter=`<a href="${base}docs/" class="btn primary">${ico('book')}Get started</a>`
const cta=`<div class="last"><div class="wrap"><div><h2>Start with one route.</h2><p>Generate a contract you can review alongside the code.</p></div>${starter}</div></div>`
const proof=`<section class="proof wrap"><div>${ico('layers',26)}<b>44</b><span>Server configurations</span></div><div>${ico('brace',26)}<b>22</b><span>Client profiles</span></div><div>${ico('check',26)}<b>968</b><span>Combinations passed</span></div><a class="text-link" href="${base}compatibility/">View compatibility</a></section>`
const codePane=(code,lang,filename)=>`<div class="code-pane"><div class="snipbar">${ico('page',17)}<span>${filename}</span>${copy()}</div>${highlight(code,lang)}</div>`
const exampleBody=`<section id="example" class="wrap section example" aria-labelledby="ex-title">
<div class="section-heading"><div>${crumb('Interactive example')}<h2 id="ex-title">From handler to client.</h2></div><a class="text-link" href="${base}swagger/">${ico('brace',18)}Open in Swagger UI</a></div>
<div class="console">
<div class="toolbar"><div class="choices routes" role="group" aria-label="Select an operation">${routes.map((r,i)=>`<button type="button" class="method ${r.name}" aria-pressed="${i===0}" data-route="${i}">${r.verb}</button>`).join('')}</div><code id="route-path">${routes[0].path}</code>
<div class="choices formats" role="group" aria-label="Select the generated format">${['YAML','JSON','TypeScript'].map((l,i)=>`<button type="button" aria-pressed="${!i}" data-format="${l}">${l}</button>`).join('')}</div></div>
<div class="split"><div data-input>${codePane(sampleData[0].go,'go','main.go')}</div><div data-output>${codePane(sampleData[0].YAML,'yaml','openapi.yaml')}</div><span class="bridge" aria-hidden="true">${ico('route',24)}</span></div>
<div class="explainer">${ico('code',20)}<span aria-live="polite" id="explain">${routes[0].message}</span></div></div>
<div class="download-line"><span>Gin v1.12.0 · excerpts from the checked example</span><div><a href="${base}assets/example/main.go" download>Go source</a><a href="${base}assets/example/openapi.json" download>OpenAPI JSON</a><a href="${base}assets/example/openapi.yaml" download>YAML</a><a href="${base}assets/example/client.ts" download>TypeScript</a></div></div>
${sampleData.map((s,i)=>`<template data-idx="${i}" data-path="${routes[i].path}" data-message="${h(routes[i].message)}">
${codePane(s.go,'go','main.go')}${codePane(s.YAML,'yaml','openapi.yaml')}${codePane(s.JSON,'json','openapi.json')}${codePane(s.TypeScript,'ts','client.ts · Orval 8.54.0')}</template>`).join('')}
</section>`
function crumb(t){return `<div class="crumb">${h(t)}</div>`}
const drift=`<section class="drift wrap section"><div>${crumb('Contract review')}<h2>Catch a breaking change in a pull request.</h2><p>Rename one JSON key. Your Go service can still build while an existing client loses access to a field.</p>
<div class="choices" role="group" aria-label="Choose a contract revision"><button data-revision="before" aria-pressed="true">Original key</button><button data-revision="after" aria-pressed="false">Rename to identifier</button></div>
</div><div class="change-box"><div class="snipbar">${ico('code',17)}main.go <span class="right">Item</span></div>
<pre class="drift-code">ID  string  <span>&#96;json:"<b id="key">id</b>"&#96;</span></pre>
<code class="drift-command">$ gospec diff before.json after.json</code>
<div class="outcome" aria-live="polite"><b id="exit">Exit 0</b><span id="reason">The documents match.</span></div>
<a class="text-link" href="${base}docs/diff/">Read the diff guide</a></div></section>`
const embeddedRouters=[
 ['net/http', 'func mountDocs(mux *http.ServeMux) error {\n    return swaggerui.Mount(mux, spec)\n}', 'Call mountDocs once and check the error before serving.'],
 ['Gin & http.Handler','func withDocs(router http.Handler) (http.Handler, error) {\n    return swaggerui.Wrap(router, spec)\n}', 'Start the HTTP server with the wrapped handler.'],
]
const appBlock=`<section id="embedded" class="wrap section drift embed">
<div>${crumb('Embedded Swagger UI')}<h2>One binary. One port.</h2>
<p>Serve your API, Swagger UI at <code>/docs/</code> and the contract at <code>/openapi.json</code> from the same Go application. Try a request against the running service.</p>
<a href="${base}docs/swaggerui/" class="btn primary">${ico('book')}Embed Swagger UI</a></div>
<div class="console"><div class="toolbar"><div role="group" aria-label="Choose a Go router" class="choices">${embeddedRouters.map(([label],i)=>`<button type="button" aria-pressed="${!i}" data-server="${i}">${label}</button>`).join('')}</div>${copy('Copy application code')}</div>
${embeddedRouters.map(([_,code,tip],i)=>`<div data-config="${i}"${i?' hidden':''}>${highlight('//go:embed openapi.json\nvar spec []byte\n\n'+code,'go')}<div class="explainer">${ico('route',18)}${tip}</div></div>`).join('')}</div>
</section>`
const hero=`<div class="hero">
<div class="art" aria-hidden="true"><img src="${base}assets/summit.webp" fetchpriority="high" alt="" width="1942" height="809">
<svg viewBox="0 0 1942 809" preserveAspectRatio="none"><g>${[[1068,659],[1366,512],[1471,329],[1393,285],[1545,117]].map(([x,y],i)=>`<circle cx="${x}" cy="${y}" r="11" style="animation-delay:${i*.85}s"/>`).join('')}</g></svg></div>
<div class="wrap hero-base">
<a class="release-tag" href="${base}docs/swaggerui/">${ico('tag',15)} <b>${ver}</b><span>Embedded Swagger UI</span></a>
<h1>OpenAPI from<br>your <em>Go code.</em></h1>
<p>Generate OpenAPI specs from existing Go handlers. <span>No extra annotations or running server required.</span></p>
<div class="actions">${starter}${watch}</div>${installBar}</div></div>`
const pathlinks=`<div class="wrap paths section"><div>${crumb('Documentation')}<h2>Find your starting point.</h2></div><div class="path-list">
${[['shell','Quick start','Install the CLI and generate your first spec.','docs/'],['route','Embedded Swagger UI','Serve docs and your API on one port.','docs/swaggerui/'],['code','Go library','Set field policies, adapters and stable names.','docs/library/'],['brace','TypeScript clients','Create a typed Fetch client with Orval.','docs/orval/'],['layers','Migrating from Swaggo','Compare both contracts before switching.','docs/migration/']].map(([icon,title,desc,url])=>`<a href="${base+url}">${ico(icon,24)}<span><b>${title}</b><small>${desc}</small></span></a>`).join('')}</div></div>`
publish('',{title:'OpenAPI from your Go code',desc:'Generate OpenAPI specs directly from Go handlers, inspect the contract in Swagger UI and build typed clients. No extra annotations or running server required.',cls:'home',body:hero+exampleBody+proof+appBlock+drift+pathlinks+cta+modal})
const top=(label,title,intro)=>`<div class="wrap page-intro">${crumb(label)}<h1>${title}</h1><p>${intro}</p></div>`
publish('examples/',{title:'Examples',desc:'Download the Gin source, compare actual JSON keys and inspect real OpenAPI and TypeScript output.',body:top('Examples','Follow the request.','Start with the Gin handler below. Switch operations to see how the Go model changes the generated schema and client type.')+exampleBody+appBlock+drift+`<section class="wrap section"><div class="section-heading"><h2>More runnable examples</h2></div><div class="sample-grid">${[
['Gin & GORM','Recursive groups, nullable collections, React Query and stable model names.','integration/sdk/groups.mjs','docs/models/'],
['Standard library','A complete API using only net/http and encoding/json.','testdata/http/','docs/stdlib/'],
['A custom router','Teach the analyzer your registration method with a symbol selector.','integration/custom-http/','docs/adapters/'],
['A separate Go tool','Add rules, tags and an ownership field to a generated document.','examples/tool/','docs/extensions/'],
['Browser transfers','Exercise bearer auth, file uploads, byte ranges and cancellation.','docs/axios.md','docs/transport/'],
['Live route checks','Compare registered, statically found and observed HTTP operations.','observe/','docs/observe/']].map(([t,desc,s,url])=>`<div><h3>${h(t)}</h3><p>${h(desc)}</p><div><a href="${base+url}">Guide</a> <a href="${gh}/${s.endsWith('/')?'tree':'blob'}/${ver}/${s}">Source</a></div></div>`).join('')}</div></section>`+cta})
const time=s=>Math.floor(s/60)+':'+Math.floor(s%60).toString().padStart(2,'0')
publish('watch/',{title:'Watch the overview',desc:'In 95 seconds, trace a breaking Go field rename from a Gin handler to a TypeScript client.',cls:'watch',body:top('Video overview · 1:35','One field changed. What breaks?','Follow an actual change to a Go service, inspect the diff and see the TypeScript compiler catch a missing property.')+`<section class="wrap watchbox">${video}<div class="download-line"><span>English narration · English and Russian captions</span><a download href="${base}assets/overview.mp4">Download MP4</a></div><h2>Chapters &amp; transcript</h2><p>Choose a chapter to jump to that moment in the video.</p>${shots.map(s=>`<button type="button" class="chapter" data-start="${s.start}"><span>${ico('play',17)}${time(s.start)}</span><b>${h(s.title)}</b><span>${h(s.en)}</span></button>`).join('')}</section>`+cta})
const matrix=JSON.parse(file('compatibility/matrix.json')).Results
const versions=JSON.parse(file('compatibility/server-versions.json')).servers
const servers=Object.keys(versions)
const profiles=matrix.filter(x=>x.Adapter==='gin')
if(matrix.length!==968||servers.length!==44||profiles.length!==22||matrix.some(v=>v.Status!=='PASS'))throw Error('Unexpected verification matrix')
const names={'mux-classic':'Classic ServeMux','mux-modern':'Method-aware ServeMux',handler:'http.Handler',handlerfunc:'http.HandlerFunc',servehttp:'ServeHTTP',nested:'Nested mux',bare:'Manual dispatch',chi:'chi','chi-old':'chi · historical',gorilla:'Gorilla Mux',httprouter:'HttpRouter',httprate:'chi + httprate',handlers:'Gorilla handlers','fast-router':'fasthttp/router',ozzo:'Ozzo Routing',goji:'Goji',gin:'Gin','gin-old':'Gin · historical',echo4:'Echo v4',echo5:'Echo v5',fiber2:'Fiber v2',fiber3:'Fiber v3',beego:'Beego',iris:'Iris',buffalo:'Buffalo',fasthttp:'fasthttp',restful:'go-restful',zero:'go-zero',kratos:'Kratos',kit:'Go kit','huma-gin':'Huma + Gin','huma-chi':'Huma + chi',goa:'Goa','oapi-chi':'oapi-codegen + chi','oapi-gin':'oapi-codegen + Gin',ogen:'ogen',swagger:'go-swagger',gateway:'gRPC-Gateway','custom-http':'Custom net/http','custom-fast':'Custom fasthttp',registry:'Custom registry',dual:'Dual dispatch',external:'External transport',bunrouter:'BunRouter'}
const order=servers.sort((a,b)=>names[a].localeCompare(names[b]))
publish('compatibility/',{title:'Compatibility',desc:'Inspect all 44 tested server configurations, 22 client variants, Go versions, output dialects and validation boundaries.',cls:'compat',body:top('Compatibility · v0.2.0','What we tested.','44 server configurations, each paired with 22 client profiles. The common contract covers reads, pagination, creation, partial updates, deletion and error responses.')+
`<section class="wrap matrix"><div class="matrix-controls"><div class="choices" role="group" aria-label="Choose a matrix"><button aria-pressed="true" data-table="servers">Servers · 44</button><button aria-pressed="false" data-table="clients">Clients · 22</button></div><label>${ico('search',18)}<input aria-label="Filter compatibility rows" type="search" placeholder="Filter names or versions"></label></div>
<div class="table-wrap" role="region" aria-label="Tested versions" tabindex="0"><table id="servers"><thead><tr><th>Server</th><th>Go module</th><th>Version</th><th>Clients</th></tr></thead><tbody>${order.map(id=>`<tr><td><a href="${gh}/tree/${ver}/integration/${id}">${names[id]}</a></td><td><code>${versions[id].module==='std'?'net/http':versions[id].module}</code></td><td>${versions[id].observed}</td><td>22 / 22</td></tr>`).join('')}</tbody></table><table id="clients" hidden><thead><tr><th>Client profile</th><th>Generator</th><th>OpenAPI</th><th>Servers</th></tr></thead><tbody>${profiles.map(x=>`<tr><td><a href="./${x.Log}">${x.Profile}</a></td><td>${h(x.Codegen)}</td><td>${x.Dialect}</td><td>44 / 44</td></tr>`).join('')}</tbody></table></div><div id="found" role="status"></div>
<div class="prose">
<h2>What a pass means</h2><p>Each run built a Go server, extracted an API document, generated a client or validator, compiled a strict TypeScript consumer and made real HTTP requests on loopback. Read the <a href="${base}docs/verification/">verification report</a> or <a href="./matrix.json" download>download the matrix</a>.</p>
<h2>Where to be careful</h2><p>The 44 entries include historical versions, generated transports, middleware combinations and custom routers. The advanced tests use a separate application. Check your actual authorization rules, serializers and streaming responses. The historical chi 5.4.0 example is only a compatibility test. Use the 5.5.0 fixture for current comparisons.</p>
<p>The original format comparison found equivalent JSON and YAML for all 44 sources under OpenAPI 3.0.4, 3.1.2 and 3.2.1. The common nullable models were rejected for Swagger 2.0. <a href="${base}docs/dialects/">Compare dialects</a>.</p><p>The Go suite passed on Linux, Windows and macOS with Go 1.26.12 and 1.27.5. The complete SDK matrix ran on Linux. <a href="https://github.com/AlexAli29/gospec/actions/runs/50636233355">View native jobs</a>.</p></div></section>`+cta})
for(const id of order)searchIndex.push({url:base+'compatibility/?server='+encodeURIComponent(names[id]),section:'Server compatibility',title:names[id],text:versions[id].module+' '+versions[id].observed+' · 22 client profiles tested.'})
for(const p of profiles)searchIndex.push({url:base+'compatibility/?client='+encodeURIComponent(p.Profile),section:'Client compatibility',title:p.Profile,text:p.Codegen+' · OpenAPI '+p.Dialect})
const route=k=>'docs/'+(k?k+'/':'')
const sections=[...new Set(guides.map(g=>g.group))]
for(const [i,g] of guides.entries()){
 const path=route(g.id)
 const heads=[]
 const content=prose(g.body,heads,g.title,path)
 const sidebar=sections.map(s=>`<div class="navgroup"><p>${s}</p>${guides.filter(v=>v.group===s).map(v=>`<a href="${base+route(v.id)}"${v===g?' aria-current="page"':''}>${v.title}</a>`).join('')}</div>`).join('')
 const next=[guides[i-1],guides[i+1]].map((o,j)=>o?`<a href="${base+route(o.id)}"><small>${j?'Next':'Previous'}</small>${o.title}</a>`:'<div></div>').join('')
 publish(path,{title:g.title,group:g.group,desc:g.desc,cls:'docs',body:`<div class="doc-grid">
 <div class="doc-menu"><button aria-expanded="false" aria-controls="doc-list" class="doc-toggle">${ico('list')}Documentation${ico('down',16)}</button><nav id="doc-list" aria-label="Documentation">${sidebar}</nav></div>
 <article class="prose">${crumb(g.group)}<h1>${g.title}</h1><p class="lede">${h(g.desc)}</p>${content}<nav class="paging" aria-label="More documentation">${next}</nav></article>
 <aside class="toc"><p>On this page</p><nav aria-label="On this page">${heads.map(x=>`<a href="#${x.id}">${x.title}</a>`).join('')}</nav><div class="toc-extra"><a href="${base}watch/">${ico('play',16)}Video guide</a><a href="${gh}/issues">${ico('github',16)}Report an issue</a></div></aside></div>`})
}
out('assets/index.json',JSON.stringify(searchIndex))
out('sitemap.xml','<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'+pages.map(p=>'<url><loc>'+origin+p+'</loc></url>').join('')+'</urlset>')
out('robots.txt','User-agent: *\nAllow: /gospec/\nSitemap: '+origin+'sitemap.xml\n')
out('404.html',`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><meta charset="utf-8"><title>Page not found · GoSpec</title><link rel="stylesheet" href="${base}assets/site.css"><main class="wrap page-intro"><div class="crumb">GoSpec / 404</div><h1>Page not found.</h1><p>Check the address or start from the documentation.</p><div class="actions"><a class="btn primary" href="${base}docs/">Documentation</a><a class="btn ghost" href="${base}">Home</a></div></main></html>`)
console.log(pages.length,'pages ·',searchIndex.length,'search entries')
