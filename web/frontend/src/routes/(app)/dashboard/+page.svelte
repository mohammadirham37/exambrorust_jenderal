<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import KeyRoundIcon from '@lucide/svelte/icons/key-round';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import PresentationIcon from '@lucide/svelte/icons/presentation';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
	import UsersIcon from '@lucide/svelte/icons/users';
	import WifiIcon from '@lucide/svelte/icons/wifi';
	import WifiOffIcon from '@lucide/svelte/icons/wifi-off';
	import { goto } from '$app/navigation';
	import { api, ApiError, type Exam, type Participant } from '#lib/api.js';
	import { dateTime } from '#lib/labels.js';
	import { session } from '#lib/session.svelte.js';
	import ActivityDialog from '#lib/components/ActivityDialog.svelte';
	import ExamForm from '#lib/components/ExamForm.svelte';
	import PageTitle from '#lib/components/PageTitle.svelte';
	import StatCards from '#lib/components/StatCards.svelte';
	import StudentTable from '#lib/components/StudentTable.svelte';
	import TokenPanel from '#lib/components/TokenPanel.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Item from '#lib/components/ui/item/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';

	const POLL_MS = 5000;
	const guide = [
		{ icon: PresentationIcon, title: 'Tampilkan token', text: 'Email dan token bisa dibuka penuh di proyektor.' },
		{ icon: KeyRoundIcon, title: 'Siswa masuk', text: 'Siswa mengisi email proktor, token, dan nama di aplikasi ExamBro.' },
		{ icon: EyeIcon, title: 'Pantau kelas', text: 'Status dan pelanggaran siswa muncul di halaman ini.' }
	];

	const me = $derived(session.me!); // layout hanya menampilkan halaman ini setelah login
	let loaded = $state(false);
	let exams = $state<Exam[]>([]);
	let selectedId = $state('');
	let participants = $state<Participant[]>([]);
	let busy = $state(false);
	let editing = $state(false);
	let stale = $state(false); // pembaruan otomatis terakhir gagal
	let detail = $state<Participant | null>(null);
	let confirm = $state<{ title: string; text: string; action: string; run: () => Promise<void> } | null>(null);

	const selected = $derived(exams.find((e) => e.id === selectedId));
	const open = $derived(exams.find((e) => !e.closed_at));
	const total = $derived(`dari ${participants.length} siswa`);
	const stats = $derived([
		{ label: 'Online', value: participants.filter((p) => p.online).length, note: total, icon: WifiIcon },
		{ label: 'Offline', value: participants.filter((p) => !p.online && !p.finished_at).length, note: 'Tidak ada kabar lebih dari 1 menit', icon: WifiOffIcon },
		{ label: 'Selesai', value: participants.filter((p) => p.finished_at).length, note: total, icon: CircleCheckIcon },
		{
			label: 'Siswa melanggar',
			value: participants.filter((p) => p.violation_count > 0).length,
			note: `${participants.reduce((n, p) => n + p.violation_count, 0)} pelanggaran tercatat`,
			icon: TriangleAlertIcon,
			alert: participants.some((p) => p.violation_count > 0)
		}
	]);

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
				exams = await api.exams();
				loaded = true;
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

	async function generate(room: string, url: string, hosts: string[]) {
		busy = true;
		try {
			if (room !== me.room_name) session.me = await api.setRoom(room);
			const exam = await api.issueToken(url, hosts);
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

	function submit(room: string, url: string, hosts: string[]) {
		const run = () => generate(room, url, hosts);
		if (open && open.url !== url && open.participant_count > 0) {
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

<svelte:head><title>Dashboard · ExamBro Jenderal</title></svelte:head>

{#if !loaded}
	<Skeleton class="h-9 w-56" />
	<Skeleton class="h-72" />
{:else}
	{#if open}
		<PageTitle title="Ujian sedang berjalan" text={me.room_name}>
			<Button variant="outline" onclick={() => (editing = true)}><PencilIcon />Ubah</Button>
			<Button variant="destructive" onclick={() => askClose(open)}>Tutup ujian</Button>
		</PageTitle>
		<div class="grid items-start gap-4 lg:grid-cols-3">
			<TokenPanel
				class="lg:col-span-2"
				exam={open}
				email={me.email}
				{busy}
				onrenew={() => generate(me.room_name, open.url, open.extra_hosts)}
			/>
			<Card.Root class="shadow-xs">
				<Card.Header>
					<Card.Title>Detail ujian</Card.Title>
				</Card.Header>
				<Card.Content>
					<dl class="grid gap-4 text-sm">
						<div class="grid gap-1">
							<dt class="text-muted-foreground">Ruangan / Sekolah</dt>
							<dd class="font-medium">{me.room_name}</dd>
						</div>
						<div class="grid gap-1">
							<dt class="text-muted-foreground">Link ujian</dt>
							<dd>
								<a href={open.url} target="_blank" rel="noreferrer" class="line-clamp-2 font-medium break-all underline-offset-4 hover:underline">{open.url}</a>
							</dd>
						</div>
						<div class="grid gap-1">
							<dt class="text-muted-foreground">Dimulai</dt>
							<dd class="font-medium">{dateTime(open.created_at)}</dd>
						</div>
						{#if open.extra_hosts.length}
							<div class="grid gap-1">
								<dt class="text-muted-foreground">Situs tambahan</dt>
								<dd class="font-medium break-all">{open.extra_hosts.join(', ')}</dd>
							</div>
						{/if}
					</dl>
				</Card.Content>
			</Card.Root>
		</div>
	{:else}
		<PageTitle title="Siapkan ujian" text="Buat token, lalu bagikan ke siswa untuk mulai ujian." />
		<div class="grid items-start gap-4 lg:grid-cols-3">
			<Card.Root class="shadow-xs lg:col-span-2">
				<Card.Header>
					<Card.Title>Ujian baru</Card.Title>
					<Card.Description>Token berlaku 5 menit dan bisa dibuat lagi kapan saja.</Card.Description>
				</Card.Header>
				<Card.Content>
					<ExamForm
						id="new"
						{busy}
						action="Buat token"
						room={me.room_name}
						url={exams[0]?.url ?? ''}
						hosts={exams[0]?.extra_hosts ?? []}
						onsubmit={submit}
					/>
				</Card.Content>
			</Card.Root>
			<Card.Root class="shadow-xs">
				<Card.Header>
					<Card.Title>Setelah token dibuat</Card.Title>
				</Card.Header>
				<Card.Content>
					<Item.Group class="gap-1">
						{#each guide as g (g.title)}
							<Item.Root class="items-start px-0">
								<Item.Media variant="icon" class="size-8 rounded-md bg-primary/10 text-primary"><g.icon /></Item.Media>
								<Item.Content>
									<Item.Title>{g.title}</Item.Title>
									<Item.Description>{g.text}</Item.Description>
								</Item.Content>
							</Item.Root>
						{/each}
					</Item.Group>
				</Card.Content>
				<Card.Footer>
					<Button href="/tutorial" variant="outline" class="w-full">Buka tutorial</Button>
				</Card.Footer>
			</Card.Root>
		</div>
	{/if}

	{#if !selected}
		<Empty.Root class="border border-dashed">
			<Empty.Header>
				<Empty.Media variant="icon"><UsersIcon /></Empty.Media>
				<Empty.Title>Belum ada ujian</Empty.Title>
				<Empty.Description>Daftar siswa dan statusnya muncul di sini setelah token dibuat.</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{:else}
		<StatCards items={stats} />
		<Card.Root class="shadow-xs">
			<Card.Header>
				<Card.Title>{selected.closed_at ? 'Riwayat siswa' : 'Siswa'}</Card.Title>
				<Card.Description>
					{selected.closed_at ? 'Ujian ini sudah ditutup.' : 'Diperbarui otomatis setiap 5 detik.'}
				</Card.Description>
				<Card.Action class="flex gap-2">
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
							<Select.Trigger aria-label="Pilih ujian" class="max-w-44 sm:max-w-none">
								{selected.closed_at ? dateTime(selected.created_at) : 'Sedang berjalan'}
							</Select.Trigger>
							<Select.Content align="end">
								{#each exams as e (e.id)}
									<Select.Item value={e.id} label={dateTime(e.created_at)}>
										<span class="grid">
											<span>{e.closed_at ? dateTime(e.created_at) : 'Sedang berjalan'}</span>
											<span class="max-w-64 truncate text-xs text-muted-foreground">{e.url}</span>
										</span>
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					{/if}
					<Button variant="outline" size="icon" onclick={refresh} disabled={busy} aria-label="Muat ulang"><RefreshCwIcon /></Button>
				</Card.Action>
			</Card.Header>
			<Card.Content class="grid grid-cols-1 gap-4">
				{#if stale}
					<Alert.Root variant="destructive" role="status">
						<WifiOffIcon />
						<Alert.Title>Koneksi ke server terputus</Alert.Title>
						<Alert.Description>Data di bawah mungkin tidak terbaru.</Alert.Description>
					</Alert.Root>
				{/if}
				<StudentTable {participants} onactivity={(p) => (detail = p)} onfinish={askFinish} />
			</Card.Content>
		</Card.Root>
	{/if}
{/if}

<Dialog.Root bind:open={editing}>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>Ubah ujian</Dialog.Title>
			<Dialog.Description>Mengganti link akan menutup ujian ini dan memulai ujian baru.</Dialog.Description>
		</Dialog.Header>
		{#if open}
			<ExamForm id="edit" {busy} action="Simpan dan buat token" room={me.room_name} url={open.url} hosts={open.extra_hosts} onsubmit={submit} />
		{/if}
	</Dialog.Content>
</Dialog.Root>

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
