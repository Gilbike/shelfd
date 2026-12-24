<script lang="ts">
	import { EllipsisVertical } from '@lucide/svelte';
	import { DropdownMenu } from 'bits-ui';
	import type { Component, Snippet } from 'svelte';
	import { fly } from 'svelte/transition';
	import type { SnippetWithProps } from '../types';

	type DropdownSeparatorItem = {
		type: 'separator';
	};
	type DropdownContentItem = {
		type: 'content';
		content: Snippet;
	};
	type DropdownButtonItem = {
		type: 'button';
		content: Snippet;
		onselect?: () => void;
	};
	type DropdownCustomButtonItem = {
		type: 'button';
		child: SnippetWithProps;
		onselect?: () => void;
	};
	export type DropdownItem =
		DropdownSeparatorItem | DropdownContentItem | DropdownCustomButtonItem | DropdownButtonItem;

	interface DropdownProps {
		triggerChild?: Component;
		trigger?: DropdownMenu.TriggerProps;
		root?: DropdownMenu.RootProps;
		content?: DropdownMenu.ContentProps;
		items: DropdownItem[];
	}

	type Props = DropdownProps;

	const {
		root,
		content,
		items,
		trigger,
		triggerChild: Trigger = EllipsisVertical
	}: Props = $props();

	let open = $state(false);

	const { animationX, animationY } = $derived.by(() => {
		const side = content?.side || 'bottom';
		switch (side) {
			case 'top':
				return { animationX: 0, animationY: 20 };
			case 'right':
				return { animationX: -20, animationY: 0 };
			case 'bottom':
				return { animationX: 0, animationY: -20 };
			case 'left':
				return { animationX: 20, animationY: 0 };
		}
	});
</script>

<DropdownMenu.Root {...root} bind:open>
	<DropdownMenu.Trigger class="cursor-pointer p-1" {...trigger}>
		<Trigger />
	</DropdownMenu.Trigger>

	<DropdownMenu.Portal>
		<DropdownMenu.Content {...content} forceMount>
			{#snippet child({ wrapperProps, props, open: isOpen })}
				{#if isOpen}
					<div {...wrapperProps}>
						<div
							{...props}
							class="min-w-48 rounded border border-border bg-surface p-2 shadow *:not-last:mb-1"
							transition:fly={{ duration: 150, opacity: 0, x: animationX, y: animationY }}
						>
							{#each items as item, index (index)}
								{#if item.type == 'separator'}
									<DropdownMenu.Separator class="mt-2 mb-2! h-px bg-border" />
								{:else if item.type == 'content'}
									<DropdownMenu.Item>
										{@render item.content()}
									</DropdownMenu.Item>
								{:else if item.type == 'button'}
									{#if 'child' in item && item.child}
										<DropdownMenu.Item
											onSelect={() => {
												item.onselect?.();
												open = false;
											}}
										>
											{#snippet child({ props })}
												{@render item.child({ props })}
											{/snippet}
										</DropdownMenu.Item>
									{:else if 'content' in item && item.content}
										<DropdownMenu.Item
											onSelect={() => {
												item.onselect?.();
												open = false;
											}}
											class="interactive-secondary flex cursor-pointer flex-row items-center gap-1 rounded px-2 py-1"
										>
											{@render item.content()}
										</DropdownMenu.Item>
									{/if}
								{/if}
							{/each}
						</div>
					</div>
				{/if}
			{/snippet}
		</DropdownMenu.Content>
	</DropdownMenu.Portal>
</DropdownMenu.Root>
