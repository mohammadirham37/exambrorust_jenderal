<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Activity, Exam, Participant } from '#lib/api.js';
	import ActivityDialog from '#lib/components/ActivityDialog.svelte';
	import { session } from '#lib/session.svelte.js';
	import PageTitle from '#lib/components/PageTitle.svelte';
	import * as Accordion from '#lib/components/ui/accordion/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import StudentTable from '#lib/components/StudentTable.svelte';
	import TokenPanel from '#lib/components/TokenPanel.svelte';
	import { Button } from '#lib/components/ui/button/index.js';

	const tabs = [
		{ hash: '#proktor', label: 'Proktor' },
		{ hash: '#siswa', label: 'Siswa' },
		{ hash: '#masalah', label: 'Masalah' }
	];
	// page.url tidak ikut berubah saat tombol Kembali hanya mengganti hash.
	let hash = $state(location.hash);
	const tab = $derived(tabs.find((t) => t.hash === hash)?.hash ?? '#proktor');


	// Contoh memakai komponen dashboard asli dengan data karangan.
	const ago = (seconds: number) => new Date(Date.now() - seconds * 1000).toISOString();
	const newToken = () =>
		Array.from({ length: 6 }, () => 'ABCDEFGHJKMNPQRSTUVWXYZ23456789'[Math.floor(Math.random() * 31)]).join('');
	let exam = $state<Exam>({
		id: 'contoh', url: 'https://forms.gle/contoh', extra_hosts: [], token: 'K7M4QX',
		token_expires_at: ago(-300), created_at: ago(0), closed_at: null, participant_count: 0
	});
	const student = (id: string, name: string, more: Partial<Participant>): Participant => ({
		id, name, device_name: '', platform: 'windows', app_version: '', locked: true, online: true,
		violation_count: 0, joined_at: ago(600), last_seen_at: ago(5), finished_at: null, ...more
	});
	const students = [
		student('1', 'Aisyah', { device_name: 'LAB-01' }),
		student('2', 'Budi', { device_name: 'LAB-02', violation_count: 2 }),
		student('3', 'Citra', { platform: 'android', online: false, last_seen_at: ago(150) }),
		student('4', 'Dimas', { device_name: 'LAB-04', locked: false }),
		student('5', 'Eka', { device_name: 'LAB-05', online: false, finished_at: ago(60) })
	];
	let detail = $state<Participant | null>(null);
	const sampleActivities = async (id: string): Promise<Activity[]> => [
		...(id === '2'
			? [
					{ id: 3, type: 'blocked_app', detail: 'WhatsApp', is_violation: true, occurred_at: ago(120) },
					{ id: 2, type: 'app_left', detail: '', is_violation: true, occurred_at: ago(300) }
				]
			: []),
		{ id: 1, type: 'joined', detail: '', is_violation: false, occurred_at: ago(600) }
	];

	const statuses = [
		['bg-emerald-500', 'Online', 'Perangkat terkunci dan terhubung. Tidak perlu tindakan.'],
		['bg-amber-500', 'Belum terkunci', 'Siswa sudah masuk, tetapi perangkatnya belum terkunci. Di Android, minta siswa memilih Sematkan atau Pin.'],
		['bg-destructive', 'Offline', 'Tidak ada kabar lebih dari satu menit. Periksa internet atau datangi siswanya.'],
		['bg-muted-foreground', 'Selesai', 'Siswa menekan Selesai Ujian, atau kuncinya Anda lepas.']
	];

	const problems = [
		['Ada versi baru aplikasi', 'Tombol Perbarui muncul di layar masuk ExamBro bila ada versi baru. Tekan sebelum ujian dimulai. Di Android, izinkan pemasangan dari ExamBro saat diminta, lalu pilih Update.'],
		['Token ditolak', 'Token hanya berlaku 5 menit, dan token lama langsung mati saat proktor membuat yang baru. Pakai token yang sedang tampil di dashboard, dan pastikan email proktor diketik sama persis.'],
		['Soal di HP tiba-tiba tertutup', 'Ada jendela melayang, layar terpisah, atau sematan yang dilepas. Siswa menutup jendela itu dan mengunci layar lagi; jawabannya tidak hilang. Kejadian ini tercatat di dashboard.'],
		['Siswa terlihat offline', 'Periksa koneksi internet di perangkat siswa. Begitu tersambung lagi, statusnya kembali online dengan sendirinya. Siswa tidak perlu masuk ulang.'],
		['Perangkat mati atau restart di tengah ujian', 'Buat token baru, lalu minta siswa masuk lagi dengan nama yang sama di perangkat yang sama. Kejadian ini tercatat sebagai "Masuk ulang di tengah ujian".'],
		['Google menolak login di dalam aplikasi', 'Google kadang memblokir login di browser selain Chrome atau Safari. Pakai Google Form yang tidak mewajibkan login, dan coba dulu sebelum hari ujian.'],
		['Soal membuka situs yang diblokir', 'Buka "Izinkan situs lain" di formulir ujian, lalu tambahkan domainnya, misalnya sso.kampus.ac.id. Setelah itu siswa yang sudah masuk perlu masuk ulang.'],
		['Siswa tidak bisa keluar dari layar ujian', 'Siswa menekan Selesai Ujian lalu Ya, selesai. Kalau tidak bisa, proktor membuka menu titik tiga di baris siswa itu, lalu memilih Lepas kunci.'],
		['Muncul peringatan saat memasang aplikasi', 'Di Windows, klik More info lalu Run anyway. Di macOS, buka Pengaturan Sistem, Privasi & Keamanan, lalu klik Tetap Buka. Di Android, izinkan browser memasang aplikasi.'],
		['HP Android meminta izin jaringan', 'Pilih Izinkan. Izin ini hanya diminta bila soal atau server berada di jaringan lokal sekolah.']
	];
</script>

<svelte:window onhashchange={() => (hash = location.hash)} />
<svelte:head>
	<title>Tutorial · ExamBro Jenderal</title>
	<meta name="description" content="Cara memakai ExamBro Jenderal untuk proktor dan siswa, dari menyiapkan ujian sampai selesai." />
</svelte:head>

{#snippet step(n: number, title: string, body: Snippet)}
	<li class="min-w-0">
		<Card.Root class="pb-(--card-spacing)! shadow-xs">
			<Card.Header class="flex items-center gap-3">
				<span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary text-sm font-semibold text-primary-foreground" aria-hidden="true">{n}</span>
				<h2 class="text-base font-semibold">{title}</h2>
			</Card.Header>
			<Card.Content class="grid grid-cols-1 gap-4 leading-relaxed sm:pl-15">{@render body()}</Card.Content>
		</Card.Root>
	</li>
{/snippet}

<div class="mx-auto grid w-full max-w-4xl grid-cols-1 gap-6">
	<PageTitle title="Tutorial" text="Pilih peran Anda. Baca sekali sebelum hari ujian, sekitar lima menit." />
	<Tabs.Root value={tab} onValueChange={(v) => (location.hash = v)}>
		<Tabs.List>
			{#each tabs as t (t.hash)}<Tabs.Trigger value={t.hash}>{t.label}</Tabs.Trigger>{/each}
		</Tabs.List>
	</Tabs.Root>

	{#if tab === '#proktor'}
		<ol class="grid grid-cols-1 gap-4">
			{#snippet prepare()}
				<ul class="grid list-disc gap-2 pl-5">
					<li>Pasang aplikasi ExamBro di setiap perangkat siswa dari <a href="/#download" class="font-medium underline underline-offset-4">halaman download</a>.</li>
					<li>Coba satu ujian percobaan sampai selesai di satu perangkat, termasuk mengirim jawaban.</li>
					<li>Minta siswa menyimpan pekerjaan dulu. Browser dan aplikasi chat yang terbuka akan ditutup saat ujian dimulai.</li>
				</ul>
			{/snippet}
			{@render step(1, 'Siapkan sebelum hari ujian', prepare)}

			{#snippet create()}
				<p>
					<a href="/login" class="font-medium underline underline-offset-4">Login dengan akun Google</a>, isi nama
					ruangan, tempel link ujian, lalu klik <strong>Buat token</strong>. Link bisa dari Google Form, Moodle,
					atau LMS lain.
				</p>
			{/snippet}
			{@render step(2, 'Buat token', create)}

			{#snippet share()}
				<p>
					Siswa butuh dua hal: email Anda dan token. Klik <strong>Tampilkan di proyektor</strong> agar terbaca dari
					belakang kelas. Ini contohnya, silakan dicoba:
				</p>
				<TokenPanel
					{exam}
					email="guru@sekolah.sch.id"
					busy={false}
					onrenew={() => (exam = { ...exam, token: newToken(), token_expires_at: ago(-300) })}
				/>
				<p>
					Token berlaku 5 menit. Kalau habis, klik <strong>Buat token baru</strong>. Siswa yang sudah mengerjakan
					tidak terganggu.
				</p>
			{/snippet}
			{@render step(3, 'Bagikan ke siswa', share)}

			{#snippet watch()}
				<p>
					Daftar siswa diperbarui otomatis. Angka merah berarti ada pelanggaran. Klik angkanya untuk melihat jam
					dan jenisnya, misalnya pada Budi:
				</p>
				<StudentTable participants={students} onactivity={(p) => (detail = p)} />
				<dl class="grid gap-3">
					{#each statuses as [dot, name, text] (name)}
						<div class="grid gap-x-4 sm:grid-cols-[10rem_1fr]">
							<dt class="flex items-center gap-2 font-semibold sm:self-start"><span class={['size-2.5 rounded-full', dot]}></span>{name}</dt>
							<dd>{text}</dd>
						</div>
					{/each}
				</dl>
				<p>
					Pelanggaran hanya dicatat dan tidak menghentikan ujian. Keputusannya tetap di tangan Anda, dan pengawasan
					di ruangan tetap diperlukan.
				</p>
			{/snippet}
			{@render step(4, 'Pantau siswa', watch)}

			{#snippet end()}
				<p>
					<strong>Lepas kunci</strong> mengakhiri ujian untuk satu siswa, misalnya saat perangkatnya bermasalah. Buka
					menu titik tiga di baris siswa itu.
				</p>
				<p>
					<strong>Tutup ujian</strong> mematikan token dan melepas kunci semua siswa. Pakai setelah semua jawaban
					terkirim. Riwayatnya tetap bisa dilihat di dashboard.
				</p>
				{#if session.me}<Button href="/dashboard" size="lg" class="w-fit">Buka dashboard</Button>
				{:else}<Button href="/login" size="lg" class="w-fit">Login Proktor</Button>{/if}
			{/snippet}
			{@render step(5, 'Akhiri ujian', end)}
		</ol>
	{:else if tab === '#siswa'}
		<ol class="grid grid-cols-1 gap-4">
			{#snippet install()}
				<p>
					Download ExamBro untuk Windows, macOS, Linux, atau Android dari
					<a href="/#download" class="font-medium underline underline-offset-4">halaman download</a>. Di lab sekolah,
					aplikasinya biasanya sudah terpasang.
				</p>
			{/snippet}
			{@render step(1, 'Pasang aplikasinya', install)}

			{#snippet save()}
				<p>Simpan tugas yang masih terbuka. Browser, chat, dan perekam layar akan ditutup. Di HP, isi baterai dan pastikan internet lancar.</p>
			{/snippet}
			{@render step(2, 'Simpan pekerjaan Anda', save)}

			{#snippet join()}
				<p>Buka ExamBro, lalu isi tiga kolom ini. Email dan token ditampilkan proktor di depan kelas.</p>
				<dl class="grid max-w-md gap-4 rounded-lg border p-4">
					{#each [['Email proktor', 'guru@sekolah.sch.id'], ['Token ujian', 'K7M4QX'], ['Nama peserta', 'Budi Santoso']] as [k, v] (k)}
						<div>
							<dt class="text-sm text-muted-foreground">{k}</dt>
							<dd class="mt-1 rounded-lg border border-input px-3 py-1.5 font-medium">{v}</dd>
						</div>
					{/each}
				</dl>
				<p>
					Klik <strong>Mulai ujian</strong>. Di HP Android, pilih <strong>Sematkan</strong> atau <strong>Pin</strong>
					saat ditanya. Soal baru muncul setelah perangkat terkunci.
				</p>
			{/snippet}
			{@render step(3, 'Masuk ke ujian', join)}

			{#snippet work()}
				<p>Kerjakan seperti biasa. Hal berikut tercatat dan dilihat proktor:</p>
				<ul class="grid list-disc gap-2 pl-5">
					<li>berpindah atau keluar dari aplikasi ExamBro</li>
					<li>membuka aplikasi lain, seperti browser atau WhatsApp</li>
					<li>menekan pintasan seperti Alt+Tab</li>
					<li>melepas sematan layar atau membagi layar di HP</li>
					<li>menutup aplikasi lalu masuk lagi di tengah ujian</li>
				</ul>
				<p>Kalau halaman soal macet, klik <strong>Muat ulang</strong> di bagian atas. Isian yang belum dikirim bisa hilang.</p>
			{/snippet}
			{@render step(4, 'Kerjakan soal', work)}

			{#snippet done()}
				<p>
					Kirim jawaban di halaman soal dulu. Setelah itu klik <strong>Selesai Ujian</strong> (di HP:
					<strong>Selesai</strong>), lalu <strong>Ya, selesai</strong>. Perangkat kembali normal.
				</p>
			{/snippet}
			{@render step(5, 'Kirim, lalu selesai', done)}
		</ol>
	{:else}
		<Card.Root class="shadow-xs">
			<Card.Content>
				<Accordion.Root type="multiple" value={[problems[0][0]]}>
					{#each problems as [title, text] (title)}
						<Accordion.Item value={title}>
							<Accordion.Trigger>{title}</Accordion.Trigger>
							<Accordion.Content class="leading-relaxed text-muted-foreground">{text}</Accordion.Content>
						</Accordion.Item>
					{/each}
				</Accordion.Root>
			</Card.Content>
		</Card.Root>
	{/if}
</div>

<ActivityDialog bind:participant={detail} load={sampleActivities} />
