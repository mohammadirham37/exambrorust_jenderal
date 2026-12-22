<script lang="ts">
	import { onMount } from 'svelte';
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
	import SearchIcon from '@lucide/svelte/icons/search';
	import UsersIcon from '@lucide/svelte/icons/users';
	import WifiIcon from '@lucide/svelte/icons/wifi';
	import { goto } from '$app/navigation';
	import { api, ApiError, type ProctorSummary } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import PageTitle from '#lib/components/PageTitle.svelte';
	import StatCards from '#lib/components/StatCards.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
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

<svelte:head><title>Superadmin · ExamBro Jenderal</title></svelte:head>

<PageTitle title="Semua proktor" text="Pantau ujian di semua sekolah. Halaman ini hanya untuk melihat." />
{#if error}
	<Alert.Root variant="destructive"><Alert.Title>{error}</Alert.Title></Alert.Root>
{/if}
{#if proctors}
	<StatCards
		items={[
			{ label: 'Proktor', value: proctors.length, note: 'akun terdaftar', icon: UsersIcon },
			{ label: 'Ujian', value: sum('exam_count'), note: `${proctors.filter((p) => p.exam_open).length} sedang berjalan`, icon: FileTextIcon },
			{ label: 'Siswa', value: sum('student_count'), note: 'dari semua ujian', icon: GraduationCapIcon },
			{ label: 'Online', value: sum('online_count'), note: 'siswa saat ini', icon: WifiIcon }
		]}
	/>
	<Card.Root class="shadow-xs">
		<Card.Header>
			<Card.Title>Daftar proktor</Card.Title>
			<Card.Description>Klik nama untuk melihat ujian dan siswanya.</Card.Description>
		</Card.Header>
		<Card.Content class="grid grid-cols-1 gap-4">
			<InputGroup.Root class="w-full sm:w-72">
				<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
				<InputGroup.Input type="search" bind:value={query} placeholder="Cari nama, email, atau sekolah" aria-label="Cari proktor" />
			</InputGroup.Root>
			<div class="overflow-hidden rounded-lg border">
				<Table.Root>
					<Table.Header class="bg-muted/50">
						<Table.Row>
							<Table.Head class="pl-4">Proktor</Table.Head>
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
								<Table.Cell class="py-3 pl-4">
									<a href="/admin/{p.id}" class="font-medium underline-offset-4 hover:underline">{p.name}</a>
									<span class="block text-xs text-muted-foreground">{p.email}</span>
								</Table.Cell>
								<Table.Cell>{p.room_name || 'Belum diisi'}</Table.Cell>
								<Table.Cell class="tabular-nums">
									{p.exam_count}
									{#if p.exam_open}<Badge variant="secondary" class="ml-1">Berjalan</Badge>{/if}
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
		</Card.Content>
	</Card.Root>
{:else if !error}
	<Skeleton class="h-28" />
	<Skeleton class="h-64" />
{/if}
