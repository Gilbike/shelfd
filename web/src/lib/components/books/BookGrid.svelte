<script lang="ts">
	import type { Book } from '$lib/api/types';
	import BookCard from './BookCard.svelte';

	interface BookGridProps {
		books: Book[];
	}

	const { books }: BookGridProps = $props();
</script>

<div
	class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
>
	{#each books as book (book.id)}
		<BookCard {...book} />
	{/each}
</div>
