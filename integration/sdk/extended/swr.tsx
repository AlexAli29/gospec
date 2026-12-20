import { createRoot } from 'react-dom/client'
import { useGetApiV1Items, usePostApiV1Items } from './client.js'
import './consumer.js'
function Items() {
  const list = useGetApiV1Items({ page: '3' })
  const post = usePostApiV1Items()
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        void post.trigger({ name: String(new FormData(e.currentTarget).get('name')) })
      }}
    >
      <p>Page {list.data?.data.page}</p>
      <input name="name" />
      <button>Create</button>
      <output>{post.data?.status === 201 ? post.data.data.name : post.data?.data.message}</output>
    </form>
  )
}
createRoot(document.body).render(<Items />)
