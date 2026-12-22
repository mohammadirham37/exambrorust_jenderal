<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '#lib/api.js';
	import { session } from '#lib/session.svelte.js';
	import AppSidebar from '#lib/components/AppSidebar.svelte';
	import Brand from '#lib/components/Brand.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Separator } from '#lib/components/ui/separator/index.js';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let phase = $state<'loading' | 'ready' | 'guest'>('loading');
	let error = $state('');

	// Tutorial bisa dibaca tanpa login.
	const open = $derived(page.url.pathname.startsWith('/tutorial'));
	const title = $derived(
		open ? 'Tutorial' : page.url.pathname.startsWith('/admin') ? 'Superadmin' : 'Dashboard'
	);

	onMount(async () => {
		try {
			session.me = await api.me();
			phase = 'ready';
		} catch (e) {
			session.me = undefined;
			if (open) phase = 'guest';
			else if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = (e as Error).message;
		}
	});
</script>

{#if phase === 'ready' && session.me}
	<Sidebar.Provider>
		<AppSidebar me={session.me} />
		<Sidebar.Inset class="min-w-0">
			<header class="flex h-14 shrink-0 items-center gap-2 border-b px-4 lg:px-6">
				<Sidebar.Trigger class="-ml-1" aria-label="Buka atau tutup menu" />
				<Separator orientation="vertical" class="mr-2 data-[orientation=vertical]:h-4 data-[orientation=vertical]:self-center" />
				<span class="text-sm font-medium">{title}</span>
				<div class="ml-auto"><ThemeToggle /></div>
			</header>
			<div class="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 p-4 lg:p-6">{@render children()}</div>
		</Sidebar.Inset>
	</Sidebar.Provider>
{:else if phase === 'guest'}
	<header class="border-b">
		<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4 lg:px-6">
			<Brand />
			<div class="flex items-center gap-2"><ThemeToggle /><Button href="/login">Login</Button></div>
		</div>
	</header>
	<div class="mx-auto flex w-full max-w-6xl flex-col gap-6 p-4 lg:p-6">{@render children()}</div>
{:else if error}
	<div class="mx-auto max-w-md p-6">
		<Alert.Root variant="destructive">
			<Alert.Title>Dashboard gagal dimuat</Alert.Title>
			<Alert.Description>{error}</Alert.Description>
		</Alert.Root>
		<Button class="mt-4" variant="outline" onclick={() => location.reload()}>Coba lagi</Button>
	</div>
{:else}
	<div class="grid gap-6 p-6" role="status" aria-label="Memuat">
		<Skeleton class="h-10 w-48" />
		<Skeleton class="h-64" />
		<Skeleton class="h-40" />
	</div>
{/if}
