<script lang="ts">
	import { ChevronLeft, ChevronRight } from '@lucide/svelte';
	import { Pagination } from 'bits-ui';

	type Props = Pagination.RootProps;

	const { page, count, onPageChange }: Props = $props();
</script>

<Pagination.Root {page} class="mt-2 self-center md:mt-4" {count} {onPageChange}>
	{#snippet children({ pages })}
		<div class="flex items-center">
			<Pagination.PrevButton
				class="text-foreground/85 hover:text-foreground/95 disabled:text-foreground/25"
			>
				<ChevronLeft />
			</Pagination.PrevButton>
			<div class="mx-4 flex items-center gap-2">
				{#each pages as page (page.key)}
					{#if page.type === 'ellipsis'}
						<div class="text-foreground-alt text-[15px] font-medium select-none">...</div>
					{:else}
						<Pagination.Page
							{page}
							class="inline-flex size-8 items-center justify-center rounded bg-transparent select-none hover:bg-primary/25 data-selected:bg-primary data-selected:text-primary-foreground"
						>
							{page.value}
						</Pagination.Page>
					{/if}
				{/each}
			</div>
			<Pagination.NextButton
				class="text-foreground/85 hover:text-foreground/95 disabled:text-foreground/25"
			>
				<ChevronRight />
			</Pagination.NextButton>
		</div>
	{/snippet}
</Pagination.Root>
