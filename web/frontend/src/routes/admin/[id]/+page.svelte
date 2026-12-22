<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, type Exam, type Participant, type Proctor } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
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

<a href="/admin" class="text-sm text-muted-foreground hover:text-foreground">← Semua proktor</a>
{#if error}
	<p role="alert" class="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>
{/if}
{#if proctor}
	<div class="flex flex-wrap items-end justify-between gap-4">
		<div class="min-w-0">
			<h1 class="text-xl font-semibold tracking-tight">{proctor.name}</h1>
			<p class="text-sm break-words text-muted-foreground">
				{proctor.email} · {proctor.room_name || 'Ruangan belum diisi'}
			</p>
		</div>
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
	</div>
	{#if selected}
		<p class="text-sm break-all text-muted-foreground">{selected.url}</p>
		<StudentTable {participants} onactivity={(p) => (detail = p)} />
	{:else}
		<p class="rounded-xl border border-dashed p-10 text-center text-muted-foreground">
			Proktor ini belum pernah membuat ujian.
		</p>
	{/if}
	<ActivityDialog bind:participant={detail} load={api.admin.activities} />
{:else if !error}
	<p class="p-8 text-center text-muted-foreground">Memuat...</p>
{/if}
