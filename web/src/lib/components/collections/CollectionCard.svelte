<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Collection } from '$lib/api/types';

	const { id, name }: Collection = $props();
</script>

<a
	href={resolve('/(app)/collections/[cid]', { cid: id.toString() })}
	class="flex basis-11/12 flex-col overflow-hidden rounded border border-border bg-surface p-2 sm:basis-1/3 md:basis-1/4 lg:basis-1/5 xl:basis-1/6"
>
	<p>{name}</p>
</a>
