<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import BookGrid from '$lib/components/books/BookGrid.svelte';
	import CollectionRenameDialog from '$lib/components/collections/CollectionRenameDialog.svelte';
	import Button from '$lib/components/shared/Button.svelte';
	import Dropdown from '$lib/components/shared/Dropdown.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { _ } from '$lib/i18n/index.svelte';
	import { Eraser, Trash } from '@lucide/svelte';
	import type { PageProps } from './$types';

	const { data }: PageProps = $props();

	async function handleDeleteClick() {
		const result = await api(apiRoute('collections.delete', { id: data.collection.id }));
		if (isApiError(result)) {
			// TODO: implement feedback
			return;
		}
		goto(resolve('/(app)/library'));
	}

	async function handleBookDeleteClick(bookId: number) {
		const result = await api(
			apiRoute('collections.books.delete', { id: data.collection.id, bid: bookId })
		);
		if (isApiError(result)) {
			// TODO: implement feedback
			return;
		}
		await invalidate('data:collection');
	}
</script>

<Title text={data.collection.name} />
<div class="flex h-full flex-col p-4">
	<div class="mb-4 flex flex-row items-center justify-between">
		<h1 class="mb-2 text-2xl font-bold">{data.collection.name}</h1>
		<Dropdown
			content={{ side: 'left', align: 'start', sideOffset: 8 }}
			items={[
				{ type: 'button', child: renameDropdownItem },
				{ type: 'button', content: deleteDropdownItem, onselect: handleDeleteClick }
			]}
		/>
	</div>
	<BookGrid books={data.collection.books} />
</div>

{#snippet bookDropdown({ props }: { props: Record<string, unknown> })}
	<Button {...props} secondary class="flex flex-row items-center gap-1 px-2">
		<Eraser size={16} />
		{_('actions.remove')}
	</Button>
{/snippet}

{#snippet renameDropdownItem()}
	<CollectionRenameDialog collectionId={data.collection.id} />
{/snippet}

{#snippet deleteDropdownItem()}
	<Trash size={16} />
	{_('actions.delete')}
{/snippet}
