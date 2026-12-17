<script lang="ts">
	import { _, type TranslationKey } from '$lib/i18n/index.svelte';
	import { themes } from '$lib/themes';
	import { Separator } from 'bits-ui';
	import Select from '../shared/Select.svelte';

	const themeItems = themes.map((theme) => ({
		label: _(`settings.appearance.theme-${theme.translationKey}` as TranslationKey),
		value: theme.cssName,
		disabled: false
	}));

	const value = localStorage.getItem('theme') || 'system';

	function handleValueChange(value: string) {
		localStorage.setItem('theme', value);
		document.documentElement.setAttribute('data-theme', value);
	}
</script>

<h2 class="mt-2 text-xl font-medium">{_('settings.appearance.appearance')}</h2>
<Separator.Root
	orientation="horizontal"
	decorative={false}
	class="mt-2 mb-4 h-0 border-t border-border bg-transparent"
/>
<div class="flex justify-between gap-1 not-sm:flex-col sm:items-center">
	<p>{_('settings.appearance.theme')}</p>
	<Select
		class="min-w-full sm:min-w-48"
		items={themeItems}
		{value}
		onValueChange={handleValueChange}
	/>
</div>
