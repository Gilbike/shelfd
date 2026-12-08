<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Book } from '$lib/api/types';
	import { _ } from '$lib/i18n/index.svelte';
	import { EllipsisVertical } from '@lucide/svelte';
	import { DropdownMenu } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { fly } from 'svelte/transition';

	interface BookCardProps {
		dropdown?: { onselect: () => void; button: Snippet<[{ props: Record<string, unknown> }]> }[];
	}

	type Props = Book & BookCardProps;

	const { id, title, authors, pages, cover_url, dropdown }: Props = $props();
</script>

<a
	href={resolve('/(app)/books/[bid]', { bid: id.toString() })}
	class="flex basis-11/12 flex-col overflow-hidden rounded border border-border bg-surface sm:basis-1/3 md:basis-1/4 lg:basis-1/5 xl:basis-1/6"
>
	<div class="flex-1 bg-secondary p-10">
		<div class="flex aspect-1/1.5 w-full items-center justify-center">
			{#if cover_url == null}
				<div
					class="flex h-full w-full items-center justify-center rounded border border-dashed border-primary text-sm font-light text-foreground/60"
				>
					{_('books.no_cover')}
				</div>
			{:else}
				<img alt={title} src={cover_url} class=" w-full rounded border border-border" />
			{/if}
		</div>
	</div>
	<div class="flex flex-row items-start justify-between border-t border-border p-2">
		<div class="h-fit">
			<p>{title}</p>
			<p class="text-sm text-foreground/60">{authors.join(', ')}</p>
			<p>{_('books.pages', { pages })}</p>
		</div>
		{#if dropdown !== undefined}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger class="cursor-pointer rounded p-1">
					<EllipsisVertical size={20} />
				</DropdownMenu.Trigger>

				<DropdownMenu.Portal>
					<DropdownMenu.Content side="left" align="start" sideOffset={8} forceMount>
						{#snippet child({ wrapperProps, props, open })}
							{#if open}
								<div {...wrapperProps}>
									<div
										{...props}
										class="w-48 *:not-last:mb-1"
										transition:fly={{ duration: 160, opacity: 0, x: 20 }}
									>
										{#each dropdown as item, index (index)}
											<DropdownMenu.Item onSelect={item.onselect}>
												{#snippet child({ props })}
													{@render item.button({ props })}
												{/snippet}
											</DropdownMenu.Item>
										{/each}
									</div>
								</div>
							{/if}
						{/snippet}
					</DropdownMenu.Content>
				</DropdownMenu.Portal>
			</DropdownMenu.Root>
		{/if}
	</div>
</a>
