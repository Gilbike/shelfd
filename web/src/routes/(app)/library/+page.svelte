<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { apiRoute } from '$lib/api';
	import { ERROR_CODES } from '$lib/api/error';
	import type { ApiError, ApiValidationError } from '$lib/api/types';
	import BookCard from '$lib/components/books/BookCard.svelte';
	import CollectionCard from '$lib/components/collections/CollectionCard.svelte';
	import Button from '$lib/components/shared/Button.svelte';
	import Dialog from '$lib/components/shared/Dialog.svelte';
	import FormInput from '$lib/components/shared/FormInput.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { enhance } from '$lib/enhance';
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

	let open = $state(false);
	let newCollectionForm: HTMLFormElement | undefined = $state();
	let errors: Record<string, ApiValidationError[]> = $state({});

	function handleError(error: ApiError) {
		if (error.code === ERROR_CODES.INVALID_INPUT) {
			errors = Object.fromEntries(
				Object.entries(error.details!).map((err) => [err[0], err[1] as ApiValidationError[]])
			);
		}
	}
</script>

<Title text={_('profile.library')} />
<div class="flex h-full flex-col p-4">
	<div class="flex flex-row items-center justify-between">
		<h1 class="mb-2 text-2xl font-bold">{_('profile.library')}</h1>
		<Dialog
			bind:open
			onconfirm={() => newCollectionForm?.requestSubmit()}
			confirmLabel={_('actions.create')}
		>
			{#snippet trigger({ props })}
				<Button {...props} class="w-fit! px-2 py-1">{_('collections.create')}</Button>
			{/snippet}

			{#snippet title()}
				{_('collections.create')}
			{/snippet}

			{#snippet description()}
				{_('collections.create_description')}
			{/snippet}

			<form
				bind:this={newCollectionForm}
				use:enhance={{
					route: apiRoute('collections.create'),
					onError: handleError,
					onSuccess: async () => {
						open = false;
						await invalidate('data:collections');
					}
				}}
				class="flex flex-col gap-2"
			>
				<FormInput label={_('common.name')} name="name" errors={errors['name']} />
			</form>
		</Dialog>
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
				<div
					class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
				>
					{#each tabData[tab] as book (book.id)}
						<BookCard {...book} />
					{/each}
				</div>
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
