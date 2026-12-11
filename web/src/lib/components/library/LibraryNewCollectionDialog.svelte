<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { apiRoute } from '$lib/api';
	import { ERROR_CODES } from '$lib/api/error';
	import type { ApiError, ApiValidationError } from '$lib/api/types';
	import { enhance } from '$lib/enhance';
	import { _ } from '$lib/i18n/index.svelte';
	import { Plus } from '@lucide/svelte';
	import Button from '../shared/Button.svelte';
	import Dialog from '../shared/Dialog.svelte';
	import FormInput from '../shared/FormInput.svelte';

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

<Dialog
	bind:open
	onconfirm={() => newCollectionForm?.requestSubmit()}
	confirmLabel={_('actions.create')}
>
	{#snippet trigger({ props })}
		<Button {...props} class="flex flex-row items-center gap-1 px-2 py-1">
			<Plus size={16} />
			{_('collections.create')}
		</Button>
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
