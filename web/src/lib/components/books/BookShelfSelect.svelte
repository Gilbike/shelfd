<script lang="ts">
	// TODO: add shelf name type safety
	import { invalidate } from '$app/navigation';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import { _ } from '$lib/i18n/index.svelte';
	import {
		BookBookmark,
		BookDashed,
		BookExclamationPoint,
		BookmarkX,
		BookOpen,
		BookOpenCheck,
		ChevronDown
	} from '@lucide/svelte';
	import Dropdown, { type DropdownItem } from '../shared/Dropdown.svelte';

	interface BookShelfSelectProps {
		bookId: number;
		currentShelf: string;
	}

	const { currentShelf, bookId }: BookShelfSelectProps = $props();

	const allDropdownItems: Record<string, DropdownItem> = {
		want_to_read: {
			type: 'button',
			content: bookWantToRead,
			onselect: () => handleShelfClick('want_to_read')
		},
		currently_reading: {
			type: 'button',
			content: bookCurrentlyReading,
			onselect: () => handleShelfClick('currently_reading')
		},
		backlog: {
			type: 'button',
			content: bookBacklog,
			onselect: () => handleShelfClick('backlog')
		},
		completed: {
			type: 'button',
			content: bookCompleted,
			onselect: () => handleShelfClick('completed')
		},
		not_added: {
			type: 'button',
			content: bookRemoveFromShelf,
			onselect: () => handleShelfRemoveClick()
		}
	};

	const dropdownItems = $derived(
		Object.entries(allDropdownItems)
			.filter((item) => item[0] != currentShelf)
			.map((item) => item[1])
	);

	async function handleShelfClick(shelf: string) {
		const result = await api(apiRoute('books.shelf.set', { id: bookId }), {
			body: JSON.stringify({ shelf })
		});
		if (isApiError(result)) {
			// TODO: implment feedback
			return;
		}
		await invalidate('data:book');
	}

	async function handleShelfRemoveClick() {
		const result = await api(apiRoute('books.shelf.remove', { id: bookId }));
		if (isApiError(result)) {
			// TODO: implment feedback
			return;
		}
		await invalidate('data:book');
	}
</script>

<div class="mt-2 flex w-fit flex-row overflow-hidden rounded border border-border">
	<p class="flex flex-row items-center gap-2 border-r border-r-border px-2 py-2">
		{@render collectionBadge(currentShelf)}
	</p>
	<Dropdown
		triggerChild={ChevronDown}
		trigger={{ class: 'interactive-secondary cursor-pointer px-2' }}
		content={{ side: 'bottom', align: 'end', sideOffset: 8 }}
		items={dropdownItems}
	/>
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
	{:else if collection == 'remove'}
		<BookmarkX size={16} />
		{_('books.shelfs.remove')}
	{/if}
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

{#snippet bookRemoveFromShelf()}
	{@render collectionBadge('remove')}
{/snippet}
