<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import CollectionBookAddDialog from '$lib/components/collections/CollectionBookAddDialog.svelte';
	import Dropdown from '$lib/components/shared/Dropdown.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import type { SnippetProps } from '$lib/components/types';
	import { _ } from '$lib/i18n/index.svelte';
	import {
		BookBookmark,
		BookDashed,
		BookExclamationPoint,
		BookOpen,
		BookOpenCheck,
		ChevronDown,
		Pencil,
		Trash
	} from '@lucide/svelte';
	import type { LayoutProps } from './$types';

	const { data }: LayoutProps = $props();
	const { id, title, cover_url, pages, authors, description, isbn, published_year, shelf } =
		$derived(data.book);

	let collectionName: string = $derived(shelf !== undefined ? shelf : 'not_added');

	async function handleDeleteClick() {
		const result = await api(apiRoute('books.delete', { id }));
		if (isApiError(result)) {
			// TODO: implement feedback
			return;
		}
		goto(resolve('/(app)/books'));
	}

	async function handleShelfClick(shelf: string) {
		const result = await api(apiRoute('books.shelf.set', { id }), {
			body: JSON.stringify({ shelf })
		});
		if (isApiError(result)) {
			// TODO: implment feedback
			return;
		}
		await invalidate('data:book');
	}
</script>

<Title text={title} />
<div class="flex gap-4 p-4 not-md:flex-col">
	{#if cover_url == null}
		<div
			class="flex aspect-1/1.5 w-full items-center justify-center rounded border border-dashed border-primary text-sm font-light text-foreground/60 not-md:mx-auto sm:max-w-1/2 sm:min-w-1/2 md:max-w-1/3 md:min-w-1/3 lg:max-w-1/4 lg:min-w-1/4 xl:max-w-1/5"
		>
			{_('books.no_cover')}
		</div>
	{:else}
		<img
			alt={title}
			src={cover_url}
			class="w-full rounded border border-border not-md:mx-auto sm:max-w-1/2 sm:min-w-1/2 md:max-w-1/3 md:min-w-1/3 lg:max-w-1/4 lg:min-w-1/4 xl:max-w-1/5"
		/>
	{/if}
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
		<div class="mt-2 flex w-fit flex-row overflow-hidden rounded border border-border">
			<p class="flex flex-row items-center gap-2 border-r border-r-border px-2 py-2">
				{@render collectionBadge(collectionName)}
			</p>
			<Dropdown
				triggerChild={ChevronDown}
				trigger={{ class: 'interactive-secondary cursor-pointer px-2' }}
				content={{ side: 'bottom', align: 'end', sideOffset: 8 }}
				items={[
					{
						type: 'button',
						content: bookWantToRead,
						onselect: () => handleShelfClick('want_to_read')
					},
					{
						type: 'button',
						content: bookCurrentlyReading,
						onselect: () => handleShelfClick('currently_reading')
					},
					{
						type: 'button',
						content: bookBacklog,
						onselect: () => handleShelfClick('backlog')
					},
					{
						type: 'button',
						content: bookCompleted,
						onselect: () => handleShelfClick('completed')
					}
				]}
			/>
		</div>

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

{#snippet collectionBadge(collection: string)}
	{#if collection == 'want_to_read'}
		<BookBookmark size={16} />
		{_('books.shelfs.want_to_read')}
	{:else if collection == 'currently_reading'}
		<BookOpen size={16} />
		{_('books.shelfs.currently_reading')}
	{:else if collection == 'backlog'}
		<BookExclamationPoint size={16} />
		{_('books.shelfs.backlog')}
	{:else if collection == 'completed'}
		<BookOpenCheck size={16} />
		{_('books.shelfs.completed')}
	{:else if collection == 'not_added'}
		<BookDashed size={16} />
		{_('books.shelfs.not_added')}
	{/if}
{/snippet}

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

{#snippet bookWantToRead()}
	{@render collectionBadge('want_to_read')}
{/snippet}

{#snippet bookCurrentlyReading()}
	{@render collectionBadge('currently_reading')}
{/snippet}

{#snippet bookBacklog()}
	{@render collectionBadge('backlog')}
{/snippet}

{#snippet bookCompleted()}
	{@render collectionBadge('completed')}
{/snippet}
