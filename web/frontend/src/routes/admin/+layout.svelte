<script lang="ts">
	import Brand from '#lib/components/Brand.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head><title>Superadmin · ExamBro Jenderal</title></svelte:head>

<header class="border-b">
	<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
		<Brand />
		<div class="flex items-center gap-2">
			<ThemeToggle />
			<Button variant="outline" href="/dashboard">Dashboard</Button>
		</div>
	</div>
</header>
<main class="mx-auto grid max-w-6xl gap-6 px-4 py-8">{@render children()}</main>
