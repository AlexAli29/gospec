<script lang="ts">
 import {createQuery,createMutation} from '@tanstack/svelte-query'
 import {getApiV1ItemsOptions,postApiV1ItemsMutation} from './generated/@tanstack/svelte-query.gen.js'
 const list=createQuery(()=>getApiV1ItemsOptions({query:{page:"3"}}))
 const post=createMutation(()=>postApiV1ItemsMutation())
 let name=$state("")
</script>
<form onsubmit={e=>{e.preventDefault();post.mutate({body:{name}})}}>
 <p>Page {list.data?.page}</p><input bind:value={name} /><button>Create</button>
 <output>{post.data?.name??post.error?.message}</output>
</form>
