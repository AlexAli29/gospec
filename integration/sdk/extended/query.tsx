import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import createClient from 'openapi-fetch'
import createQuery from 'openapi-react-query'
import type { paths } from './client.js'
import './consumer.js'
const api = createQuery(createClient<paths>({ baseUrl: location.origin }))
function Items() {
  const list = api.useQuery('get', '/api/v1/items', { params: { query: { page: '3' } } })
  const post = api.useMutation('post', '/api/v1/items')
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        post.mutate({ body: { name: String(new FormData(e.currentTarget).get('name')) } })
      }}
    >
      <p>Page {list.data?.page}</p>
      <input name="name" />
      <button>Create</button>
      <output>{post.data?.name ?? post.error?.message}</output>
    </form>
  )
}
createRoot(document.body).render(
  <QueryClientProvider client={new QueryClient()}>
    <Items />
  </QueryClientProvider>,
)
