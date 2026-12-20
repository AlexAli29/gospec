import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useGetApiV1Items, usePostApiV1Items } from './client.js'
import './consumer.js'
function App(){
 const list=useGetApiV1Items({page:'3'})
 const create=usePostApiV1Items()
 return <form onSubmit={e=>{e.preventDefault();create.mutate({data:{name:String(new FormData(e.currentTarget).get('name'))}})}}>
  <p>Page {list.data?.data.page}</p><input name="name"/><button>Create</button>
  <output>{create.data?.status===201?create.data.data.name:create.data?.data.message}</output>
 </form>
}
createRoot(document.body).render(<QueryClientProvider client={new QueryClient()}><App/></QueryClientProvider>)
