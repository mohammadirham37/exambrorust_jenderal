<script lang="ts">
	import type { Component } from 'svelte';
	import * as Card from '#lib/components/ui/card/index.js';

	let { items }: { items: { label: string; value: number; note: string; icon: Component; alert?: boolean }[] } = $props();
</script>

<div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
	{#each items as s (s.label)}
		<Card.Root class="shadow-xs">
			<Card.Header>
				<Card.Description>{s.label}</Card.Description>
				<Card.Title class={['text-3xl font-semibold tabular-nums', s.alert && 'text-destructive']}>{s.value}</Card.Title>
				<Card.Action><s.icon class="size-4 text-muted-foreground" aria-hidden="true" /></Card.Action>
			</Card.Header>
			<Card.Content class="text-xs text-muted-foreground">{s.note}</Card.Content>
		</Card.Root>
	{/each}
</div>
