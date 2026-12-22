<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError, type ProctorSummary } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';

	const POLL_MS = 15000;

	let proctors = $state<ProctorSummary[]>();
	let query = $state('');
	let error = $state('');

	const shown = $derived(
		(proctors ?? []).filter((p) =>
			`${p.name} ${p.email} ${p.room_name}`.toLowerCase().includes(query.trim().toLowerCase())
		)
	);
	const sum = (key: 'exam_count' | 'student_count' | 'online_count') =>
		(proctors ?? []).reduce((n, p) => n + p[key], 0);

	async function load() {
		try {
			proctors = await api.admin.proctors();
			error = '';
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = (e as Error).message;
		}
	}

	onMount(() => {
		load();
		const t = setInterval(() => !document.hidden && load(), POLL_MS);
		return () => clearInterval(t);
	});
</script>

{#if error}
	<p role="alert" class="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>
{/if}
{#if proctors}
	<div class="flex flex-wrap items-end justify-between gap-4">
		<div>
			<h1 class="text-xl font-semibold tracking-tight">Semua proktor</h1>
			<p class="text-sm text-muted-foreground tabular-nums">
				{proctors.length} proktor, {sum('exam_count')} ujian, {sum('student_count')} siswa, {sum('online_count')} online
				sekarang
			</p>
		</div>
		<Input
			type="search"
			class="w-full sm:w-72"
			bind:value={query}
			placeholder="Cari nama, email, atau sekolah"
			aria-label="Cari proktor"
		/>
	</div>
	<div class="overflow-x-auto rounded-lg border">
		<Table.Root>
			<Table.Header>
				<Table.Row>
					<Table.Head>Proktor</Table.Head>
					<Table.Head>Ruangan / Sekolah</Table.Head>
					<Table.Head>Ujian</Table.Head>
					<Table.Head>Siswa</Table.Head>
					<Table.Head>Online</Table.Head>
					<Table.Head>Terdaftar</Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each shown as p (p.id)}
					<Table.Row>
						<Table.Cell>
							<a href="/admin/{p.id}" class="font-medium underline-offset-4 hover:underline">{p.name}</a>
							<span class="block text-xs text-muted-foreground">{p.email}</span>
						</Table.Cell>
						<Table.Cell>{p.room_name || 'Belum diisi'}</Table.Cell>
						<Table.Cell class="tabular-nums">
							{p.exam_count}
							{#if p.exam_open}<Badge class="ml-1">Berjalan</Badge>{/if}
						</Table.Cell>
						<Table.Cell class="tabular-nums">{p.student_count}</Table.Cell>
						<Table.Cell class="tabular-nums">{p.online_count}</Table.Cell>
						<Table.Cell class="tabular-nums">{dateTime(p.created_at)}</Table.Cell>
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell colspan={6} class="py-10 text-center text-muted-foreground">
							Tidak ada proktor yang cocok.
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>
{:else if !error}
	<p class="p-8 text-center text-muted-foreground">Memuat...</p>
{/if}
