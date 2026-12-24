<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import BookImage from '$lib/components/books/BookImage.svelte';
	import BookShelfSelect from '$lib/components/books/BookShelfSelect.svelte';
	import CollectionBookAddDialog from '$lib/components/collections/CollectionBookAddDialog.svelte';
	import Dropdown from '$lib/components/shared/Dropdown.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import type { SnippetProps } from '$lib/components/types';
	import { _ } from '$lib/i18n/index.svelte';
	import { Pencil, Trash } from '@lucide/svelte';
	import type { LayoutProps } from './$types';

	const { data }: LayoutProps = $props();
	const { id, title, cover_url, pages, authors, description, isbn, published_year, shelf } =
		$derived(data.book);

	let shelfName: string = $derived(shelf !== undefined ? shelf : 'not_added');

	async function handleDeleteClick() {
		const result = await api(apiRoute('books.delete', { id }));
		if (isApiError(result)) {
			// TODO: implement feedback
			return;
		}
		goto(resolve('/(app)/books'));
	}
</script>

<Title text={title} />
<div class="flex gap-4 p-4 not-md:flex-col">
	<div
		class="w-full not-md:mx-auto sm:max-w-1/2 sm:min-w-1/2 md:max-w-1/3 md:min-w-1/3 lg:max-w-1/4 lg:min-w-1/4 xl:max-w-1/5"
	>
		<BookImage url={cover_url} alt={title} />
	</div>
	<div class="flex-1">
		<div class="flex flex-row items-center justify-between">
			<div>
				<h1 class="text-2xl font-bold">{title}</h1>
				<p class="text-sm text-foreground/60">{authors.join(', ')}</p>
			</div>
			<Dropdown
				content={{ side: 'left', sideOffset: 8, align: 'start' }}
				items={[
					{ type: 'button', child: bookAddToCollectionDropdownItem },
					{ type: 'separator' },
					{ type: 'button', child: bookEditDropdownItem },
					{ type: 'button', content: bookDeleteDropdownItem, onselect: handleDeleteClick }
				]}
			/>
		</div>
		<BookShelfSelect bookId={id} currentShelf={shelfName} />

		{#if description}
			<p class="my-4 text-justify">{description}</p>
		{/if}
		<p>{_('books.pages', { pages })}</p>
		{#if isbn}
			<p><span class="font-semibold">ISBN:</span> {isbn}</p>
		{/if}
		{#if published_year}
			<p>
				<span class="font-semibold">{_('books.attributes.published_year')}:</span>
				{published_year}
			</p>
		{/if}
	</div>
</div>

{#snippet bookAddToCollectionDropdownItem()}
	<CollectionBookAddDialog bookId={id} />
{/snippet}

{#snippet bookEditDropdownItem({ props }: SnippetProps)}
	<a
		{...props}
		href={resolve('/(app)/books/[bid]/edit', { bid: id.toString() })}
		class="interactive-secondary flex w-full flex-row items-center gap-1 rounded p-1 px-2"
	>
		<Pencil size={16} />
		{_('actions.edit')}
	</a>
{/snippet}

{#snippet bookDeleteDropdownItem()}
	<Trash size={16} />
	{_('actions.delete')}
{/snippet}
