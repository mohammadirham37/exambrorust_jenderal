<script lang="ts">
	import type { Participant } from '#lib/api.js';
	import { platformLabel, time } from '#lib/labels.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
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

	const filters: { label: string; test: (p: Participant) => boolean }[] = [
		{ label: 'Semua', test: () => true },
		{ label: 'Online', test: (p) => p.online },
		{ label: 'Offline', test: (p) => !p.online && !p.finished_at },
		{ label: 'Selesai', test: (p) => !!p.finished_at },
		{ label: 'Ada pelanggaran', test: (p) => p.violation_count > 0 }
	];

	let active = $state(0);
	let query = $state('');

	const tabs = $derived(filters.map((f) => ({ label: f.label, count: participants.filter(f.test).length })));
	const rows = $derived(
		participants
			.filter((p) => filters[active].test(p) && p.name.toLowerCase().includes(query.trim().toLowerCase()))
			.map((p) => {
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

{#snippet state(p: Participant, label: string, dot: string)}
	<span class="inline-flex items-center gap-2">
		<span class={['size-2 shrink-0 rounded-full', dot]}></span>{label}
	</span>
	{#if !p.finished_at && !p.online}
		<span class="block text-xs text-muted-foreground">terakhir {time(p.last_seen_at)}</span>
	{/if}
{/snippet}

<div class="grid gap-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex flex-wrap gap-2" role="group" aria-label="Saring siswa">
			{#each tabs as t, i (t.label)}
				<button
					type="button"
					aria-pressed={active === i}
					onclick={() => (active = i)}
					class={[
						'inline-flex h-10 cursor-pointer items-center gap-2 rounded-lg border px-3 text-sm font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
						active === i ? 'border-foreground bg-foreground text-background' : 'hover:bg-muted'
					]}
				>
					{t.label}
					<span class={['font-bold tabular-nums', i === 4 && t.count > 0 && active !== i && 'text-destructive']}>{t.count}</span>
				</button>
			{/each}
		</div>
		<Input type="search" class="w-full sm:w-56" bind:value={query} placeholder="Cari nama siswa" aria-label="Cari nama siswa" />
	</div>

	<div class="overflow-x-auto rounded-lg border">
		<Table.Root class="text-[0.9375rem]">
			<Table.Header class="bg-muted">
				<Table.Row>
					<Table.Head class="pl-4">Nama</Table.Head>
					<Table.Head class="hidden md:table-cell">Status</Table.Head>
					<Table.Head class="hidden md:table-cell">Jam masuk</Table.Head>
					<Table.Head class="hidden md:table-cell">Perangkat</Table.Head>
					<Table.Head>Pelanggaran</Table.Head>
					{#if onfinish}<Table.Head><span class="sr-only">Tindakan</span></Table.Head>{/if}
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each rows as { p, label, dot } (p.id)}
					<Table.Row class={[p.violation_count > 0 && 'bg-destructive/5']}>
						<Table.Cell class="py-3 pl-4 whitespace-normal">
							<span class="font-semibold">{p.name}</span>
							<div class="mt-0.5 text-sm md:hidden">{@render state(p, label, dot)}</div>
						</Table.Cell>
						<Table.Cell class="hidden md:table-cell">{@render state(p, label, dot)}</Table.Cell>
						<Table.Cell class="hidden tabular-nums md:table-cell">{time(p.joined_at)}</Table.Cell>
						<Table.Cell class="hidden md:table-cell">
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
								{p.violation_count ? `${p.violation_count} kali` : 'Tidak ada'}
							</Button>
						</Table.Cell>
						{#if onfinish}
							<Table.Cell class="pr-2 text-right">
								{#if !p.finished_at}
									<Button size="sm" variant="ghost" onclick={() => onfinish(p)}>Lepas kunci</Button>
								{/if}
							</Table.Cell>
						{/if}
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell colspan={6} class="py-12 text-center whitespace-normal text-muted-foreground">
							{participants.length
								? 'Tidak ada siswa yang cocok dengan saringan ini.'
								: 'Belum ada siswa yang masuk. Bagikan username proktor dan token agar mereka bisa mulai.'}
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>
</div>
