<script lang="ts">
	import BookCard from '$lib/components/books/BookCard.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import type { PageProps } from './$types';

	const { data }: PageProps = $props();
</script>

<Title text={data.collection.name} />
<div class="flex h-full flex-col p-4">
	<h1 class="mb-2 text-2xl font-bold">{data.collection.name}</h1>
	<div
		class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
	>
		{#each data.collection.books as book (book.id)}
			<BookCard {...book} />
		{/each}
	</div>
</div>
