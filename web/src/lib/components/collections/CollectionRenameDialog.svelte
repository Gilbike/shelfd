<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { apiRoute } from '$lib/api';
	import { ERROR_CODES } from '$lib/api/error';
	import type { ApiError, ApiValidationError } from '$lib/api/types';
	import { enhance } from '$lib/enhance';
	import { _ } from '$lib/i18n/index.svelte';
	import { Pencil } from '@lucide/svelte';
	import Button from '../shared/Button.svelte';
	import Dialog from '../shared/Dialog.svelte';
	import FormInput from '../shared/FormInput.svelte';

	interface CollectionRenameDialogProps {
		collectionId: string;
	}

	const { collectionId }: CollectionRenameDialogProps = $props();

	let open = $state(false);
	let form: HTMLFormElement | undefined = $state();
	let errors: Record<string, ApiValidationError[]> = $state({});

	function handleError(error: ApiError) {
		if (error.code === ERROR_CODES.INVALID_INPUT) {
			errors = Object.fromEntries(
				Object.entries(error.details!).map((err) => [err[0], err[1] as ApiValidationError[]])
			);
		}
	}

	async function handleSuccess() {
		open = false;
		await invalidate('data:collection');
	}
</script>

<Dialog bind:open confirmLabel={_('actions.rename')} onconfirm={() => form?.requestSubmit()}>
	{#snippet trigger({ props })}
		<Button {...props} secondary class="flex w-full flex-row items-center gap-1 px-2 py-1">
			<Pencil size={16} />
			{_('actions.rename')}
		</Button>
	{/snippet}

	{#snippet title()}
		{_('collections.rename')}
	{/snippet}

	<form
		bind:this={form}
		use:enhance={{
			route: apiRoute('collections.update', { id: collectionId }),
			onError: handleError,
			onSuccess: () => handleSuccess()
		}}
	>
		<FormInput label={_('common.name')} name="name" errors={errors['name']} />
	</form>
</Dialog>
