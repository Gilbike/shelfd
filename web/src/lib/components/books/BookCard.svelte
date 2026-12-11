<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Book } from '$lib/api/types';
	import { _ } from '$lib/i18n/index.svelte';
	import Dropdown, { type DropdownItem } from '../shared/Dropdown.svelte';
	import BookImage from './BookImage.svelte';

	interface BookCardProps {
		dropdown?: DropdownItem[];
	}

	type Props = Book & BookCardProps;

	const { id, title, authors, pages, cover_url, dropdown }: Props = $props();
</script>

<a
	href={resolve('/(app)/books/[bid]', { bid: id.toString() })}
	class="flex basis-11/12 flex-col overflow-hidden rounded border border-border bg-surface sm:basis-1/3 md:basis-1/4 lg:basis-1/5 xl:basis-1/6"
>
	<div class="flex-1 bg-secondary p-10">
		<div class="flex aspect-1/1.5 w-full items-center justify-center">
			<BookImage url={cover_url} alt={title} />
		</div>
	</div>
	<div class="flex flex-row items-start justify-between border-t border-border p-2">
		<div class="h-fit">
			<p>{title}</p>
			<p class="text-sm text-foreground/60">{authors.join(', ')}</p>
			<p>{_('books.pages', { pages })}</p>
		</div>
		{#if dropdown !== undefined}
			<Dropdown content={{ side: 'left', align: 'center', sideOffset: 8 }} items={dropdown} />
		{/if}
	</div>
</a>
