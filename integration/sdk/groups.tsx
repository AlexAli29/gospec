import { useState } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { usePostGroups, type ProductGroupInput, type ProductGroupOutput } from './group.js'

const valid:ProductGroupInput={id:'alpha',note:null}
// @ts-expect-error An absent key differs from undefined.
const undefinedNote:ProductGroupInput={id:'alpha',note:undefined}
// @ts-expect-error Response keys are mandatory even when parentId may be null.
const incomplete:ProductGroupOutput={id:'alpha',children:[],storeId:'root'}
// @ts-expect-error An omitted response note cannot be explicit null.
const nullNote:ProductGroupOutput={id:'alpha',children:[],storeId:'root',parentId:null,note:null}

function Groups(){
 const [id,setID]=useState(valid.id)
 const save=usePostGroups()
 const response=save.data
 return <main>
  <h1>Product groups</h1>
  <form onSubmit={e=>{e.preventDefault();save.mutate({data:{id}})}}>
   <label>Group ID <input value={id} onChange={e=>setID(e.target.value)}/></label>
   <button disabled={save.isPending}>Create group</button>
  </form>
  {save.isPending && <p>Saving…</p>}
  {response?.status===201 && <output>{response.data.id} · {response.data.children.length} children · {response.data.parentId===null?'root':response.data.parentId}</output>}
  {response?.status===400 && <p role="alert">{response.data.message}</p>}
 </main>
}

const root=document.getElementById('root')
if (!root) throw Error('missing root')
createRoot(root).render(<QueryClientProvider client={new QueryClient()}><Groups/></QueryClientProvider>)
