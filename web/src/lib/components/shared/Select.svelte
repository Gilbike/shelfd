<script lang="ts">
	import { Check, ChevronDown, ChevronUp } from '@lucide/svelte';
	import { Select, type SelectSingleRootProps, type WithoutChildren } from 'bits-ui';
	import clsx from 'clsx';

	type Item = { label: string; value: string; disabled: boolean };

	interface SelectProps {
		items: Item[];
		placeholder?: string;
	}

	type Props = Omit<WithoutChildren<SelectSingleRootProps>, 'type'> & SelectProps;

	let { value = $bindable(), items, placeholder, ...rest }: Props = $props();

	const triggerStyles = $derived(
		clsx(
			'flex flex-row items-center justify-between rounded border border-border bg-secondary px-2 py-1 select-none data-placeholder:text-foreground/60',
			rest.class
		)
	);
</script>

<Select.Root bind:value={value as never} type="single" {items} {...rest}>
	<Select.Trigger class={triggerStyles} aria-label={placeholder}>
		<Select.Value {placeholder} />
		<ChevronDown size={16} />
	</Select.Trigger>
	<Select.Portal>
		<Select.Content
			class="focus-override z-50 max-h-(--bits-select-content-available-height) w-(--bits-select-anchor-width) min-w-(--bits-select-anchor-width) rounded border border-border bg-surface p-2 shadow outline-hidden select-none"
			sideOffset={10}
		>
			<Select.ScrollUpButton class="flex w-full items-center justify-center">
				<ChevronUp />
			</Select.ScrollUpButton>
			<Select.Viewport class="flex flex-col gap-1">
				{#each items as { value, label, disabled } (value)}
					<Select.Item
						class="interactive-secondary flex w-full flex-row items-center gap-1 rounded p-1 px-2 outline-hidden select-none data-disabled:opacity-60"
						{value}
						{label}
						{disabled}
					>
						{#snippet children({ selected })}
							<span>{label}</span>
							{#if selected}
								<Check size={16} />
							{/if}
						{/snippet}
					</Select.Item>
				{/each}
			</Select.Viewport>
			<Select.ScrollDownButton class="flex w-full items-center justify-center">
				<ChevronDown />
			</Select.ScrollDownButton>
		</Select.Content>
	</Select.Portal>
</Select.Root>
