<script lang="ts">
	import type { Participant } from '#lib/api.js';
	import { platformLabel, time } from '#lib/labels.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Table from '#lib/components/ui/table/index.js';

	let {
		participants,
		onactivity,
		onfinish
	}: {
		participants: Participant[];
		onactivity: (p: Participant) => void;
		onfinish?: (p: Participant) => void; // kosong: hanya memantau
	} = $props();

	const rows = $derived(
		participants.map((p) => {
			const [label, dot] = status(p);
			return { p, label, dot };
		})
	);

	function status(p: Participant): [string, string] {
		if (p.finished_at) return ['Selesai', 'bg-muted-foreground'];
		if (!p.online) return ['Offline', 'bg-destructive'];
		if (!p.locked) return ['Belum terkunci', 'bg-amber-500'];
		return ['Online', 'bg-emerald-500'];
	}
</script>

<div class="overflow-x-auto rounded-lg border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Nama</Table.Head>
				<Table.Head>Status</Table.Head>
				<Table.Head>Jam masuk</Table.Head>
				<Table.Head>Perangkat</Table.Head>
				<Table.Head>Pelanggaran</Table.Head>
				<Table.Head><span class="sr-only">Tindakan</span></Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each rows as { p, label, dot } (p.id)}
				<Table.Row>
					<Table.Cell class="font-medium">{p.name}</Table.Cell>
					<Table.Cell>
						<span class="inline-flex items-center gap-2">
							<span class={['size-2 rounded-full', dot]}></span>{label}
						</span>
						{#if !p.finished_at && !p.online}
							<span class="block text-xs text-muted-foreground">terakhir {time(p.last_seen_at)}</span>
						{/if}
					</Table.Cell>
					<Table.Cell class="tabular-nums">{time(p.joined_at)}</Table.Cell>
					<Table.Cell>
						{platformLabel(p.platform)}
						{#if p.device_name}<span class="block text-xs text-muted-foreground">{p.device_name}</span>{/if}
					</Table.Cell>
					<Table.Cell>
						<Button
							size="sm"
							variant={p.violation_count ? 'destructive' : 'ghost'}
							onclick={() => onactivity(p)}
							aria-label="Lihat aktivitas {p.name}, {p.violation_count} pelanggaran"
						>
							{p.violation_count || 'Tidak ada'}
						</Button>
					</Table.Cell>
					<Table.Cell class="text-right">
						{#if onfinish && !p.finished_at}
							<Button size="sm" variant="ghost" onclick={() => onfinish(p)}>Lepas kunci</Button>
						{/if}
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={6} class="py-10 text-center text-muted-foreground">
						Belum ada siswa yang masuk.
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
