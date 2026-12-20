import {readFileSync} from 'node:fs'
const raw=readFileSync(new URL('guide.md',import.meta.url),'utf8')
export const guides=raw.split(/^@@/m).filter(s=>s.trim()).map(text=>{
 const [heading,...source]=text.split('\n')
 const [group,id,title,desc]=heading.split('|')
 return {group,id,title,desc,body:source.join('\n').trim()}
})
