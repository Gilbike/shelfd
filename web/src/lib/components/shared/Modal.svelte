<script lang="ts">
	import { X } from '@lucide/svelte';
	import { Dialog, Separator } from 'bits-ui';
	import type { Snippet } from 'svelte';

	interface ModalProps {
		triggerLabel: string;
		title: Snippet;
		description?: Snippet;
		open?: boolean;
		children?: Snippet;
	}

	type Props = ModalProps & Dialog.RootProps;

	let {
		open = $bindable(false),
		triggerLabel,
		title,
		description,
		children,
		...restProps
	}: Props = $props();
</script>

<Dialog.Root bind:open {...restProps}>
	<Dialog.Trigger class="interactive-primary cursor-pointer rounded px-2 py-1">
		{triggerLabel}
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-black/75" />
		<Dialog.Content
			class="fixed top-[50%] left-[50%] z-50 h-fit min-w-1/4 translate-[-50%] rounded bg-background px-4 py-2 not-md:min-w-11/12"
		>
			<Dialog.Title class="mt-2 flex flex-row items-center justify-between text-xl font-semibold">
				{@render title()}
				<Dialog.Close class="cursor-pointer">
					<X /><span class="sr-only">Close dialog</span>
				</Dialog.Close>
			</Dialog.Title>
			<Separator.Root
				orientation="horizontal"
				decorative={false}
				class="my-4 h-px w-full shrink-0 bg-border"
			/>
			{#if description !== undefined}
				<Dialog.Description class="mb-4">
					{@render description()}
				</Dialog.Description>
			{/if}
			{@render children?.()}
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
