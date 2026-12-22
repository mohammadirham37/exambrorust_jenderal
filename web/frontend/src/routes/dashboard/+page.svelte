<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { goto } from '$app/navigation';
	import { api, ApiError, type Exam, type Me, type Participant } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import ActivityDialog from '#lib/components/ActivityDialog.svelte';
	import AppHeader from '#lib/components/AppHeader.svelte';
	import StudentTable from '#lib/components/StudentTable.svelte';
	import TokenPanel from '#lib/components/TokenPanel.svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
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
	let editing = $state(false); // formulir dibuka saat ujian sedang berjalan
	let stale = $state(false); // pembaruan otomatis terakhir gagal
	let detail = $state<Participant | null>(null);
	let confirm = $state<{ title: string; text: string; action: string; run: () => Promise<void> } | null>(null);

	const selected = $derived(exams.find((e) => e.id === selectedId));
	const guide = [
		'Tampilkan username proktor dan token di proyektor.',
		'Siswa membuka aplikasi ExamBro, lalu mengisi username, token, dan nama.',
		'Pantau siswa di halaman ini sampai semua selesai.'
	];
	const open = $derived(exams.find((e) => !e.closed_at));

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
			editing = false;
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
				text: `Link berbeda dari ujian yang sedang berjalan. Ujian lama akan ditutup dan kunci ${open.participant_count} siswa di dalamnya dilepas.`,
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
</script>

<svelte:head><title>Dashboard Proktor · ExamBro Jenderal</title></svelte:head>

{#snippet form(action: string)}
	<form onsubmit={submit} class="grid gap-5">
		<div class="grid gap-2">
			<Label for="room">Ruangan / Sekolah</Label>
			<Input id="room" required maxlength={80} bind:value={room} placeholder="Lab Komputer 1, SMA Negeri 1" />
			<p class="text-sm text-muted-foreground">Tampil sebagai tanda air di layar siswa.</p>
		</div>
		<div class="grid gap-2">
			<Label for="url">Link ujian</Label>
			<Input id="url" type="url" required bind:value={url} placeholder="https://forms.gle/..." />
		</div>
		<details open={hosts !== ''}>
			<summary class="w-fit cursor-pointer text-sm font-medium">Izinkan situs lain (opsional)</summary>
			<div class="mt-3 grid gap-2">
				<Label for="hosts">Domain tambahan, satu per baris</Label>
				<Textarea id="hosts" class="bg-card" rows={2} bind:value={hosts} placeholder="sso.kampus.ac.id" />
				<p class="text-sm text-muted-foreground">
					Hanya perlu bila soal membuka situs lain. Domain ujian serta login Google dan Microsoft sudah
					diizinkan otomatis.
				</p>
			</div>
		</details>
		<Button type="submit" size="lg" disabled={busy} class="sm:w-fit">{action}</Button>
	</form>
{/snippet}

{#if me}
	<AppHeader {me} />

	<div class="bg-wash">
		<section class="mx-auto grid max-w-6xl items-start gap-10 px-4 pt-8 pb-12 lg:grid-cols-[1.35fr_1fr] lg:gap-16">
			{#if open}
				<div>
					<h1 class="display mb-6 text-3xl">Ujian sedang berjalan</h1>
					<TokenPanel exam={open} email={me.email} {busy} onrenew={() => generate(open.url, open.extra_hosts)} />
				</div>
				<div class="grid gap-5 lg:border-l lg:border-print lg:pl-10">
					<div>
						<p class="text-muted-foreground">Ruangan / Sekolah</p>
						<p class="text-lg font-semibold">{me.room_name}</p>
					</div>
					<div class="min-w-0">
						<p class="text-muted-foreground">Link ujian</p>
						<a href={open.url} target="_blank" rel="noreferrer" class="line-clamp-2 font-semibold break-all underline underline-offset-4">{open.url}</a>
					</div>
					<div class="flex flex-wrap gap-2">
						<Button variant="outline" aria-expanded={editing} onclick={() => (editing = !editing)}>
							{editing ? 'Batal mengubah' : 'Ubah ruangan atau link'}
						</Button>
						<Button variant="destructive" onclick={() => askClose(open)}>Tutup ujian</Button>
					</div>
					{#if editing}<div class="border-t border-print pt-5">{@render form('Simpan dan buat token')}</div>{/if}
				</div>
			{:else}
				<div>
					<h1 class="display mb-6 text-3xl">Siapkan ujian</h1>
					{@render form('Buat token')}
				</div>
				<div class="lg:border-l lg:border-print lg:pl-10">
					<h2 class="text-lg font-semibold">Setelah token dibuat</h2>
					<ol class="mt-4 grid gap-4">
						{#each guide as g, i (g)}
							<li class="grid grid-cols-[2rem_1fr] gap-3">
								<span class="grid size-8 place-items-center rounded-full border-[1.5px] border-foreground text-sm font-bold" aria-hidden="true">{i + 1}</span>
								<span class="pt-1">{g}</span>
							</li>
						{/each}
					</ol>
					<Button href="/tutorial" variant="outline" class="mt-6">Buka tutorial lengkap</Button>
				</div>
			{/if}
		</section>
	</div>

	<main class="mx-auto max-w-6xl px-4 py-10">
		{#if selected}
			<section class="grid gap-4">
				<div class="flex flex-wrap items-center justify-between gap-4">
					<h2 class="display text-2xl">{selected.closed_at ? 'Riwayat siswa' : 'Siswa'}</h2>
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
						<Button variant="outline" onclick={refresh} disabled={busy}><RefreshCwIcon />Muat ulang</Button>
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
