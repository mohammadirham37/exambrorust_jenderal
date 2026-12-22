<script lang="ts">
	import CopyIcon from '@lucide/svelte/icons/copy';
	import PresentationIcon from '@lucide/svelte/icons/presentation';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { toast } from 'svelte-sonner';
	import { serverNow, type Exam } from '#lib/api.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';

	let {
		exam,
		email,
		busy,
		onrenew,
		class: className
	}: { exam: Exam; email: string; busy: boolean; onrenew: () => void; class?: string } = $props();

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

{#snippet cells(size: string)}
	<p class={['flex w-full', size, !left && 'text-muted-foreground line-through']} aria-label="Token {[...exam.token].join(' ')}">
		{#each exam.token as c, i (i)}
			<span
				aria-hidden="true"
				class="grid flex-1 place-items-center border-y border-r border-input py-[0.3em] leading-none font-semibold first:rounded-l-lg first:border-l last:rounded-r-lg"
				>{c}</span
			>
		{/each}
	</p>
{/snippet}

<Card.Root class={['shadow-xs', className]}>
	<Card.Header>
		<Card.Title>Token untuk siswa</Card.Title>
		<Card.Description>Siswa mengisi username dan token ini di aplikasi ExamBro.</Card.Description>
		<Card.Action>
			{#if left}<Badge variant="secondary" class="tabular-nums">{countdown}</Badge>
			{:else}<Badge variant="destructive">Kedaluwarsa</Badge>{/if}
		</Card.Action>
	</Card.Header>
	<Card.Content class="grid gap-5">
		<div class="grid gap-1">
			<span class="text-sm text-muted-foreground">Username proktor</span>
			<span class="text-base font-medium break-all">{email}</span>
		</div>
		<div class="grid max-w-md gap-3">
			{@render cells('text-3xl sm:text-4xl')}
			<Progress value={left} max={LIFETIME} aria-label="Sisa waktu token" />
			<p class="text-sm text-muted-foreground">
				{left ? `Berlaku ${countdown} lagi.` : 'Buat token baru untuk siswa yang belum masuk.'} Siswa yang sudah masuk
				tidak terpengaruh.
			</p>
		</div>
	</Card.Content>
	<Card.Footer class="flex-wrap gap-2">
		<Button onclick={() => (showBig = true)}><PresentationIcon />Tampilkan di proyektor</Button>
		<Button onclick={copy} variant="outline"><CopyIcon />Salin</Button>
		<Button onclick={onrenew} disabled={busy} variant="outline"><RefreshCwIcon />Buat token baru</Button>
	</Card.Footer>
</Card.Root>

<Dialog.Root bind:open={showBig}>
	<Dialog.Content class="flex h-[92svh] w-[96vw] max-w-none flex-col items-center justify-center gap-10 px-[4vw] text-center sm:max-w-none">
		<Dialog.Header class="items-center text-center">
			<Dialog.Title class="text-xl font-normal text-muted-foreground">Username proktor</Dialog.Title>
			<p class="text-[clamp(1.25rem,4vw,3.5rem)] leading-tight font-semibold break-all">{email}</p>
		</Dialog.Header>
		<div class="grid w-full gap-3">
			<p class="text-xl text-muted-foreground">Token</p>
			{@render cells('text-[clamp(2.25rem,11vw,11rem)]')}
		</div>
		<p class="text-2xl text-muted-foreground tabular-nums">
			{left ? `Berlaku ${countdown} lagi` : 'Token kedaluwarsa'}
		</p>
	</Dialog.Content>
</Dialog.Root>
