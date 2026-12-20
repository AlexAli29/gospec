import { createApp, h, ref } from 'vue'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { useGetApiV1Items, usePostApiV1Items } from './client.js'
import './consumer.js'
const app=createApp({
 setup(){
  const name=ref('')
  const list=useGetApiV1Items({page:'3'})
  const create=usePostApiV1Items()
  return ()=>h('form',{onSubmit:(e:Event)=>{e.preventDefault();create.mutate({data:{name:name.value}})}},[
   h('p','Page '+list.data.value?.data.page),
   h('input',{onInput:(e:Event)=>{if(e.target instanceof HTMLInputElement)name.value=e.target.value}}),
   h('button','Create'),
   h('output',create.data.value?.status===201?create.data.value.data.name:create.data.value?.data.message)
  ])
 }
})
app.use(VueQueryPlugin,{queryClient:new QueryClient()})
app.mount('body')
