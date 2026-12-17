<script>
	import SettingsAppearance from '$lib/components/settings/SettingsAppearance.svelte';
	import Title from '$lib/components/shared/Title.svelte';
	import { _ } from '$lib/i18n/index.svelte';
</script>

<Title text={_('settings.settings')} />
<div class="flex h-full flex-col p-2 md:p-4">
	<h1 class="text-2xl font-bold">{_('settings.settings')}</h1>
	<SettingsAppearance />
</div>
