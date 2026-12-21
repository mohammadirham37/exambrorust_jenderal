<script lang="ts">
	import CopyIcon from '@lucide/svelte/icons/copy';
	import PresentationIcon from '@lucide/svelte/icons/presentation';
	import { toast } from 'svelte-sonner';
	import { serverNow, type Exam } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	let {
		exam,
		email,
		busy,
		onrenew
	}: { exam: Exam; email: string; busy: boolean; onrenew: () => void } = $props();

	let now = $state(serverNow());
	let showBig = $state(false);
	$effect(() => {
		const t = setInterval(() => (now = serverNow()), 500);
		return () => clearInterval(t);
	});

	const left = $derived(Math.min(300, Math.max(0, Math.ceil((Date.parse(exam.token_expires_at) - now) / 1000))));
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

{#snippet code(size: string)}
	<p
		class={['font-mono font-semibold tracking-[0.12em]', size, left ? 'text-primary' : 'text-muted-foreground line-through']}
	>
		{exam.token}
	</p>
{/snippet}

{#snippet status()}
	{#if left}
		Berlaku <span class="font-mono tabular-nums">{countdown}</span> lagi
	{:else}
		Token kedaluwarsa. Siswa yang sudah masuk tidak terpengaruh.
	{/if}
{/snippet}

<Card.Root>
	<Card.Header>
		<Card.Title>Token untuk siswa</Card.Title>
		<Card.Description class="truncate" title={exam.url}>{exam.url}</Card.Description>
	</Card.Header>
	<Card.Content class="grid gap-4">
		<div>
			<p class="text-sm text-muted-foreground">Username proktor</p>
			<p class="font-medium break-all">{email}</p>
		</div>
		<div>
			{@render code('text-5xl')}
			<p class="mt-2 text-sm text-muted-foreground">{@render status()}</p>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button onclick={onrenew} disabled={busy} variant={left ? 'outline' : 'default'}>Generate ulang</Button>
			<Button onclick={copy} variant="outline"><CopyIcon />Salin</Button>
			<Button onclick={() => (showBig = true)} variant="outline"><PresentationIcon />Proyektor</Button>
		</div>
	</Card.Content>
</Card.Root>

<Dialog.Root bind:open={showBig}>
	<Dialog.Content class="grid h-[92svh] w-[96vw] max-w-none place-content-center gap-8 text-center sm:max-w-none">
		<Dialog.Header class="items-center text-center">
			<Dialog.Title class="text-xl font-normal text-muted-foreground">Username proktor</Dialog.Title>
			<p class="text-[clamp(1.25rem,4vw,3.5rem)] font-semibold break-all">{email}</p>
		</Dialog.Header>
		<div>
			<p class="text-xl text-muted-foreground">Token</p>
			{@render code('text-[clamp(4rem,16vw,15rem)] leading-tight')}
		</div>
		<p class="text-2xl text-muted-foreground">{@render status()}</p>
	</Dialog.Content>
</Dialog.Root>
