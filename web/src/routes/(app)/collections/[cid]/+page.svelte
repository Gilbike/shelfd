<script lang="ts">
	import Title from '$lib/components/shared/Title.svelte';
	import type { PageProps } from './$types';

	const { data }: PageProps = $props();
</script>

<Title text={data.metadata.name} />
<div class="flex h-full flex-col p-4">
	<h1 class="mb-2 text-2xl font-bold">{data.metadata.name}</h1>
</div>
