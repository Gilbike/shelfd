<script lang="ts">
	import BookGrid from '$lib/components/books/BookGrid.svelte';
	import CollectionCard from '$lib/components/collections/CollectionCard.svelte';
	import LibraryNewCollectionDialog from '$lib/components/library/LibraryNewCollectionDialog.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { _ } from '$lib/i18n/index.svelte';
	import {
		BookBookmark,
		BookDashed,
		BookExclamationPoint,
		BookOpen,
		BookOpenCheck,
		List
	} from '@lucide/svelte';
	import { Separator, Tabs } from 'bits-ui';
	import type { PageProps } from './$types';

	const tabs = ['want_to_read', 'currently_reading', 'completed', 'backlog'];

	const { data }: PageProps = $props();

	const tabData = $derived.by(() =>
		Object.fromEntries(tabs.map((tab) => [tab, data.books.filter((x) => x.shelf === tab)]))
	);
</script>

<Title text={_('profile.library')} />
<div class="flex h-full flex-col p-2 md:p-4">
	<div class="flex items-center justify-between not-md:mb-2 not-md:flex-col not-md:items-start">
		<h1 class="mb-2 text-2xl font-bold">{_('profile.library')}</h1>
		<LibraryNewCollectionDialog />
	</div>
	<Tabs.Root value="want_to_read">
		<Tabs.List class="relative mb-2 flex w-full max-w-full flex-row gap-2 overflow-x-auto">
			<Tabs.Trigger
				value="collections"
				class="flex shrink-0 flex-row items-center gap-2 rounded border-b-2 border-b-transparent px-4 py-2 data-[state=active]:bg-secondary"
			>
				<List size={16} />
				{_('collections.collections')}
			</Tabs.Trigger>
			<Separator.Root orientation="vertical" decorative class="my-2 w-px self-stretch bg-border" />
			{#each tabs as tab (tab)}
				<Tabs.Trigger
					value={tab}
					class="flex shrink-0 flex-row items-center gap-2 rounded border-b-2 border-b-transparent px-4 py-2 data-[state=active]:bg-secondary"
				>
					{@render collectionBadge(tab, tabData[tab].length)}
				</Tabs.Trigger>
			{/each}
		</Tabs.List>
		{#each tabs as tab (tab)}
			<Tabs.Content value={tab}>
				<BookGrid books={tabData[tab]} />
			</Tabs.Content>
		{/each}
		<Tabs.Content value="collections">
			<div class="flex flex-row flex-wrap gap-2">
				{#each data.collections as collection (collection.id)}
					<CollectionCard {...collection} />
				{/each}
			</div>
		</Tabs.Content>
	</Tabs.Root>
</div>

{#snippet collectionBadge(collection: string, count: number)}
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
	{#if count > 0}
		({count})
	{/if}
{/snippet}
