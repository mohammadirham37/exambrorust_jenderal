<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, type Exam, type Participant, type Proctor } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import PageTitle from '#lib/components/PageTitle.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import * as Breadcrumb from '#lib/components/ui/breadcrumb/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import ActivityDialog from '#lib/components/ActivityDialog.svelte';
	import StudentTable from '#lib/components/StudentTable.svelte';
	import * as Select from '#lib/components/ui/select/index.js';

	const POLL_MS = 5000;

	let proctor = $state<Proctor>();
	let exams = $state<Exam[]>([]);
	let selectedId = $state('');
	let participants = $state<Participant[]>([]);
	let detail = $state<Participant | null>(null);
	let error = $state('');

	const selected = $derived(exams.find((e) => e.id === selectedId));
	const label = (e: Exam) => `${e.closed_at ? '' : 'Berjalan · '}${dateTime(e.created_at)}`;

	async function attempt(run: () => Promise<void>) {
		try {
			await run();
			error = '';
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = (e as Error).message;
		}
	}

	async function loadStudents() {
		const id = selectedId;
		if (!id) return;
		const r = await api.admin.exam(id);
		if (id !== selectedId) return; // sudah pindah ujian
		participants = r.participants;
		exams = exams.map((e) => (e.id === id ? r.exam : e));
		if (detail) detail = r.participants.find((p) => p.id === detail?.id) ?? null;
	}

	onMount(() => {
		attempt(async () => {
			const r = await api.admin.proctor(page.params.id ?? '');
			({ proctor, exams } = r);
			selectedId = exams[0]?.id ?? '';
			await loadStudents();
		});
		const t = setInterval(() => !document.hidden && selectedId && attempt(loadStudents), POLL_MS);
		return () => clearInterval(t);
	});
</script>

<svelte:head><title>{proctor?.name ?? 'Proktor'} · ExamBro Jenderal</title></svelte:head>

<Breadcrumb.Root>
	<Breadcrumb.List>
		<Breadcrumb.Item><Breadcrumb.Link href="/admin">Semua proktor</Breadcrumb.Link></Breadcrumb.Item>
		<Breadcrumb.Separator />
		<Breadcrumb.Item><Breadcrumb.Page>{proctor?.name ?? '...'}</Breadcrumb.Page></Breadcrumb.Item>
	</Breadcrumb.List>
</Breadcrumb.Root>
{#if error}
	<Alert.Root variant="destructive"><Alert.Title>{error}</Alert.Title></Alert.Root>
{/if}
{#if proctor}
	<PageTitle title={proctor.name} text="{proctor.email}, {proctor.room_name || 'ruangan belum diisi'}">
		{#if selected}
			<Select.Root
				type="single"
				value={selectedId}
				onValueChange={(v) => {
					selectedId = v;
					participants = [];
					attempt(loadStudents);
				}}
			>
				<Select.Trigger aria-label="Pilih ujian">{label(selected)}</Select.Trigger>
				<Select.Content>
					{#each exams as e (e.id)}
						<Select.Item value={e.id} label={label(e)} />
					{/each}
				</Select.Content>
			</Select.Root>
		{/if}
	</PageTitle>
	<Card.Root class="shadow-xs">
		<Card.Header>
			<Card.Title>Siswa</Card.Title>
			<Card.Description class="break-all">{selected?.url ?? 'Proktor ini belum pernah membuat ujian.'}</Card.Description>
		</Card.Header>
		{#if selected}
			<Card.Content><StudentTable {participants} onactivity={(p) => (detail = p)} /></Card.Content>
		{/if}
	</Card.Root>
	<ActivityDialog bind:participant={detail} load={api.admin.activities} />
{:else if !error}
	<Skeleton class="h-10 w-64" />
	<Skeleton class="h-64" />
{/if}
