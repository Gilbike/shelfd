<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import BookCard from '$lib/components/books/BookCard.svelte';
	import CollectionRenameDialog from '$lib/components/collections/CollectionRenameDialog.svelte';
	import Button from '$lib/components/shared/Button.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { _ } from '$lib/i18n/index.svelte';
	import { EllipsisVertical, Eraser, Trash } from '@lucide/svelte';
	import { DropdownMenu } from 'bits-ui';
	import { fly } from 'svelte/transition';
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
	<div class="flex flex-row items-center justify-between">
		<h1 class="mb-2 text-2xl font-bold">{data.collection.name}</h1>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger class="cursor-pointer rounded p-1">
				<EllipsisVertical />
			</DropdownMenu.Trigger>

			<DropdownMenu.Content side="left" align="start" sideOffset={8} forceMount>
				{#snippet child({ wrapperProps, props, open })}
					{#if open}
						<div {...wrapperProps}>
							<div
								{...props}
								class="w-48 *:not-last:mb-1"
								transition:fly={{ duration: 160, opacity: 0, x: 20 }}
							>
								<DropdownMenu.Item>
									{#snippet child()}
										<CollectionRenameDialog collectionId={data.collection.id} />
									{/snippet}
								</DropdownMenu.Item>
								<DropdownMenu.Item onSelect={handleDeleteClick}>
									{#snippet child({ props })}
										<Button {...props} secondary class="flex flex-row items-center gap-1 px-2">
											<Trash size={16} />
											{_('actions.delete')}
										</Button>
									{/snippet}
								</DropdownMenu.Item>
							</div>
						</div>
					{/if}
				{/snippet}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
	<div
		class="grid min-h-0 flex-1 auto-rows-max grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
	>
		{#each data.collection.books as book (book.id)}
			<BookCard
				{...book}
				dropdown={[{ button: bookDropdown, onselect: () => handleBookDeleteClick(book.id) }]}
			/>
		{/each}
	</div>
</div>

{#snippet bookDropdown({ props }: { props: Record<string, unknown> })}
	<Button {...props} secondary class="flex flex-row items-center gap-1 px-2">
		<Eraser size={16} />
		{_('actions.remove')}
	</Button>
{/snippet}
