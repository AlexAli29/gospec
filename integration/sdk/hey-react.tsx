import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useQuery, useMutation } from '@tanstack/react-query'
import { getApiV1ItemsOptions, postApiV1ItemsMutation } from './generated/@tanstack/react-query.gen.js'
import './consumer.js'

function App() {
  const list = useQuery(getApiV1ItemsOptions({ query: { page: '3' } }))
  const create = useMutation(postApiV1ItemsMutation())
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        create.mutate({ body: { name: String(new FormData(e.currentTarget).get('name')) } })
      }}
    >
      <p>Page {list.data?.page}</p>
      <input name="name" />
      <button>Create</button>
      <output>{create.data?.name ?? create.error?.message}</output>
    </form>
  )
}
createRoot(document.body).render(
  <QueryClientProvider client={new QueryClient()}>
    <App />
  </QueryClientProvider>,
)
