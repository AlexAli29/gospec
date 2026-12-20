'use strict'
const one=(query,el=document)=>el.querySelector(query)
const all=(query,el=document)=>[...el.querySelectorAll(query)]
const base='/gospec/'
const notice=one('.toast')
let noticeTimer
function say(text){
  clearTimeout(noticeTimer)
  notice.textContent=text
  notice.classList.add('on')
  noticeTimer=setTimeout(()=>notice.classList.remove('on'),2100)
}
function switchButtons(button){
  for(const other of all('button',button.parentElement)) other.setAttribute('aria-pressed',String(button===other))
}
const toggles=all('[aria-expanded][aria-controls]')
function closeMenus(except){
  for(const item of toggles)if(item!==except)item.setAttribute('aria-expanded','false')
}
for(const item of toggles)item.addEventListener('click',()=>{
  closeMenus(item)
  item.setAttribute('aria-expanded',String(item.getAttribute('aria-expanded')!=='true'))
})
document.addEventListener('click',async e=>{
  if(!e.target.closest('.doc-menu,.hamb'))closeMenus()
  const copy=e.target.closest('[data-copy]')
  if(!copy)return
  const element=one('code',copy.closest('.install,.code-pane,.snippet') || one('[data-config]:not([hidden])',copy.closest('.embed')))
  try{
    await navigator.clipboard.writeText(element.textContent)
    copy.classList.add('ok')
    say('Copied to clipboard')
    setTimeout(()=>copy.classList.remove('ok'),1550)
  }catch{
    const range=document.createRange()
    range.selectNodeContents(element)
    const sel=getSelection()
    sel.removeAllRanges()
    sel.addRange(range)
    say('Text selected. Copy with Ctrl or ⌘ C.')
  }
})
for(const d of all('dialog')){
  one('.dismiss',d).addEventListener('click',()=>d.close())
  d.addEventListener('click',e=>{
    if(e.target!==d)return
    const r=d.getBoundingClientRect()
    if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)d.close()
  })
}
const film=one('dialog.movie')
if(film){
  const video=one('video',film)
  one('.watch-open').addEventListener('click',e=>{
    if(e.metaKey||e.ctrlKey||e.shiftKey||!film.showModal)return
    e.preventDefault()
    film.showModal()
    video.play().catch(()=>{})
  })
  film.addEventListener('close',()=>video.pause())
}
if(one('.watchbox')){
  const player=one('.watchbox video'),chapters=all('.chapter')
  for(const btn of chapters)btn.addEventListener('click',()=>{
    player.currentTime=Number(btn.dataset.start)
    player.play().catch(()=>{})
    player.scrollIntoView({block:'center'})
    player.focus({preventScroll:true})
  })
  player.addEventListener('timeupdate',()=>{
    const active=chapters.filter(c=>Number(c.dataset.start)<=player.currentTime).pop()
    for(const c of chapters)c.classList.toggle('current',c===active)
  })
}
if(one('.routes')){
  const formats=['YAML','JSON','TypeScript']
  function sync(routeChanged){
    const route=one('.routes [aria-pressed="true"]').dataset.route
    const fmt=one('.formats [aria-pressed="true"]').dataset.format
    const template=one('template[data-idx="'+route+'"]')
    const panels=template.content.children
    if(routeChanged)one('[data-input]').replaceChildren(panels[0].cloneNode(true))
    one('[data-output]').replaceChildren(panels[1+formats.indexOf(fmt)].cloneNode(true))
    one('#route-path').textContent=template.dataset.path
    one('#explain').textContent=template.dataset.message+(fmt==='TypeScript'?' The TypeScript model comes from Orval.':'')
  }
  for(const b of all('.toolbar button'))b.addEventListener('click',()=>{
    switchButtons(b)
    sync(b.hasAttribute('data-route'))
  })
}
for(const btn of all('[data-server]'))btn.addEventListener('click',()=>{
  switchButtons(btn)
  for(const example of all('[data-config]')) example.hidden=example.dataset.config!==btn.dataset.server
})
for(const btn of all('[data-revision]'))btn.addEventListener('click',()=>{
  const changed=btn.dataset.revision==='after'
  switchButtons(btn)
  one('.change-box').classList.toggle('changed',changed)
  one('#key').textContent=changed?'identifier':'id'
  one('#exit').textContent=changed?'Exit 3':'Exit 0'
  one('#reason').textContent=changed?'Item.id was removed. Review consumers that still read it.':'The documents match.'
})
if(one('.matrix')){
  const filter=one('.matrix-controls input')
  function applyFilter(){
    const table=one('.matrix table:not([hidden])'),term=filter.value.toLowerCase().trim()
    const rows=all('tbody tr',table)
    for(const row of rows) row.hidden=!row.textContent.toLowerCase().includes(term)
    const count=rows.filter(r=>!r.hidden).length
    one('#found').textContent=count?count+' of '+rows.length+' '+table.id+' shown':'No matches. Try another name or version.'
  }
  function activate(btn){
    switchButtons(btn)
    for(const table of all('.matrix table'))table.hidden=table.id!==btn.dataset.table
    filter.value=''
    applyFilter()
  }
  for(const btn of all('[data-table]'))btn.addEventListener('click',()=>activate(btn))
  const params=new URLSearchParams(location.search)
  if(params.has('client'))activate(one('[data-table=clients]'))
  filter.value=params.get('server')||params.get('client')||''
  filter.addEventListener('input',applyFilter)
  applyFilter()
}
if(one('.toc')){
  const links=all('.toc nav a'),headings=links.map(l=>document.getElementById(l.hash.slice(1)))
  function section(){
    let active=0
    headings.forEach((el,i)=>{if(el?.getBoundingClientRect().top<155)active=i})
    links.forEach((link,i)=>link.classList.toggle('active',i===active))
  }
  addEventListener('scroll',section,{passive:true});section()
  const menu=one('.doc-menu'),item=one('[aria-current]',menu)
  if(menu.clientWidth<300&&item)menu.scrollTop=Math.max(0,item.offsetTop-menu.clientHeight*.45)
}
const search=one('#search-box'),q=one('input',search),list=one('.results',search),status=one('#search-status')
let entries,selected=-1
function searchResults(){
  if(!entries)return
  const needle=q.value.toLowerCase().trim().split(/\s+/).filter(Boolean)
  const rows=entries.map(e=>{
    const title=e.title.toLowerCase(),body=e.text.toLowerCase(),type=e.section.toLowerCase()
    let weight=0
    for(const w of needle){
      const score=title===w?100:title.startsWith(w)?50:title.includes(w)?20:type.includes(w)?7:body.includes(w)?2:0
      if(!score)return null
      weight+=score
    }
    return {...e,weight}
  }).filter(Boolean).sort((a,b)=>b.weight-a.weight)
  const picks=needle.length?rows.slice(0,22):entries.filter(e=>['Quick start','CLI reference','Go library','Compatibility','Watch the overview','Diagnostics','Embedded Swagger UI'].includes(e.title))
  list.replaceChildren();selected=-1
  for(const e of picks){
    const link=document.createElement('a')
    link.href=e.url
    for(const [tag,txt] of [['small',e.section],['b',e.title],['span',e.text]]){
      const node=document.createElement(tag)
      node.textContent=txt
      link.append(node)
    }
    link.addEventListener('click',()=>search.close())
    list.append(link)
  }
  status.textContent=needle.length?(picks.length?(rows.length>22?'Top 22 matches':rows.length+' matches'):'No results. Try a command, package, or flag.'):'Popular pages'
  list.scrollTop=0
}
async function openSearch(){
  if(search.open)return
  closeMenus()
  search.showModal();q.value='';q.focus()
  if(!entries){
    status.textContent='Loading the index…'
    try{
      const r=await fetch(base+'assets/index.json')
      if(!r.ok)throw Error('Index unavailable')
      entries=await r.json()
    }catch{
      status.textContent='Search is unavailable. Browse documentation from the navigation menu.'
      return
    }
  }
  searchResults()
}
one('.search-open').addEventListener('click',openSearch)
q.addEventListener('input',searchResults)
q.addEventListener('keydown',e=>{
  const options=all('a',list)
  if(!options.length)return
  if(e.key==='Enter'){e.preventDefault();options[Math.max(0,selected)].click();return}
  if(!['ArrowDown','ArrowUp'].includes(e.key))return
  e.preventDefault()
  selected=e.key==='ArrowDown'?(selected+1)%options.length:(selected<=0?options.length-1:selected-1)
  options.forEach((link,i)=>link.classList.toggle('selected',selected===i))
  options[selected].scrollIntoView({block:'nearest'})
})
addEventListener('keydown',e=>{
  const shortcut=(e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='k'
  if(!film?.open&&(shortcut||(e.key==='/'&&!e.target.closest('input,textarea,[contenteditable]')))){
    e.preventDefault();openSearch()
  }
  if(e.key==='Escape'&&!one('dialog[open]')){
    const active=toggles.find(t=>t.getAttribute('aria-expanded')==='true')
    closeMenus()
    active?.focus()
  }
})
if(!/Mac|iPhone|iPad/.test(navigator.platform)) one('.search-open kbd').textContent='Ctrl K'
