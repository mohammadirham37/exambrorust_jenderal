<script lang="ts">
	import './layout.css';
	import { ModeWatcher } from 'mode-watcher';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<title>ExamBro Jenderal</title>
	<link rel="icon" type="image/png" href="/favicon.png" />
</svelte:head>

<ModeWatcher />
<Toaster position="top-center" />
{@render children()}
