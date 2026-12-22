<script lang="ts">
	import { onMount } from 'svelte';

	// Karakter yang sama dengan token asli: tanpa 0/O dan 1/I/L yang mirip.
	const CHARS = [...'ABCDEFGHJKMNPQRSTUVWXYZ23456789'];
	const LIFETIME = 300;

	let token = $state('K7M4QX');
	let left = $state(LIFETIME);
	let filled = $state(false);

	const letters = $derived([...token]);
	// Di layar sempit cukup sebelas kolom, termasuk semua karakter token.
	const narrow = $derived(new Set([...new Set([...token, ...'ACEHNRTW369'])].slice(0, 11)));

	function generate() {
		filled = false;
		token = Array.from({ length: 6 }, () => CHARS[Math.floor(Math.random() * CHARS.length)]).join('');
		left = LIFETIME;
		requestAnimationFrame(() => requestAnimationFrame(() => (filled = true)));
	}

	onMount(() => {
		requestAnimationFrame(() => (filled = true));
		const t = setInterval(() => (left > 0 ? left-- : generate()), 1000);
		return () => clearInterval(t);
	});
</script>

<div class="sheet">
	<div class="info">
		<p class="label">Username proktor</p>
		<p class="email">guru@sekolah.sch.id</p>
		<p class="label token-label">Token</p>
		<p class="token" aria-live="polite">{token}</p>
		<p class="label">
			Berlaku <span class="tabular-nums">{Math.floor(left / 60)}:{String(left % 60).padStart(2, '0')}</span> lagi
		</p>
		<button type="button" onclick={generate}>Buat token contoh</button>
	</div>
	<div class="grid" aria-hidden="true">
		{#each letters as letter, row (row)}
			<div class="row">
				{#each CHARS as c (c)}
					<span
						class={['bubble', !narrow.has(c) && 'wide-only', filled && c === letter && 'on']}
						style:transition-delay={filled ? `${row * 110}ms` : '0ms'}>{c}</span
					>
				{/each}
			</div>
		{/each}
	</div>
</div>

<style>
	.sheet {
		display: grid;
		background: var(--paper);
		border: 1.5px solid var(--print);
		border-radius: 4px;
	}
	.info {
		padding: 1.5rem;
		border-bottom: 1.5px solid var(--print);
	}
	.label {
		font-size: 0.875rem;
		color: var(--soft);
	}
	.email {
		font-weight: 600;
	}
	.token-label {
		margin-top: 1rem;
	}
	.token {
		font-size: 2.75rem;
		font-weight: 750;
		font-stretch: 115%;
		letter-spacing: 0.04em;
		line-height: 1.1;
	}
	button {
		margin-top: 1.25rem;
		min-height: 2.75rem;
		padding-inline: 1rem;
		border: 1.5px solid var(--ink);
		border-radius: 4px;
		font-weight: 600;
		cursor: pointer;
	}
	button:hover {
		background: var(--ink);
		color: var(--paper);
	}
	.grid {
		display: grid;
		align-content: center;
		gap: 0.5rem;
		padding: 1.5rem 1rem 1.5rem 0;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 2px;
	}
	/* Tanda hitam di tepi kertas yang dibaca mesin pemindai LJK. */
	.row::before {
		content: '';
		flex: none;
		width: 1rem;
		height: 0.4rem;
		margin-right: 0.75rem;
		background: var(--ink);
	}
	.bubble {
		position: relative;
		flex: 0 1 1.5rem;
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		border: 1.25px solid var(--print);
		border-radius: 50%;
		font-size: 0.6875rem;
		color: var(--print-text);
	}
	.bubble::after {
		content: '';
		position: absolute;
		inset: -2px;
		border-radius: 48% 52% 50% 50% / 52% 49% 51% 48%;
		background: var(--pencil);
		transform: scale(0);
		transition: transform 0.28s cubic-bezier(0.2, 0.8, 0.3, 1);
		transition-delay: inherit;
	}
	.bubble.on::after {
		transform: scale(1) rotate(-14deg);
	}
	@media (width < 64rem) {
		.wide-only {
			display: none;
		}
	}
	@media (width >= 64rem) {
		.sheet {
			grid-template-columns: 21rem 1fr;
		}
		.info {
			border-bottom: 0;
			border-right: 1.5px solid var(--print);
		}
		.grid {
			padding-right: 1.5rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble::after {
			transition: none;
		}
	}
</style>
