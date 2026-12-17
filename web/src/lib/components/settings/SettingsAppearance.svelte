<script lang="ts">
	import { _ } from '$lib/i18n/index.svelte';
	import { Separator } from 'bits-ui';
	import Select from '../shared/Select.svelte';

	const themes = [
		{ label: _('settings.appearance.theme-system'), value: 'system', disabled: false },
		{ label: _('settings.appearance.theme-light'), value: 'light', disabled: false },
		{ label: _('settings.appearance.theme-dark'), value: 'dark', disabled: false }
	];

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
	<Select class="min-w-full sm:min-w-48" items={themes} {value} onValueChange={handleValueChange} />
</div>
