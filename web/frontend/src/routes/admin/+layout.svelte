<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type Me } from '#lib/api.js';
	import AppHeader from '#lib/components/AppHeader.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let me = $state<Me>();
	// Gagal memuat ditangani oleh halaman di dalamnya.
	onMount(() => api.me().then((r) => (me = r), () => {}));
</script>

<svelte:head><title>Superadmin · ExamBro Jenderal</title></svelte:head>

<AppHeader {me} />
<main class="mx-auto grid max-w-6xl gap-6 px-4 py-10">{@render children()}</main>
