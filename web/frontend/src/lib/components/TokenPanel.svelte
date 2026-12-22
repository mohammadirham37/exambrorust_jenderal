<script lang="ts">
	import CopyIcon from '@lucide/svelte/icons/copy';
	import PresentationIcon from '@lucide/svelte/icons/presentation';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { toast } from 'svelte-sonner';
	import { serverNow, type Exam } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	let {
		exam,
		email,
		busy,
		onrenew
	}: { exam: Exam; email: string; busy: boolean; onrenew: () => void } = $props();

	const LIFETIME = 300;

	let now = $state(serverNow());
	let showBig = $state(false);
	$effect(() => {
		const t = setInterval(() => (now = serverNow()), 500);
		return () => clearInterval(t);
	});

	const left = $derived(
		Math.min(LIFETIME, Math.max(0, Math.ceil((Date.parse(exam.token_expires_at) - now) / 1000)))
	);
	const countdown = $derived(`${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`);

	async function copy() {
		try {
			await navigator.clipboard.writeText(`Username proktor: ${email}\nToken: ${exam.token}`);
			toast.success('Username dan token disalin');
		} catch {
			toast.error('Browser menolak akses clipboard');
		}
	}
</script>

<!-- Enam kotak seperti kolom isian di lembar jawaban. -->
{#snippet cells(big: boolean)}
	<p class={['cells', big && 'big', !left && 'expired']} aria-label="Token {[...exam.token].join(' ')}">
		{#each exam.token as c, i (i)}<span aria-hidden="true">{c}</span>{/each}
	</p>
{/snippet}

{#snippet status()}
	{#if left}
		Berlaku <strong class="text-foreground tabular-nums">{countdown}</strong> lagi
	{:else}
		Token kedaluwarsa. Siswa yang sudah masuk tidak terpengaruh.
	{/if}
{/snippet}

<div class="grid gap-5">
	<div>
		<p class="text-muted-foreground">Username proktor</p>
		<p class="text-lg font-semibold break-all">{email}</p>
	</div>
	<div>
		<p class="mb-1.5 text-muted-foreground">Token</p>
		<div class="w-fit max-w-full">
			{@render cells(false)}
			<div class="mt-3 h-1.5 overflow-hidden rounded-full bg-border" aria-hidden="true">
				<div
					class={['h-full origin-left transition-transform duration-500 ease-linear', left <= 60 ? 'bg-destructive' : 'bg-foreground']}
					style:transform="scaleX({left / LIFETIME})"
				></div>
			</div>
		</div>
		<p class="mt-2 text-muted-foreground">{@render status()}</p>
	</div>
	<div class="flex flex-wrap gap-2">
		<Button onclick={() => (showBig = true)}><PresentationIcon />Tampilkan di proyektor</Button>
		<Button onclick={copy} variant="outline"><CopyIcon />Salin</Button>
		<Button onclick={onrenew} disabled={busy} variant="outline"><RefreshCwIcon />Buat token baru</Button>
	</div>
</div>

<Dialog.Root bind:open={showBig}>
	<Dialog.Content class="grid h-[92svh] w-[96vw] max-w-none place-content-center justify-items-center gap-8 text-center sm:max-w-none">
		<Dialog.Header class="items-center text-center">
			<Dialog.Title class="text-xl font-normal text-muted-foreground">Username proktor</Dialog.Title>
			<p class="text-[clamp(1.25rem,4vw,3.5rem)] font-semibold break-all">{email}</p>
		</Dialog.Header>
		<div class="grid justify-items-center gap-2">
			<p class="text-xl text-muted-foreground">Token</p>
			{@render cells(true)}
		</div>
		<p class="text-2xl text-muted-foreground">{@render status()}</p>
	</Dialog.Content>
</Dialog.Root>

<style>
	.cells {
		display: flex;
		width: fit-content;
		max-width: 100%;
		border: 1.5px solid var(--print);
		border-radius: 4px;
		background: var(--paper);
		font-size: clamp(2rem, 9vw, 3.25rem);
		font-weight: 750;
		font-stretch: 112%;
		line-height: 1;
	}
	.cells span {
		display: grid;
		place-items: center;
		width: 1.38em;
		height: 1.6em;
	}
	.cells span + span {
		border-left: 1.5px solid var(--print);
	}
	.cells.big {
		font-size: clamp(2rem, 11vw, 11rem);
	}
	.cells.expired {
		color: var(--soft);
		text-decoration: line-through;
	}
</style>
