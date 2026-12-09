<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import BookCard from '$lib/components/books/BookCard.svelte';
	import Pagination from '$lib/components/shared/Pagination.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { _ } from '$lib/i18n/index.svelte.js';
	import { Plus } from '@lucide/svelte';

	const { data } = $props();

	function handlePageChange(page: number) {
		goto(resolve(`/(app)/books?page=${page}`), {
			replaceState: true,
			keepFocus: true,
			noScroll: true
		});
	}

	const firstIndex = $derived((data.metadata.page - 1) * data.metadata.perPage + 1);
	const lastIndex = $derived(data.metadata.page * data.metadata.perPage);
</script>

<Title text={_('books.books')} />
<div class="flex h-full flex-col p-4">
	<div class="mb-4 flex flex-row items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold">{_('books.books')} ({data.metadata.totalBooks})</h1>
			<p class="text-sm text-foreground/60">
				{_('pagination.showing', {
					from: firstIndex,
					to: Math.min(lastIndex, data.metadata.totalBooks)
				})}
			</p>
		</div>
		<a
			href={resolve('/(app)/books/add')}
			class="interactive-primary flex h-fit w-fit flex-row items-center gap-1 rounded px-2 py-1"
		>
			<Plus size={16} />
			{_('actions.add')}
		</a>
	</div>
	<div
		class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
	>
		{#each data.books as book (book.id)}
			<BookCard {...book} />
		{/each}
	</div>
	<Pagination
		page={data.metadata.page}
		count={data.metadata.totalPages}
		onPageChange={handlePageChange}
	/>
</div>
