<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import Brand from '#lib/components/Brand.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import { downloads } from '#lib/downloads.js';

	const steps = [
		{
			who: 'Proktor',
			title: 'Siapkan token',
			text: 'Login dengan akun Google, isi nama ruangan, tempel URL ujian, lalu klik Generate Token. Token 6 karakter berlaku 5 menit.'
		},
		{
			who: 'Proktor',
			title: 'Bagikan ke siswa',
			text: 'Tampilkan email proktor dan token di proyektor. Kalau token habis, buat lagi. Siswa yang sudah masuk tidak terganggu.'
		},
		{
			who: 'Siswa',
			title: 'Masuk dari aplikasi',
			text: 'Isi username proktor, token, dan nama. Soal baru terbuka setelah perangkat terkunci.'
		},
		{
			who: 'Proktor',
			title: 'Pantau dari dashboard',
			text: 'Lihat siapa yang online dan siapa yang mencoba keluar aplikasi, lengkap dengan jam dan jenis pelanggarannya.'
		},
		{
			who: 'Siswa',
			title: 'Selesai Ujian',
			text: 'Setelah jawaban terkirim, siswa menekan Selesai Ujian dan perangkat kembali normal.'
		}
	];

	const protections = [
		['Komputer', 'Layar penuh tanpa tombol tutup, pintasan seperti Alt+Tab diblokir, dan aplikasi terlarang ditutup otomatis.'],
		['Android', 'Layar disematkan, tangkapan layar diblokir, dan setiap upaya keluar tercatat.'],
		['Situs', 'Siswa hanya bisa membuka domain ujian, halaman login, dan domain yang Anda izinkan.']
	];
</script>

<header class="border-b">
	<div class="mx-auto flex h-16 max-w-5xl items-center justify-between px-4">
		<Brand />
		<div class="flex items-center gap-2">
			<ThemeToggle />
			<Button href="/login" variant="outline">Login Proktor</Button>
		</div>
	</div>
</header>

<main class="mx-auto max-w-5xl px-4">
	<section class="grid items-center gap-12 py-16 md:grid-cols-[1.2fr_1fr] md:py-24">
		<div>
			<h1 class="text-4xl font-semibold tracking-tight text-balance md:text-5xl">
				Browser ujian yang mengunci perangkat siswa
			</h1>
			<p class="mt-5 max-w-prose text-lg text-muted-foreground">
				Pakai Google Form, Moodle, atau LMS yang sudah ada. ExamBro mengunci layar selama ujian dan
				melaporkan pelanggaran ke dashboard proktor.
			</p>
			<div class="mt-8 flex flex-wrap gap-3">
				<Button href="#download" size="lg">Download aplikasi</Button>
				<Button href="/login" size="lg" variant="outline">Login Proktor</Button>
			</div>
		</div>
		<div class="rounded-xl border bg-card p-6" aria-hidden="true">
			<p class="text-sm text-muted-foreground">Username proktor</p>
			<p class="font-medium">guru@sekolah.sch.id</p>
			<p class="mt-5 text-sm text-muted-foreground">Token</p>
			<p class="font-mono text-5xl font-semibold tracking-[0.15em] text-primary">K7M4QX</p>
			<p class="mt-5 text-sm text-muted-foreground">Berlaku 4:32 lagi</p>
		</div>
	</section>

	<section class="border-t py-16">
		<h2 class="text-2xl font-semibold tracking-tight">Alur ujian</h2>
		<ol class="mt-8 divide-y border-y">
			{#each steps as step, i (step.title)}
				<li class="grid gap-1 py-5 md:grid-cols-[3rem_14rem_1fr] md:gap-4">
					<span class="font-mono text-muted-foreground">{i + 1}</span>
					<div>
						<p class="font-medium">{step.title}</p>
						<p class="text-sm text-primary">{step.who}</p>
					</div>
					<p class="text-muted-foreground">{step.text}</p>
				</li>
			{/each}
		</ol>
	</section>

	<section class="py-16">
		<h2 class="text-2xl font-semibold tracking-tight">Yang dikunci</h2>
		<dl class="mt-8 grid gap-8 md:grid-cols-3">
			{#each protections as [name, text] (name)}
				<div>
					<dt class="font-medium">{name}</dt>
					<dd class="mt-2 text-muted-foreground">{text}</dd>
				</div>
			{/each}
		</dl>
	</section>

	<section id="download" class="border-t py-16">
		<h2 class="text-2xl font-semibold tracking-tight">Download</h2>
		<ul class="mt-8 divide-y border-y">
			{#each downloads as d (d.name)}
				<li class="flex items-center justify-between gap-4 py-4">
					<div>
						<p class="font-medium">{d.name}</p>
						<p class="text-sm text-muted-foreground">{d.note}</p>
					</div>
					{#if d.url}
						<Button href={d.url} variant="outline">Download</Button>
					{:else}
						<span class="text-sm text-muted-foreground">Segera hadir</span>
					{/if}
				</li>
			{/each}
		</ul>
	</section>
</main>

<footer class="border-t py-8 text-center text-sm text-muted-foreground">© 2026 ExamBro Jenderal</footer>
