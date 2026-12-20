import { render } from 'solid-js/web'
import {
  QueryClient,
  QueryClientProvider,
  createQuery,
  createMutation,
} from '@tanstack/solid-query'
import {
  getApiV1ItemsOptions,
  postApiV1ItemsMutation,
} from './generated/@tanstack/solid-query.gen.js'
import './consumer.js'
function Items() {
  const list = createQuery(() => getApiV1ItemsOptions({ query: { page: '3' } }))
  const post = createMutation(() => postApiV1ItemsMutation())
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
render(
  () => (
    <QueryClientProvider client={new QueryClient()}>
      <Items />
    </QueryClientProvider>
  ),
  document.body,
)
