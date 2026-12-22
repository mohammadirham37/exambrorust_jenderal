<script lang="ts">
	import Brand from '#lib/components/Brand.svelte';
	import EscapeDemo from '#lib/components/EscapeDemo.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import TokenSheet from '#lib/components/TokenSheet.svelte';
	import { downloads } from '#lib/downloads.js';

	const steps = [
		{ by: 'proktor', title: 'Buat token', text: 'Login dengan Google, isi nama ruangan, tempel link ujian, lalu klik Buat token.' },
		{ by: 'proktor', title: 'Tampilkan di proyektor', text: 'Siswa butuh dua hal: email Anda dan token. Token berlaku 5 menit dan bisa dibuat lagi kapan saja.' },
		{ by: 'siswa', title: 'Masuk dari aplikasi', text: 'Isi username proktor, token, dan nama. Soal baru terbuka setelah perangkat terkunci.' },
		{ by: 'proktor', title: 'Pantau kelas', text: 'Dashboard menunjukkan siapa yang online dan siapa yang mencoba keluar, lengkap dengan jamnya.' },
		{ by: 'siswa', title: 'Tekan Selesai Ujian', text: 'Setelah jawaban terkirim, kunci dilepas dan perangkat kembali normal.' }
	];

	const questions = [
		['Apakah soal harus dipindah ke ExamBro?', 'Tidak. Soal tetap di Google Form, Moodle, atau LMS yang sudah Anda pakai. ExamBro hanya membuka link ujiannya.'],
		['Apakah siswa perlu membuat akun?', 'Tidak. Siswa cukup mengisi username proktor, token, dan nama di aplikasi.'],
		['Bagaimana kalau token habis saat siswa masih mengerjakan?', 'Tidak masalah. Token hanya dipakai untuk masuk, jadi siswa yang sudah mulai tidak terganggu.'],
		['Bagaimana kalau perangkat siswa bermasalah di tengah ujian?', 'Proktor bisa melepas kunci satu siswa dari dashboard. Untuk melanjutkan, siswa masuk lagi dengan token baru.'],
		['Kenapa muncul peringatan saat memasang?', 'Aplikasi ini belum memakai sertifikat berbayar dari Microsoft dan Apple. Di Windows, klik More info lalu Run anyway. Di macOS, buka Pengaturan Sistem, Privasi & Keamanan, lalu klik Tetap Buka. Di Android, izinkan browser memasang aplikasi.'],
		['Apakah bisa dipakai di iPhone?', 'Belum. ExamBro tersedia untuk Windows, macOS, Linux, dan Android.']
	];

	const ua = navigator.userAgent;
	const mine = /Android/.test(ua) ? 'Android' : /Windows/.test(ua) ? 'Windows'
		: /iPhone|iPad/.test(ua) ? '' : /Mac/.test(ua) ? 'macOS' : /Linux/.test(ua) ? 'Linux' : '';
	const apps = downloads.toSorted((a, b) => Number(b.name === mine) - Number(a.name === mine));
</script>

<svelte:head>
	<title>ExamBro Jenderal, browser ujian untuk sekolah</title>
	<meta
		name="description"
		content="ExamBro mengunci perangkat siswa selama ujian online dan melaporkan pelanggaran ke dashboard proktor. Bisa dipakai dengan Google Form, Moodle, dan LMS lain."
	/>
</svelte:head>

<div class="landing">
	<div class="wash">
		<header class="wrap top">
			<Brand />
			<nav aria-label="Utama">
				<a class="link" href="#simulasi">Simulasi</a>
				<a class="link" href="#cara-pakai">Cara pakai</a>
				<a class="link" href="/tutorial">Tutorial</a>
				<a class="link" href="#download">Download</a>
				<ThemeToggle />
				<a class="btn small" href="/login">Login<span class="more">&nbsp;Proktor</span></a>
			</nav>
		</header>

		<section class="wrap hero">
			<h1>Ujian online, layar siswa terkunci di soal</h1>
			<div class="intro">
				<p>
					Tempel link Google Form, Moodle, atau LMS Anda, lalu bagikan tokennya. ExamBro mengunci
					perangkat siswa dan mencatat setiap upaya keluar.
				</p>
				<div class="actions">
					<a class="btn" href="/login">Saya proktor, buat token</a>
					<a class="btn plain" href="#download">Saya siswa, download aplikasi</a>
				</div>
			</div>
			<div class="sheet"><TokenSheet /></div>
		</section>
	</div>

	<section id="simulasi" class="wrap block">
		<h2>Coba keluar dari ujian</h2>
		<p class="lead">Klik tombol di bawah layar siswa, lalu lihat apa yang diterima proktor.</p>
		<EscapeDemo />
	</section>

	<section id="cara-pakai" class="wash block">
		<div class="wrap">
			<h2>Satu ujian, lima langkah</h2>
			<div class="lanes" aria-hidden="true"><span>Proktor</span><span>Siswa</span></div>
			<ol class="steps">
				{#each steps as s, i (s.title)}
					<li class={s.by}>
						<span class="num" aria-hidden="true">{i + 1}</span>
						<div>
							<h3>{s.title}</h3>
							<p class="by">{s.by === 'siswa' ? 'Siswa' : 'Proktor'}</p>
							<p>{s.text}</p>
						</div>
					</li>
				{/each}
			</ol>
			<p class="more-help"><a class="btn plain" href="/tutorial">Buka tutorial lengkap</a></p>
		</div>
	</section>

	<section id="download" class="wrap block split">
		<div>
			<h2>Aplikasi siswa</h2>
			<p class="lead">
				Dipasang di perangkat yang dipakai ujian. Proktor tidak perlu memasang apa pun, cukup buka
				dashboard di browser.
			</p>
		</div>
		<ul class="apps">
			{#each apps as d (d.name)}
				<li class={[d.name === mine && 'mine']}>
					<div>
						<p class="app">{d.name}</p>
						<p class="soft">{d.note}{#if d.name === mine}. Cocok untuk perangkat ini.{/if}</p>
					</div>
					<div class="files">
						{#each d.files as f (f.url)}
							<a class={['btn', 'small', d.name !== mine && 'plain']} href={f.url} aria-label="Download untuk {d.name} ({f.url.split('.').pop()})">{f.label}</a>
						{/each}
					</div>
				</li>
			{/each}
		</ul>
	</section>

	<section class="wrap block split last">
		<h2>Yang sering ditanyakan</h2>
		<div class="faq">
			{#each questions as [q, a] (q)}
				<details>
					<summary>{q}</summary>
					<p>{a}</p>
				</details>
			{/each}
		</div>
	</section>

	<footer>
		<div class="wrap foot">
			<p>© 2026 ExamBro Jenderal</p>
			<a class="link" href="/login">Login Proktor</a>
		</div>
	</footer>
</div>

<style>
	/* Tinta cetak LJK memakai cyan logo; navy untuk teks, abu pensil 2B untuk isian. */
	.landing {
		--ink: #071a33;
		--ink-fixed: #071a33;
		--paper: #ffffff;
		--wash: #def4fd;
		--print: #6fcdec;
		--print-text: #14799c;
		--pencil: #33383f;
		--soft: #48607a;
		--violation: #c9202d;
		font-family: 'Archivo Variable', sans-serif;
		background: var(--paper);
		color: var(--ink);
		line-height: 1.55;
	}
	:global(.dark) .landing {
		--ink: #eaf7fd;
		--ink-fixed: #1a4a7c;
		--paper: #071a33;
		--wash: #0c2747;
		--print: #2f7fa6;
		--print-text: #7cc9e6;
		--pencil: #eaf7fd;
		--soft: #a5bfd4;
		--violation: #ff8088;
	}
	.landing :global(:is(a, button, summary):focus-visible) {
		outline: 3px solid #0b8fc0;
		outline-offset: 3px;
	}
	.wrap {
		width: min(100% - 2.5rem, 75rem);
		margin-inline: auto;
	}
	.wash {
		background: var(--wash);
	}
	section {
		scroll-margin-top: 1rem;
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 4.5rem;
		white-space: nowrap;
	}
	nav {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.link {
		padding: 0.5rem 0.75rem;
		font-weight: 500;
	}
	.link:hover {
		text-decoration: underline;
		text-underline-offset: 0.3em;
	}
	nav .link,
	.more {
		display: none;
	}
	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 3.25rem;
		padding: 0.5rem 1.375rem;
		border: 1.5px solid var(--ink);
		border-radius: 4px;
		background: var(--ink);
		color: var(--paper);
		font-weight: 600;
		text-align: center;
	}
	.btn:hover {
		background: color-mix(in oklab, var(--ink) 85%, #35c6f4);
	}
	.btn.plain {
		background: transparent;
		color: var(--ink);
	}
	.btn.plain:hover {
		background: color-mix(in oklab, transparent 90%, var(--ink));
	}
	.btn.small {
		min-height: 2.75rem;
		padding-inline: 1rem;
	}
	h1,
	h2 {
		font-weight: 760;
		font-stretch: 118%;
		letter-spacing: -0.025em;
		text-wrap: balance;
	}
	h1 {
		font-size: clamp(2.375rem, 5.6vw, 4.5rem);
		line-height: 1.02;
	}
	h2 {
		font-size: clamp(1.75rem, 3.2vw, 2.5rem);
		line-height: 1.1;
	}
	.hero {
		display: grid;
		gap: 2rem;
		padding-block: 2.5rem 4rem;
	}
	.intro {
		font-size: 1.125rem;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 1.5rem;
		font-size: 1rem;
	}
	.sheet {
		min-width: 0;
	}
	.block {
		padding-block: 5rem;
	}
	.lead {
		max-width: 38rem;
		margin-block: 0.75rem 2rem;
		font-size: 1.125rem;
		color: var(--soft);
	}
	.lanes {
		display: none;
	}
	.steps {
		display: grid;
		gap: 2rem;
		margin-top: 2.5rem;
	}
	.steps li {
		display: grid;
		grid-template-columns: 2.5rem 1fr;
		gap: 1rem;
	}
	.num {
		display: grid;
		place-items: center;
		width: 2.5rem;
		height: 2.5rem;
		border: 1.5px solid var(--ink);
		border-radius: 50%;
		font-weight: 700;
	}
	.proktor .num {
		background: var(--ink);
		color: var(--paper);
	}
	h3 {
		font-size: 1.25rem;
		font-weight: 680;
		line-height: 1.3;
	}
	.by,
	.soft {
		color: var(--soft);
	}
	.by {
		font-weight: 600;
	}
	.more-help {
		margin-top: 2.5rem;
	}
	.split {
		display: grid;
		gap: 1.5rem;
	}
	.apps li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 5rem;
		padding: 0.875rem 1.25rem;
		border-bottom: 1.5px solid var(--print);
	}
	.files {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 0.5rem;
	}
	.apps .mine {
		border-bottom: 0;
		border-radius: 4px;
		background: var(--wash);
	}
	.app {
		font-size: 1.25rem;
		font-weight: 680;
	}
	.last {
		padding-top: 0;
	}
	details {
		border-bottom: 1.5px solid var(--print);
	}
	summary {
		padding-block: 1.125rem;
		font-size: 1.125rem;
		font-weight: 600;
		cursor: pointer;
	}
	details p {
		max-width: 40rem;
		padding-bottom: 1.25rem;
		color: var(--soft);
	}
	footer {
		border-top: 1.5px solid var(--print);
	}
	.foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		padding-block: 1.5rem;
	}
	@media (width >= 48rem) {
		nav .link {
			display: block;
		}
		.more {
			display: inline;
		}
		.lanes,
		.steps {
			display: grid;
			grid-template-columns: 1fr 1fr;
			column-gap: 4rem;
		}
		.lanes {
			margin-top: 2.5rem;
			font-size: 1.125rem;
			font-weight: 600;
		}
		.lanes span {
			padding-bottom: 0.75rem;
			border-bottom: 1.5px solid var(--ink);
		}
		.steps {
			margin-top: 2rem;
		}
		/* Setiap langkah berada di jalur orang yang mengerjakannya. */
		.steps .siswa {
			grid-column: 2;
		}
		.steps .proktor {
			grid-column: 1;
		}
		.by {
			position: absolute;
			clip-path: inset(50%);
		}
	}
	@media (width >= 64rem) {
		.hero {
			grid-template-columns: 1.45fr 1fr;
			align-items: end;
			column-gap: 4rem;
			row-gap: 3rem;
			padding-top: 3.5rem;
		}
		.sheet {
			grid-column: 1 / -1;
		}
		.split {
			grid-template-columns: 1fr 1.6fr;
			column-gap: 4rem;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		:global(html:has(.landing)) {
			scroll-behavior: smooth;
		}
	}
</style>
