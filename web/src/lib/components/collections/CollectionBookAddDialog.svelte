<script lang="ts">
	import { api, apiRoute } from '$lib/api';
	import { ERROR_CODES, handleApiError, isApiError } from '$lib/api/error';
	import type { CollectionListForUserResponse } from '$lib/api/types';
	import { _ } from '$lib/i18n/index.svelte';
	import { Plus } from '@lucide/svelte';
	import Button from '../shared/Button.svelte';
	import Dialog from '../shared/Dialog.svelte';
	import Select from '../shared/Select.svelte';

	interface CollectionBookAddDialogProps {
		bookId: number;
	}

	const { bookId }: CollectionBookAddDialogProps = $props();

	let userCollections: { label: string; value: string; disabled: boolean }[] = $state([]);
	let selectedCollection = $state('');
	let open = $state(false);

	async function fetchCollections() {
		const collections = await api<CollectionListForUserResponse>(apiRoute('user.collections'));
		if (isApiError(collections)) {
			return;
		}

		userCollections = collections.data.map((x) => ({
			label: x.name,
			value: x.id,
			disabled: false
		}));
	}

	async function submitAdd() {
		if (selectedCollection === '') {
			// TODO: add feedback
			return;
		}
		const response = await api(apiRoute('collections.books.add', { id: selectedCollection }), {
			body: JSON.stringify({ book_id: bookId })
		});

		if (isApiError(response)) {
			if (response.code === ERROR_CODES.ALREADY_EXISTS) {
				open = false;
				// TODO: already added, it can be silent, but should notify with a toast
				return;
			}
			handleApiError(response);
			return;
		}

		open = false;
		// TODO: add toast/any feedback
	}
</script>

<Dialog
	bind:open
	confirmLabel={_('actions.add')}
	onconfirm={() => submitAdd()}
	onOpenChange={(isOpen) => {
		if (isOpen) fetchCollections();
	}}
>
	{#snippet trigger({ props })}
		<Button {...props} secondary class="flex w-full flex-row items-center gap-1 px-2 py-1">
			<Plus size={16} />
			{_('collections.add_to')}
		</Button>
	{/snippet}

	{#snippet title()}
		{_('collections.add_to')}
	{/snippet}

	<Select
		bind:value={selectedCollection}
		placeholder={_('collections.select_placeholder')}
		items={userCollections}
		class="w-full"
	/>
</Dialog>
