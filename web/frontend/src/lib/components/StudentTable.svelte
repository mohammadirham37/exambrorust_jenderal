<script lang="ts">
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import HistoryIcon from '@lucide/svelte/icons/history';
	import LockOpenIcon from '@lucide/svelte/icons/lock-open';
	import SearchIcon from '@lucide/svelte/icons/search';
	import UsersIcon from '@lucide/svelte/icons/users';
	import type { Participant } from '#lib/api.js';
	import { platformLabel, time } from '#lib/labels.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';

	let {
		participants,
		onactivity,
		onfinish
	}: {
		participants: Participant[];
		onactivity: (p: Participant) => void;
		onfinish?: (p: Participant) => void; // kosong: hanya memantau
	} = $props();

	const filters: Record<string, (p: Participant) => boolean> = {
		Semua: () => true,
		Online: (p) => p.online,
		Offline: (p) => !p.online && !p.finished_at,
		Selesai: (p) => !!p.finished_at,
		Pelanggaran: (p) => p.violation_count > 0
	};

	let active = $state('Semua');
	let query = $state('');

	const tabs = $derived(
		Object.entries(filters).map(([label, test]) => ({ label, count: participants.filter(test).length }))
	);
	const rows = $derived(
		participants
			.filter((p) => filters[active](p) && p.name.toLowerCase().includes(query.trim().toLowerCase()))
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
	<Badge variant="outline"><span class={['size-1.5 rounded-full', dot]}></span>{label}</Badge>
	{#if !p.finished_at && !p.online}
		<span class="mt-1 block text-xs text-muted-foreground">terakhir {time(p.last_seen_at)}</span>
	{/if}
{/snippet}

<div class="grid grid-cols-1 gap-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<Tabs.Root bind:value={active} class="max-w-full">
			<Tabs.List class="max-w-full justify-start overflow-x-auto" aria-label="Saring siswa">
				{#each tabs as t (t.label)}
					<Tabs.Trigger value={t.label}>
						{t.label}
						<span class={['tabular-nums', t.label === 'Pelanggaran' && t.count ? 'text-destructive' : 'text-muted-foreground']}>{t.count}</span>
					</Tabs.Trigger>
				{/each}
			</Tabs.List>
		</Tabs.Root>
		<InputGroup.Root class="w-full sm:w-60">
			<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
			<InputGroup.Input type="search" bind:value={query} placeholder="Cari nama siswa" aria-label="Cari nama siswa" />
		</InputGroup.Root>
	</div>

	{#if rows.length}
		<div class="overflow-hidden rounded-lg border">
			<Table.Root>
				<Table.Header class="bg-muted/50">
					<Table.Row>
						<Table.Head class="pl-4">Nama</Table.Head>
						<Table.Head class="hidden md:table-cell">Status</Table.Head>
						<Table.Head class="hidden md:table-cell">Jam masuk</Table.Head>
						<Table.Head class="hidden md:table-cell">Perangkat</Table.Head>
						<Table.Head>Pelanggaran</Table.Head>
						<Table.Head class="w-12"><span class="sr-only">Tindakan</span></Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each rows as { p, label, dot } (p.id)}
						<Table.Row>
							<Table.Cell class="py-3 pl-4 whitespace-normal">
								<span class="font-medium">{p.name}</span>
								<div class="mt-1 md:hidden">{@render state(p, label, dot)}</div>
							</Table.Cell>
							<Table.Cell class="hidden md:table-cell">{@render state(p, label, dot)}</Table.Cell>
							<Table.Cell class="hidden text-muted-foreground tabular-nums md:table-cell">{time(p.joined_at)}</Table.Cell>
							<Table.Cell class="hidden md:table-cell">
								{platformLabel(p.platform)}
								{#if p.device_name}<span class="block text-xs text-muted-foreground">{p.device_name}</span>{/if}
							</Table.Cell>
							<Table.Cell>
								{#if p.violation_count}
									<Button
										size="sm"
										variant="destructive"
										onclick={() => onactivity(p)}
										aria-label="Lihat aktivitas {p.name}, {p.violation_count} pelanggaran">{p.violation_count} kali</Button
									>
								{:else}
									<span class="text-muted-foreground">Tidak ada</span>
								{/if}
							</Table.Cell>
							<Table.Cell class="pr-3 text-right">
								<DropdownMenu.Root>
									<DropdownMenu.Trigger>
										{#snippet child({ props })}
											<Button {...props} variant="ghost" size="icon" aria-label="Tindakan untuk {p.name}"><EllipsisIcon /></Button>
										{/snippet}
									</DropdownMenu.Trigger>
									<DropdownMenu.Content align="end" class="w-44">
										<DropdownMenu.Item onSelect={() => onactivity(p)}><HistoryIcon />Lihat aktivitas</DropdownMenu.Item>
										{#if onfinish && !p.finished_at}
											<DropdownMenu.Item variant="destructive" onSelect={() => onfinish(p)}><LockOpenIcon />Lepas kunci</DropdownMenu.Item>
										{/if}
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</div>
	{:else}
		<Empty.Root class="border border-dashed">
			<Empty.Header>
				<Empty.Media variant="icon"><UsersIcon /></Empty.Media>
				<Empty.Title>{participants.length ? 'Tidak ada yang cocok' : 'Belum ada siswa yang masuk'}</Empty.Title>
				<Empty.Description>
					{participants.length
						? 'Ubah saringan atau kata pencariannya.'
						: 'Siswa muncul di sini setelah masuk dengan username proktor dan token.'}
				</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{/if}
</div>
