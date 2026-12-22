<script lang="ts">
	import { api, type Activity, type Participant } from '#lib/api.js';
	import { activityLabel, time } from '#lib/labels.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	let {
		participant = $bindable(),
		load = api.activities
	}: { participant: Participant | null; load?: (id: string) => Promise<Activity[]> } = $props();

	let items = $state<Activity[] | null>(null);
	let error = $state('');

	const id = $derived(participant?.id);
	const count = $derived(participant?.violation_count);
	$effect(() => {
		void count; // muat ulang saat ada pelanggaran baru
		if (!id) return;
		let stale = false;
		error = '';
		load(id).then(
			(r) => {
				if (!stale) items = r;
			},
			(e) => {
				if (!stale) error = e.message;
			}
		);
		return () => (stale = true);
	});
</script>

<Dialog.Root
	bind:open={
		() => participant !== null,
		(open) => {
			if (!open) {
				participant = null;
				items = null;
			}
		}
	}
>
	<Dialog.Content class="max-h-[80svh] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>Aktivitas {participant?.name}</Dialog.Title>
			<Dialog.Description>{participant?.violation_count} pelanggaran tercatat</Dialog.Description>
		</Dialog.Header>
		{#if error}
			<p role="alert" class="text-sm text-destructive">{error}</p>
		{:else if items === null}
			<p class="text-sm text-muted-foreground">Memuat...</p>
		{:else}
			<ul class="divide-y">
				{#each items as a (a.id)}
					<li class="grid grid-cols-[5rem_1fr] gap-3 py-2.5 text-sm">
						<span class="font-mono text-muted-foreground tabular-nums">{time(a.occurred_at)}</span>
						<div class="min-w-0">
							<p class={a.is_violation ? 'font-medium text-destructive' : ''}>{activityLabel(a.type)}</p>
							{#if a.detail}<p class="break-words text-muted-foreground">{a.detail}</p>{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Dialog.Content>
</Dialog.Root>
