<script lang="ts">
 import {QueryClient,QueryClientProvider} from '@tanstack/svelte-query'
 import Items from './Items.svelte'
 const client=new QueryClient()
</script>
<QueryClientProvider {client}><Items/></QueryClientProvider>
