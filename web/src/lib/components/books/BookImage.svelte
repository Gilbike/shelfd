<script lang="ts">
	import { _ } from '$lib/i18n/index.svelte';

	interface BookImageProps {
		url?: string;
		alt: string;
	}

	const props: BookImageProps = $props();
</script>

{#if props.url == undefined}
	<div
		class="flex aspect-1/1.5 w-full items-center justify-center rounded border border-dashed border-primary text-sm font-light text-foreground/60"
	>
		{_('books.no_cover')}
	</div>
{:else}
	<img
		alt={props.alt}
		src={props.url}
		class="h-auto w-full rounded border border-border not-md:mx-auto"
	/>
{/if}
