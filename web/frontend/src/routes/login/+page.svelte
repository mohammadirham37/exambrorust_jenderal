<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '#lib/api.js';
	import Brand from '#lib/components/Brand.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';

	const messages: Record<string, string> = {
		google_off: 'Login Google belum dikonfigurasi di server.',
		google: 'Login Google gagal. Coba lagi.',
		state: 'Sesi login kedaluwarsa. Coba lagi.'
	};

	let config = $state<{ google: boolean; dev_login: boolean }>();
	let email = $state('');
	let error = $state(messages[page.url.searchParams.get('error') ?? ''] ?? '');

	onMount(async () => {
		try {
			config = await api.config();
		} catch (e) {
			error = (e as Error).message;
			return;
		}
		// Sudah login: langsung ke dashboard.
		api.me().then(() => goto('/dashboard'), () => {});
	});

	async function devLogin(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			await api.devLogin(email);
			await goto('/dashboard');
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

<main class="grid min-h-svh place-items-center bg-muted p-4">
	<div class="w-full max-w-sm">
		<div class="mb-6 flex justify-center"><Brand /></div>
		<Card.Root class="shadow-xs">
			<Card.Header class="text-center">
				<Card.Title class="text-xl">Masuk sebagai proktor</Card.Title>
				<Card.Description>
					Email Google Anda menjadi username proktor yang diisi siswa di aplikasi ExamBro.
				</Card.Description>
			</Card.Header>
			<Card.Content class="grid gap-4">
				{#if error}
					<p role="alert" class="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>
				{/if}
				{#if config?.google}
					<Button href="/auth/google" data-sveltekit-reload size="lg">Login dengan Google</Button>
				{:else if config && !config.dev_login}
					<p class="text-sm text-muted-foreground">
						Login Google belum dikonfigurasi. Isi GOOGLE_CLIENT_ID dan GOOGLE_CLIENT_SECRET di server.
					</p>
				{/if}
				{#if config?.dev_login}
					<form onsubmit={devLogin} class="grid gap-3 rounded-md border border-dashed p-3">
						<Label for="email">Login pengembangan (tanpa Google)</Label>
						<Input id="email" type="email" required bind:value={email} placeholder="guru@sekolah.sch.id" />
						<Button type="submit" variant="secondary">Masuk</Button>
					</form>
				{/if}
			</Card.Content>
		</Card.Root>
		<p class="mt-6 text-center text-sm">
			<a href="/tutorial" class="mr-6 text-muted-foreground underline-offset-4 hover:text-foreground hover:underline">Cara pakai</a>
			<a href="/" class="text-muted-foreground underline-offset-4 hover:text-foreground hover:underline">Halaman utama</a>
		</p>
	</div>
</main>
