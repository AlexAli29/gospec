import { readFileSync as read, writeFileSync, mkdirSync } from 'node:fs'
import { resolve, join, dirname } from 'node:path'
import { createHighlighter } from 'shiki'
import { Marked } from 'marked'

export const site = resolve(import.meta.dirname,'..')
export const origin='https://alexali29.github.io/gospec/'
export const base='/gospec/'
export const gh='https://github.com/AlexAli29/gospec'
export const ver='v0.1.0'
export const release=gh+'/releases'
export const install='go install github.com/AlexAli29/gospec/cmd/gospec@'+ver
export const file=p=>read(join(site,p),'utf8')
export const out=(name,body)=>{const p=join(site,name);mkdirSync(dirname(p),{recursive:true});writeFileSync(p,body)}
export const h=t=>String(t).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
export const slug=t=>t.toLowerCase().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,'')
const icons={
 github:'<path fill="currentColor" stroke="none" d="M12 .7a11.5 11.5 0 0 0-3.63 22.41c.58.11.79-.25.79-.55v-2.15c-3.23.7-3.91-1.38-3.91-1.38-.53-1.34-1.29-1.69-1.29-1.69-1.06-.72.08-.7.08-.7 1.17.08 1.78 1.19 1.78 1.19 1.04 1.78 2.72 1.26 3.39.96.11-.75.41-1.26.74-1.55-2.58-.3-5.29-1.29-5.29-5.73 0-1.27.45-2.3 1.19-3.12-.12-.3-.51-1.48.12-3.08 0 0 .97-.31 3.17 1.19a11.15 11.15 0 0 1 5.8 0c2.2-1.5 3.17-1.19 3.17-1.19.63 1.6.24 2.78.12 3.08.74.82 1.19 1.85 1.19 3.12 0 4.46-2.72 5.43-5.31 5.72.42.36.79 1.06.79 2.14v3.19c0 .3.21.66.8.55A11.5 11.5 0 0 0 12 .7Z"/>',
 search:'<circle cx="10.6" cy="10.6" r="6.9"/><path d="m16 16 5 5"/>',
 book:'<path d="M12 6a12 12 0 0 0-10-1v14a13 13 0 0 1 10 1 13 13 0 0 1 10-1V5a12 12 0 0 0-10 1Zm0 0v14"/>',
 play:'<path d="M6 4.8a1.2 1.2 0 0 1 1.83-1L20 11a1.14 1.14 0 0 1 0 2L7.83 20.2a1.2 1.2 0 0 1-1.83-1Z" fill="currentColor" stroke="none"/>',
 copy:'<rect x="8" y="8" width="13" height="13" rx="2.3"/><path d="M15.5 5V4a1.6 1.6 0 0 0-1.6-1.6H4A1.6 1.6 0 0 0 2.4 4v10c0 .9.7 1.6 1.6 1.6h1"/>',
 check:'<path d="m4.5 12 4.7 4.7L20 6.5"/>',
 clock:'<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 2"/>',
 page:'<path d="M13 2.8H6A1.7 1.7 0 0 0 4.3 4.5v15c0 .9.8 1.7 1.7 1.7h12c1 0 1.7-.8 1.7-1.7V9zM13 3v6h6m-11 5h8m-8 3h5"/>',
 shell:'<path d="m4 5 6 7-6 7m9-1h7"/>',
 menu:'<path d="M3 6h18M3 12h18M3 18h18"/>',
 close:'<path d="m5 5 14 14M5 19 19 5"/>',
 tag:'<path d="M4 3h8l9 9-9 9-9-9V4z"/><circle cx="8.1" cy="8.1" r="1.15"/>',
 layers:'<path d="m12 3 10 5-10 5L2 8zm-10 9 10 5 10-5M2 16l10 5 10-5"/>',
 code:'<path d="m7 7-5 5 5 5m10-10 5 5-5 5M14 4l-4 16"/>',
 route:'<circle cx="5" cy="17" r="2.5"/><circle cx="19" cy="7" r="2.5"/><path d="M7.5 17H16a2.6 2.6 0 0 0 0-5.2H8a2.4 2.4 0 1 1 0-4.8h8"/>',
 list:'<path d="M9 6h12M9 12h12M9 18h12M3 6h1M3 12h1M3 18h1"/>',
 down:'<path d="m6 9 6 6 6-6"/>',
 brace:'<path d="M9 3c-5 0-1 9-6 9 5 0 1 9 6 9m6-18c5 0 1 9 6 9-5 0-1 9-6 9"/>',
 box:'<path d="m12 2.5 9 5V17l-9 5-9-5V7.5zm-9 5 9 5 9-5m-9 5V22m-4.5-17 9 5"/>'
}
export const ico=(k,s=20)=>`<svg aria-hidden="true" width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${icons[k]}</svg>`
export const brand=`<a href="${base}" class="brand" aria-label="GoSpec home"><img alt="" src="${base}assets/mark.svg" width="40" height="35">GoSpec</a>`
export const copy=(label="Copy code")=>`<button class="copy" type="button" data-copy aria-label="${h(label)}" title="${h(label)}">${ico('copy',18)}${ico('check',19)}</button>`
export const installBar=`<div class="install"><span class="prompt" aria-hidden="true">$</span><code><span>go install</span> github.com/AlexAli29/<wbr>gospec/cmd/gospec<span>@v0.1.0</span></code>${copy('Copy install command')}</div>`
const nav=[['','Overview'],['docs/','Documentation'],['examples/','Examples'],['compatibility/','Compatibility']]
export const video=`<video controls playsinline preload="none" poster="${base}assets/poster.webp" width="1920" height="1080" aria-label="GoSpec overview in English"><source src="${base}assets/overview.mp4" type="video/mp4"><track kind="captions" srclang="en" label="English" src="${base}assets/overview-en.vtt"><track kind="subtitles" srclang="ru" label="Русский" src="${base}assets/overview-ru.vtt"><track kind="chapters" srclang="en" label="Chapters" src="${base}assets/chapters.vtt">Read the <a href="${base}watch/">transcript</a>.</video>`
export function html({title,desc,url,body,cls='',navKey,extra=''}) {
 const label=title+' · GoSpec'
 const section=navKey??(url.split('/')[0]?url.split('/')[0]+'/':'')
 return `<!doctype html>
<html lang="en"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${h(label)}</title><meta name="description" content="${h(desc)}">
<meta name="theme-color" content="#04111f"><meta name="color-scheme" content="dark">
<link rel="canonical" href="${origin+url}"><link rel="icon" href="${base}assets/mark.svg">
<meta property="og:type" content="website"><meta property="og:title" content="${h(label)}"><meta property="og:description" content="${h(desc)}"><meta property="og:url" content="${origin+url}"><meta property="og:image" content="${origin}assets/social.jpg"><meta name="twitter:card" content="summary_large_image">
<link rel="preload" href="${base}assets/fonts/manrope.woff2" as="font" type="font/woff2" crossorigin><link rel="stylesheet" href="${base}assets/site.css">
<script src="${base}assets/site.js" defer></script>${extra}</head>
<body class="${cls}"><a href="#main" class="skip">Skip to content</a>
<header class="top"><div class="wrap nav">${brand}
<nav aria-label="Primary" id="navlinks">${nav.map(([path,t])=>`<a href="${base+path}"${section===path?' aria-current="page"':''}>${t}</a>`).join('')}<a class="mobile-link" href="${release}">Releases</a></nav>
<div class="utilities"><button type="button" class="search-open" aria-label="Search documentation" aria-haspopup="dialog">${ico('search',18)}<span>Search docs</span><kbd>⌘ K</kbd></button>
<a href="${gh}" class="github" aria-label="GoSpec on GitHub">${ico('github',23)}<span>GitHub</span></a>
<button class="hamb" aria-label="Navigation" aria-controls="navlinks" aria-expanded="false">${ico('menu',24)}${ico('close',24)}</button></div></div></header>
<main id="main">${body}</main>
<footer><div class="wrap footer">${brand}<span class="version">v0.1.0</span>
<nav aria-label="Footer"><a href="${base}docs/">Docs</a><a href="${base}watch/">Video</a><a href="${base}swagger/">Swagger UI</a><a href="${release}">Releases</a><a href="${gh}/issues">Issues</a><a href="${gh}">GitHub</a></nav></div></footer>
<dialog id="search-box" aria-label="Search documentation">
 <div class="search-line">${ico('search',22)}<input type="search" autocomplete="off" placeholder="Search guides, flags, and API…" aria-label="Search the GoSpec docs"><button class="dismiss" aria-label="Close search">${ico('close')}</button></div>
 <div id="search-status" role="status">Start typing to find a page</div><div class="results"></div>
</dialog>
<div class="toast" role="status"></div></body></html>`
}
const highlighter=await createHighlighter({themes:['github-dark-default'],langs:['go','ts','json','yaml','bash','js','diff','html']})
export const highlight=(text,lang)=>highlighter.codeToHtml(text.trimEnd(),{lang:({sh:'bash',typescript:'ts',javascript:'js',yml:'yaml'}[lang]??lang)||'text',theme:'github-dark-default'}).replace(' tabindex="0"',' tabindex="0" role="region" aria-label="Code sample"')
export const snippet=(text,lang='text',label)=>`<div class="snippet"><div class="snipbar">${ico(lang==='sh'||lang==='bash'?'shell':'code',17)} ${h(label??({sh:'Terminal',go:'Go',ts:'TypeScript',js:'JavaScript',yaml:'YAML',json:'JSON',bash:'Terminal'}[lang]??'Output'))} ${copy()}</div>${highlight(text,lang)}</div>`
export const searchIndex=[]
export const pages=[]
export function publish(name,props){
 pages.push(name)
 out(name+'index.html',html({...props,url:name}))
 searchIndex.push({url:base+name,section:props.group??'GoSpec',title:props.title,text:props.desc})
}
export function prose(text,heads,section,path){
 const ids=new Map()
 const renderer={
  code({text,lang}){return snippet(text,lang)},
  heading({tokens,depth}){
   const title=this.parser.parseInline(tokens),raw=title.replace(/<[^>]+>/g,'')
   const id=slug(raw),n=ids.get(id)??0
   ids.set(id,n+1)
   const key=n?id+'-'+n:id
   if(depth===2)heads.push({id:key,title:raw})
   return `<h${depth} id="${key}"><a class="heading-anchor" href="#${key}">${title}</a></h${depth}>`
  },
  table(token){return '<div class="table-wrap" tabindex="0" role="region" aria-label="Reference table">'+Object.getPrototypeOf(this).table.call(this,token)+'</div>'}
 }
 const doc=new Marked({renderer}).parse(text)
 const chunks=text.split(/^## /m)
 for(const [i,head]of heads.entries()){
  const body=(chunks[i+1]??'').split('\n').slice(1).join(' ').replace(/\[([^\]]+)\]\([^\)]+\)/g,'$1').replace(/[\x60#*|>]/g,'').replace(/\s+/g,' ').trim()
  searchIndex.push({url:base+path+'#'+head.id,title:head.title,section,text:body.slice(0,1100)})
 }
 return doc
}
