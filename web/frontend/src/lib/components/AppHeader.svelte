<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { api, type Me } from '#lib/api.js';
	import Brand from '#lib/components/Brand.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import { Button } from '#lib/components/ui/button/index.js';

	// me kosong: pengunjung belum login (halaman tutorial bisa dibuka siapa saja).
	let { me }: { me?: Me } = $props();

	const links = $derived([
		...(me ? [{ href: '/dashboard', label: 'Ujian' }] : []),
		{ href: '/tutorial', label: 'Tutorial' },
		...(me?.is_superadmin ? [{ href: '/admin', label: 'Superadmin' }] : [])
	]);

	const current = (href: string) => page.url.pathname.startsWith(href);

	async function logout() {
		try {
			await api.logout();
			await goto('/login');
		} catch (e) {
			toast.error((e as Error).message);
		}
	}
</script>

<header class="bg-wash">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center gap-x-8 px-4 md:h-18 md:flex-nowrap">
		<div class="flex h-16 items-center whitespace-nowrap"><Brand /></div>
		<nav aria-label="Utama" class="order-last flex w-full gap-6 md:order-none md:w-auto md:self-stretch">
			{#each links as l (l.href)}
				<a
					href={l.href}
					aria-current={current(l.href) ? 'page' : undefined}
					class={[
						'flex h-11 items-center border-b-3 font-medium md:h-auto',
						current(l.href) ? 'border-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'
					]}>{l.label}</a
				>
			{/each}
		</nav>
		<div class="ml-auto flex min-w-0 items-center gap-2">
			{#if me}<span class="hidden truncate text-sm text-muted-foreground lg:block">{me.email}</span>{/if}
			<ThemeToggle />
			{#if me}
				<Button variant="outline" onclick={logout}>Keluar</Button>
			{:else}
				<Button href="/login" class="gap-1">Login<span class="hidden sm:inline">Proktor</span></Button>
			{/if}
		</div>
	</div>
</header>
