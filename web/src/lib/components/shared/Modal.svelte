<script lang="ts">
	import { _ } from '$lib/i18n/index.svelte';
	import { Dialog, Separator } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import Button from './Button.svelte';

	type SnippetWithProps = Snippet<
		[
			{
				props: Record<string, unknown>;
			}
		]
	>;

	interface ModalProps {
		open?: boolean;
		trigger: SnippetWithProps;
		title: Snippet;
		description?: Snippet;
		children?: Snippet;
		closeAction?: 'cancel';
		confirmLabel?: string;
		onconfirm?: () => void;
	}

	type Props = ModalProps & Dialog.RootProps;

	let {
		open = $bindable(false),
		trigger,
		title,
		description,
		children,
		closeAction,
		confirmLabel,
		onconfirm,
		...restProps
	}: Props = $props();

	const closeLabel = $derived.by(() => {
		switch (closeAction) {
			case 'cancel':
				return _('actions.cancel');
			default:
				return _('actions.close');
		}
	});
</script>

<Dialog.Root bind:open {...restProps}>
	<Dialog.Trigger class="interactive-primary cursor-pointer rounded px-2 py-1">
		{#snippet child({ props })}
			{@render trigger({ props })}
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-black/75" />
		<Dialog.Content
			class="fixed top-[50%] left-[50%] z-50 h-fit min-w-11/12 translate-[-50%] rounded bg-background px-4 py-2 md:min-w-1/2 lg:min-w-1/4"
		>
			<Dialog.Title class="mt-2 flex flex-row items-center justify-between text-xl font-semibold">
				{@render title()}
			</Dialog.Title>
			<Separator.Root
				orientation="horizontal"
				decorative={false}
				class="my-4 h-0 border-t border-border bg-transparent"
			/>
			{#if description !== undefined}
				<Dialog.Description class="mb-4 text-foreground/60">
					{@render description()}
				</Dialog.Description>
			{/if}

			{@render children?.()}
			<div class="mt-4 flex flex-row items-center gap-2">
				<Dialog.Close class="interactive-secondary flex-1 cursor-pointer rounded py-1">
					{closeLabel}
				</Dialog.Close>
				{#if onconfirm !== undefined && confirmLabel !== undefined}
					<Button class="flex-1" onclick={onconfirm}>{confirmLabel}</Button>
				{/if}
			</div>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
