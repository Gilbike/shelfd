<script lang="ts">
	import type { Book } from '$lib/api/types';
	import type { DropdownItem } from '../shared/Dropdown.svelte';
	import BookCard from './BookCard.svelte';

	type ParameterizedDropdownItem = DropdownItem & {
		onselectWithBookId?: (bookId: number) => void;
	};

	interface BookGridProps {
		books: Book[];
		bookDropdownItems?: ParameterizedDropdownItem[];
	}

	const { books, bookDropdownItems }: BookGridProps = $props();

	function getDropdownPropForBook(bookId: number) {
		if (bookDropdownItems === undefined) return undefined;

		return bookDropdownItems.map((item) => {
			if (item.type == 'button') {
				return {
					...item,
					onselect: () => item.onselectWithBookId?.(bookId)
				};
			}
			return item;
		});
	}
</script>

<div
	class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
>
	{#each books as book (book.id)}
		<BookCard {...book} dropdown={getDropdownPropForBook(book.id)} />
	{/each}
</div>
