<script lang="ts">
	import type { Snippet } from 'svelte';
	let { title, text, children }: { title: string; text?: string; children?: Snippet } = $props();
</script>

<div class="flex flex-wrap items-end justify-between gap-4">
	<div class="min-w-0">
		<h1 class="text-2xl font-semibold tracking-tight break-words">{title}</h1>
		{#if text}<p class="mt-1 text-sm break-words text-muted-foreground">{text}</p>{/if}
	</div>
	{#if children}<div class="flex flex-wrap items-center gap-2">{@render children()}</div>{/if}
</div>
