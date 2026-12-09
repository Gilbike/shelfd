<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { type ResolvedPathname } from '$app/types';
	import { api, apiRoute } from '$lib/api';
	import { isApiError } from '$lib/api/error';
	import { _ } from '$lib/i18n/index.svelte';
	import { BookCopy, LibraryBig, LogOut, User } from '@lucide/svelte';
	import { DropdownMenu, Tooltip } from 'bits-ui';
	import { type Component } from 'svelte';
	import { fly } from 'svelte/transition';
	import Button from './Button.svelte';

	const initial = $derived(
		page.data.user.display_name
			.split(' ')
			.map((x) => x.at(0)?.toUpperCase())
			.join('')
			.slice(0, 2)
	);

	async function handleLogout() {
		const result = await api(apiRoute('user.logout'));
		if (isApiError(result)) {
			console.error(`Failed to logout: ${result.code}`);
			return;
		}
		goto(resolve('/(auth)/auth'));
	}
</script>

<nav
	class="flex flex-row justify-between border-r border-r-border bg-surface px-4 py-2 md:flex-col md:py-4"
>
	<div class="flex gap-2 md:flex-col">
		{@render item({ path: resolve('/(app)/books'), label: _('books.books'), icon: BookCopy })}
		{@render item({
			path: resolve('/(app)/library'),
			label: _('profile.library'),
			icon: LibraryBig
		})}
	</div>

	<DropdownMenu.Root>
		<DropdownMenu.Trigger class="interactive-secondary cursor-pointer rounded p-2">
			{#snippet child({ props })}
				<div class="flex flex-col items-center">
					<button {...props}>
						<User />
					</button>
					<p class="mt-0.5 text-xs text-foreground/60 md:hidden">{_('profile.profile')}</p>
				</div>
			{/snippet}
		</DropdownMenu.Trigger>

		<DropdownMenu.Content side="right" align="end" sideOffset={8} forceMount>
			{#snippet child({ wrapperProps, props, open })}
				{#if open}
					<div {...wrapperProps}>
						<div {...props} class="w-48" transition:fly={{ duration: 160, opacity: 0, x: -20 }}>
							<DropdownMenu.Item class="mb-2 flex flex-row items-center gap-1">
								<div
									class="flex size-8 items-center justify-center rounded-xl bg-primary text-primary-foreground"
								>
									{initial}
								</div>
								<div class="font-semibold">{page.data.user.display_name}</div>
							</DropdownMenu.Item>
							<DropdownMenu.Item onSelect={handleLogout}>
								{#snippet child({ props })}
									<Button {...props} secondary class="flex w-full flex-row items-center gap-1 px-2">
										<LogOut size={16} />
										{_('auth.logout')}
									</Button>
								{/snippet}
							</DropdownMenu.Item>
						</div>
					</div>
				{/if}
			{/snippet}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
</nav>

{#snippet item({
	path,
	label,
	icon: Icon
}: {
	path: ResolvedPathname;
	label: string;
	icon: Component;
})}
	<Tooltip.Provider delayDuration={200} disableHoverableContent={true}>
		<Tooltip.Root>
			<Tooltip.Trigger>
				<a href={path} class="interactive-secondary mx-auto block w-fit cursor-pointer rounded p-2">
					<Icon />
				</a>
				<p class="mt-0.5 text-xs text-foreground/60 md:hidden">
					{label}
				</p>
			</Tooltip.Trigger>
			<Tooltip.Portal>
				<Tooltip.Content side="right" forceMount>
					{#snippet child({ wrapperProps, props, open })}
						{#if open}
							<div {...wrapperProps} class="z-50">
								<div
									{...props}
									class="rounded bg-secondary shadow-lg"
									transition:fly={{ x: -20, opacity: 0, duration: 160 }}
								>
									<Tooltip.Arrow class="text-secondary" />
									<p class="p-2">
										{label}
									</p>
								</div>
							</div>
						{/if}
					{/snippet}
				</Tooltip.Content>
			</Tooltip.Portal>
		</Tooltip.Root>
	</Tooltip.Provider>
{/snippet}
