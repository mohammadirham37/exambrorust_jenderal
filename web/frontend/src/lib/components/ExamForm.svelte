<script lang="ts">
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import LinkIcon from '@lucide/svelte/icons/link';
	import SchoolIcon from '@lucide/svelte/icons/school';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Collapsible from '#lib/components/ui/collapsible/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';

	let {
		id,
		busy,
		action,
		room,
		url,
		hosts,
		onsubmit
	}: {
		id: string;
		busy: boolean;
		action: string;
		room: string;
		url: string;
		hosts: string[];
		onsubmit: (room: string, url: string, hosts: string[]) => void;
	} = $props();

	// Salinan yang bisa diubah; nilai awal diambil sekali saat formulir dibuka.
	// svelte-ignore state_referenced_locally
	let form = $state({ room, url, hosts: hosts.join('\n') });

	function submit(e: SubmitEvent) {
		e.preventDefault();
		onsubmit(form.room.trim(), form.url.trim(), form.hosts.split(/[\s,]+/).filter(Boolean));
	}
</script>

<form onsubmit={submit}>
	<Field.Group>
		<Field.Field>
			<Field.Label for="{id}-room">Ruangan / Sekolah</Field.Label>
			<InputGroup.Root class="h-10">
				<InputGroup.Addon><SchoolIcon /></InputGroup.Addon>
				<InputGroup.Input id="{id}-room" required maxlength={80} bind:value={form.room} placeholder="Lab Komputer 1, SMA Negeri 1" />
			</InputGroup.Root>
			<Field.Description>Tampil sebagai tanda air di layar siswa.</Field.Description>
		</Field.Field>
		<Field.Field>
			<Field.Label for="{id}-url">Link ujian</Field.Label>
			<InputGroup.Root class="h-10">
				<InputGroup.Addon><LinkIcon /></InputGroup.Addon>
				<InputGroup.Input id="{id}-url" type="url" required bind:value={form.url} placeholder="https://forms.gle/..." />
			</InputGroup.Root>
			<Field.Description>Google Form, Moodle, atau LMS lain.</Field.Description>
		</Field.Field>
		<Collapsible.Root open={form.hosts !== ''}>
			<Collapsible.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm" class="group -ml-2.5 text-muted-foreground">
						<ChevronRightIcon class="transition-transform group-data-[state=open]:rotate-90" />Izinkan situs lain
					</Button>
				{/snippet}
			</Collapsible.Trigger>
			<Collapsible.Content class="pt-3">
				<Field.Field>
					<Field.Label for="{id}-hosts">Domain tambahan, satu per baris</Field.Label>
					<Textarea id="{id}-hosts" rows={2} bind:value={form.hosts} placeholder="sso.kampus.ac.id" />
					<Field.Description>
						Hanya perlu bila soal membuka situs lain. Domain ujian serta login Google dan Microsoft sudah
						diizinkan otomatis.
					</Field.Description>
				</Field.Field>
			</Collapsible.Content>
		</Collapsible.Root>
		<Button type="submit" size="lg" disabled={busy} class="w-full sm:w-fit sm:px-6">{action}</Button>
	</Field.Group>
</form>
