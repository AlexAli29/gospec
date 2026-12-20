import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { usePostApiV1Items } from './generated/hooks/usePostApiV1Items'
import { getApiV1Items } from './generated/clients/getApiV1Items'
import './consumer.js'
function App() {
  const list = useQuery({
    queryKey: ['items', '3'],
    queryFn: ({ signal }) => getApiV1Items({ page: '3' }, { signal }),
  })
  const create = usePostApiV1Items()
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        create.mutate({ data: { name: String(new FormData(e.currentTarget).get('name')) } })
      }}
    >
      <p>Page {list.data?.page}</p>
      <input name="name" />
      <button>Create</button>
      <output>{create.data?.name ?? create.error?.response?.data.message}</output>
    </form>
  )
}
createRoot(document.body).render(
  <QueryClientProvider client={new QueryClient()}>
    <App />
  </QueryClientProvider>,
)
