<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { goto } from '$app/navigation';
	import { api, ApiError, type Exam, type Me, type Participant } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import ActivityDialog from '#lib/components/ActivityDialog.svelte';
	import Brand from '#lib/components/Brand.svelte';
	import StudentTable from '#lib/components/StudentTable.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import TokenPanel from '#lib/components/TokenPanel.svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';

	const POLL_MS = 5000;

	let me = $state<Me>();
	let exams = $state<Exam[]>([]);
	let selectedId = $state('');
	let participants = $state<Participant[]>([]);
	let room = $state('');
	let url = $state('');
	let hosts = $state('');
	let busy = $state(false);
	let stale = $state(false); // pembaruan otomatis terakhir gagal
	let detail = $state<Participant | null>(null);
	let confirm = $state<{ title: string; text: string; action: string; run: () => Promise<void> } | null>(null);

	const selected = $derived(exams.find((e) => e.id === selectedId));
	const open = $derived(exams.find((e) => !e.closed_at));
	const counts = $derived({
		online: participants.filter((p) => p.online).length,
		offline: participants.filter((p) => !p.online && !p.finished_at).length,
		done: participants.filter((p) => p.finished_at).length,
		flagged: participants.filter((p) => p.violation_count > 0).length
	});

	function report(e: unknown) {
		if (e instanceof ApiError && e.status === 401) goto('/login');
		else toast.error((e as Error).message);
	}

	async function loadStudents() {
		const id = selectedId;
		if (!id) return;
		const r = await api.exam(id);
		if (id !== selectedId) return; // proktor sudah pindah ujian
		participants = r.participants;
		exams = exams.map((e) => (e.id === id ? r.exam : e));
		if (detail) detail = r.participants.find((p) => p.id === detail?.id) ?? null;
		stale = false;
	}

	async function refresh() {
		busy = true;
		try {
			await loadStudents();
		} catch (e) {
			report(e);
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		(async () => {
			try {
				[me, exams] = await Promise.all([api.me(), api.exams()]);
				room = me.room_name;
				url = exams[0]?.url ?? '';
				hosts = exams[0]?.extra_hosts.join('\n') ?? '';
				selectedId = exams[0]?.id ?? '';
				await loadStudents();
			} catch (e) {
				report(e);
			}
		})();
		const t = setInterval(() => {
			if (document.hidden) return;
			loadStudents().catch((e) => {
				if (e instanceof ApiError && e.status === 401) goto('/login');
				stale = true;
			});
		}, POLL_MS);
		return () => clearInterval(t);
	});

	async function generate(targetUrl: string, extraHosts: string[]) {
		busy = true;
		try {
			if (room.trim() !== me?.room_name) me = await api.setRoom(room);
			const exam = await api.issueToken(targetUrl, extraHosts);
			exams = await api.exams();
			if (selectedId !== exam.id) participants = [];
			selectedId = exam.id;
			await loadStudents();
		} catch (e) {
			report(e);
		} finally {
			busy = false;
		}
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const run = () => generate(url, hosts.split(/[\s,]+/).filter(Boolean));
		if (open && open.url !== url.trim() && open.participant_count > 0) {
			confirm = {
				title: 'Mulai ujian baru?',
				text: `URL berbeda dari ujian yang sedang berjalan. Ujian lama akan ditutup dan kunci ${open.participant_count} siswa di dalamnya dilepas.`,
				action: 'Tutup dan mulai baru',
				run
			};
		} else run();
	}

	function askClose(exam: Exam) {
		confirm = {
			title: 'Tutup ujian ini?',
			text: 'Token langsung mati dan kunci semua siswa dilepas. Riwayat tetap tersimpan.',
			action: 'Tutup ujian',
			run: async () => {
				await api.closeExam(exam.id);
				await loadStudents();
			}
		};
	}

	function askFinish(p: Participant) {
		confirm = {
			title: `Lepas kunci ${p.name}?`,
			text: 'Ujian di perangkat siswa ini berakhir. Untuk melanjutkan, siswa harus masuk lagi dengan token baru.',
			action: 'Lepas kunci',
			run: async () => {
				await api.finishParticipant(p.id);
				await loadStudents();
			}
		};
	}

	async function runConfirm() {
		const c = confirm;
		confirm = null;
		try {
			await c?.run();
		} catch (e) {
			report(e);
		}
	}

	async function logout() {
		try {
			await api.logout();
			await goto('/login');
		} catch (e) {
			report(e);
		}
	}
</script>

<svelte:head><title>Dashboard Proktor · ExamBro Jenderal</title></svelte:head>

{#if me}
	<header class="border-b">
		<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
			<Brand />
			<div class="flex min-w-0 items-center gap-2">
				<span class="hidden truncate text-sm text-muted-foreground sm:block">{me.email}</span>
				{#if me.is_superadmin}<Button variant="outline" href="/admin">Superadmin</Button>{/if}
				<ThemeToggle />
				<Button variant="outline" onclick={logout}>Keluar</Button>
			</div>
		</div>
	</header>

	<main class="mx-auto grid max-w-6xl gap-8 px-4 py-8">
		<div class="grid items-start gap-6 lg:grid-cols-2">
			<Card.Root>
				<Card.Header>
					<Card.Title>Siapkan ujian</Card.Title>
					<Card.Description>Nama ruangan tampil sebagai watermark di layar siswa.</Card.Description>
				</Card.Header>
				<Card.Content>
					<form onsubmit={submit} class="grid gap-4">
						<div class="grid gap-2">
							<Label for="room">Ruangan / Sekolah</Label>
							<Input id="room" required maxlength={80} bind:value={room} placeholder="Lab Komputer 1, SMA Negeri 1" />
						</div>
						<div class="grid gap-2">
							<Label for="url">URL ujian</Label>
							<Input id="url" type="url" required bind:value={url} placeholder="https://forms.gle/..." />
						</div>
						<div class="grid gap-2">
							<Label for="hosts">Domain tambahan yang boleh dibuka (opsional)</Label>
							<Textarea id="hosts" rows={2} bind:value={hosts} placeholder="sso.kampus.ac.id" />
							<p class="text-sm text-muted-foreground">
								Domain ujian serta login Google dan Microsoft sudah diizinkan otomatis.
							</p>
						</div>
						<Button type="submit" disabled={busy}>Generate Token</Button>
					</form>
				</Card.Content>
			</Card.Root>

			{#if open}
				<TokenPanel exam={open} email={me.email} {busy} onrenew={() => generate(open.url, open.extra_hosts)} />
			{:else}
				<div class="grid min-h-48 place-items-center rounded-xl border border-dashed p-6 text-center text-muted-foreground">
					Belum ada ujian yang berjalan. Token muncul di sini setelah Anda klik Generate Token.
				</div>
			{/if}
		</div>

		{#if selected}
			<section class="grid gap-4">
				<div class="flex flex-wrap items-end justify-between gap-4">
					<div>
						<h2 class="text-xl font-semibold tracking-tight">Siswa</h2>
						<p class="text-sm text-muted-foreground tabular-nums">
							{counts.online} online, {counts.offline} offline, {counts.done} selesai, {counts.flagged} dengan pelanggaran
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						{#if exams.length > 1}
							<Select.Root
								type="single"
								value={selectedId}
								onValueChange={(v) => {
									selectedId = v;
									participants = [];
									refresh();
								}}
							>
								<Select.Trigger aria-label="Pilih ujian">
									{selected.closed_at ? '' : 'Berjalan · '}{dateTime(selected.created_at)}
								</Select.Trigger>
								<Select.Content>
									{#each exams as e (e.id)}
										<Select.Item value={e.id} label={dateTime(e.created_at)}>
											<span class="grid">
												<span>{e.closed_at ? '' : 'Berjalan · '}{dateTime(e.created_at)}</span>
												<span class="max-w-64 truncate text-xs text-muted-foreground">{e.url}</span>
											</span>
										</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						{/if}
						<Button variant="outline" onclick={refresh} disabled={busy}><RefreshCwIcon />Refresh</Button>
						{#if !selected.closed_at}
							<Button variant="destructive" onclick={() => askClose(selected)}>Tutup ujian</Button>
						{/if}
					</div>
				</div>
				{#if stale}
					<p role="status" class="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
						Koneksi ke server terputus. Data di bawah mungkin tidak terbaru.
					</p>
				{/if}
				<StudentTable {participants} onactivity={(p) => (detail = p)} onfinish={askFinish} />
			</section>
		{/if}
	</main>

	<ActivityDialog bind:participant={detail} />

	<AlertDialog.Root bind:open={() => confirm !== null, (o) => { if (!o) confirm = null; }}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>{confirm?.title}</AlertDialog.Title>
				<AlertDialog.Description>{confirm?.text}</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel>Batal</AlertDialog.Cancel>
				<AlertDialog.Action onclick={runConfirm}>{confirm?.action}</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>
{:else}
	<p class="p-8 text-center text-muted-foreground">Memuat...</p>
{/if}
