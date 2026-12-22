<script lang="ts">
	import LockIcon from '@lucide/svelte/icons/lock';
	import { activityLabel, time } from '#lib/labels.js';

	type Entry = { id: number; type: string; detail: string; violation: boolean; at: string };

	// Jenis dan penghitungannya sama dengan yang dicatat server.
	const attempts = [
		{ button: 'Tekan Alt+Tab', type: 'blocked_shortcut', detail: 'Alt+Tab', violation: true, reply: 'Alt+Tab diblokir. Soal tetap di layar.' },
		{ button: 'Buka WhatsApp', type: 'blocked_app', detail: 'WhatsApp', violation: true, reply: 'WhatsApp langsung ditutup.' },
		{ button: 'Cari di Google', type: 'navigation_blocked', detail: 'google.com', violation: false, reply: 'Situs di luar ujian tidak bisa dibuka.' }
	];

	let log = $state<Entry[]>([]);
	let reply = $state('');
	let finished = $state(false);
	const violations = $derived(log.filter((e) => e.violation).length);

	function add(type: string, detail: string, violation: boolean) {
		log = [{ id: log.length, type, detail, violation, at: new Date().toISOString() }, ...log];
	}
	function finish() {
		finished = true;
		reply = '';
		add('finished', '', false);
	}
	function restart() {
		log = [];
		reply = '';
		finished = false;
	}
</script>

<div class="demo">
	<div>
		<h3>Layar siswa</h3>
		<div class="screen">
			<div class="bar">
				<span class="who"><LockIcon class="size-4" aria-hidden="true" />Budi, Lab Komputer 1</span>
				{#if !finished}<button type="button" class="finish" onclick={finish}>Selesai Ujian</button>{/if}
			</div>
			<div class="question">
				{#if finished}
					<p class="q">Ujian selesai</p>
					<p>Kunci dilepas dan komputer kembali normal.</p>
					<button type="button" class="try" onclick={restart}>Ulangi simulasi</button>
				{:else}
					<p class="q">12. Ibu kota Provinsi Riau adalah ...</p>
					<ul>
						{#each ['Padang', 'Pekanbaru', 'Jambi', 'Medan'] as a, i (a)}
							<li><span class={['opt', i === 1 && 'picked']}>{'ABCD'[i]}</span>{a}</li>
						{/each}
					</ul>
				{/if}
			</div>
			<p class="reply" role="status">{reply}</p>
		</div>
		{#if !finished}
			<div class="tries">
				{#each attempts as a (a.type)}
					<button
						type="button"
						class="try"
						onclick={() => {
							reply = a.reply;
							add(a.type, a.detail, a.violation);
						}}>{a.button}</button
					>
				{/each}
			</div>
		{/if}
	</div>

	<div>
		<h3>Dashboard proktor</h3>
		<div class="dash">
			<div class="student">
				<div>
					<p class="name">Budi</p>
					<p class="status"><span class={['dot', finished && 'done']}></span>{finished ? 'Selesai' : 'Online'}</p>
				</div>
				<p class={['count', violations > 0 && 'bad']}><strong>{violations}</strong> pelanggaran</p>
			</div>
			<ol>
				{#each log as e (e.id)}
					<li>
						<span class="tabular-nums">{time(e.at)}</span>
						<span><span class={e.violation ? 'bad' : ''}>{activityLabel(e.type)}</span>{#if e.detail}<br />{e.detail}{/if}</span>
					</li>
				{:else}
					<li class="empty">Belum ada catatan. Klik salah satu tombol di bawah layar siswa.</li>
				{/each}
			</ol>
		</div>
	</div>
</div>

<style>
	.demo {
		display: grid;
		gap: 2rem;
	}
	h3 {
		margin-bottom: 0.75rem;
		font-weight: 600;
	}
	.screen {
		overflow: hidden;
		border: 6px solid var(--ink-fixed);
		border-radius: 10px;
		background: var(--paper);
	}
	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 3.25rem;
		padding: 0.25rem 0.5rem 0.5rem 0.75rem;
		background: var(--ink-fixed);
		color: white;
		font-size: 0.875rem;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.finish {
		min-height: 2.5rem;
		padding-inline: 0.875rem;
		border-radius: 4px;
		background: #35c6f4;
		color: #071a33;
		font-weight: 600;
		cursor: pointer;
	}
	.question {
		min-height: 13rem;
		padding: 1.5rem;
	}
	.q {
		margin-bottom: 1rem;
		font-size: 1.125rem;
		font-weight: 600;
	}
	.question li {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding-block: 0.25rem;
	}
	.opt {
		display: grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		border: 1.25px solid var(--print);
		border-radius: 50%;
		font-size: 0.75rem;
		color: var(--print-text);
	}
	.opt.picked {
		border-color: var(--pencil);
		background: var(--pencil);
		color: var(--pencil);
	}
	.reply {
		min-height: 2.75rem;
		padding: 0.625rem 1.5rem;
		background: var(--wash);
		font-size: 0.9375rem;
	}
	.tries {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-top: 1rem;
	}
	.try {
		min-height: 2.75rem;
		padding-inline: 1rem;
		border: 1.5px solid var(--ink);
		border-radius: 4px;
		font-weight: 600;
		cursor: pointer;
	}
	.try:hover {
		background: var(--ink);
		color: var(--paper);
	}
	.question .try {
		margin-top: 1.25rem;
	}
	.dash {
		border: 1.5px solid var(--print);
		border-radius: 4px;
		background: var(--paper);
	}
	.student {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		padding: 1rem 1.25rem;
		border-bottom: 1.5px solid var(--print);
	}
	.name {
		font-weight: 600;
	}
	.status {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-size: 0.875rem;
		color: var(--soft);
	}
	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: #10a56b;
	}
	.dot.done {
		background: var(--soft);
	}
	.count strong {
		font-size: 1.75rem;
		font-weight: 750;
	}
	.bad {
		color: var(--violation);
	}
	ol {
		height: 17rem;
		overflow-y: auto;
		padding: 0.5rem 1.25rem;
		font-size: 0.9375rem;
	}
	ol li {
		display: grid;
		grid-template-columns: 5rem 1fr;
		padding-block: 0.5rem;
		color: var(--soft);
	}
	ol li.empty {
		display: block;
	}
	@media (width >= 56rem) {
		.demo {
			grid-template-columns: 1.35fr 1fr;
		}
	}
</style>
