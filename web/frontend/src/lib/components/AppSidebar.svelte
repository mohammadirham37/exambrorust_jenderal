<script lang="ts">
	import BookOpenIcon from '@lucide/svelte/icons/book-open';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import MonitorCheckIcon from '@lucide/svelte/icons/monitor-check';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import ShieldIcon from '@lucide/svelte/icons/shield';
	import SunIcon from '@lucide/svelte/icons/sun';
	import { mode, toggleMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import logo from '#lib/assets/logo.png';
	import { api, type Me } from '#lib/api.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';

	let { me }: { me: Me } = $props();

	const sidebar = Sidebar.useSidebar();
	const groups = $derived([
		{
			label: 'Ujian',
			items: [
				{ href: '/dashboard', label: 'Dashboard', icon: MonitorCheckIcon },
				...(me.is_superadmin ? [{ href: '/admin', label: 'Superadmin', icon: ShieldIcon }] : [])
			]
		},
		{
			label: 'Bantuan',
			items: [
				{ href: '/tutorial', label: 'Tutorial', icon: BookOpenIcon },
				{ href: '/#download', label: 'Aplikasi siswa', icon: DownloadIcon }
			]
		}
	]);

	async function logout() {
		try {
			await api.logout();
			await goto('/login');
		} catch (e) {
			toast.error((e as Error).message);
		}
	}
</script>

{#snippet account()}
	<Avatar.Root class="size-8 rounded-lg after:rounded-lg">
		<Avatar.Image src={me.avatar_url} alt="" class="rounded-lg" referrerpolicy="no-referrer" />
		<Avatar.Fallback class="rounded-lg">{me.name.slice(0, 1).toUpperCase()}</Avatar.Fallback>
	</Avatar.Root>
	<div class="grid flex-1 text-left text-sm leading-tight">
		<span class="truncate font-medium">{me.name}</span>
		<span class="truncate text-xs text-muted-foreground">{me.email}</span>
	</div>
{/snippet}

<Sidebar.Root variant="inset" collapsible="icon">
	<Sidebar.Header>
		<Sidebar.Menu>
			<Sidebar.MenuItem>
				<Sidebar.MenuButton size="lg">
					{#snippet child({ props })}
						<a href="/dashboard" {...props}>
							<img src={logo} alt="" class="size-8" />
							<div class="grid flex-1 text-left text-sm leading-tight">
								<span class="truncate font-semibold">ExamBro Jenderal</span>
								<span class="truncate text-xs text-muted-foreground">Portal proktor</span>
							</div>
						</a>
					{/snippet}
				</Sidebar.MenuButton>
			</Sidebar.MenuItem>
		</Sidebar.Menu>
	</Sidebar.Header>
	<Sidebar.Content>
		{#each groups as g (g.label)}
			<Sidebar.Group>
				<Sidebar.GroupLabel>{g.label}</Sidebar.GroupLabel>
				<Sidebar.Menu>
					{#each g.items as item (item.href)}
						<Sidebar.MenuItem>
							<Sidebar.MenuButton isActive={page.url.pathname.startsWith(item.href)} tooltipContent={item.label}>
								{#snippet child({ props })}
									<a href={item.href} {...props} onclick={() => sidebar.setOpenMobile(false)}>
										<item.icon /><span>{item.label}</span>
									</a>
								{/snippet}
							</Sidebar.MenuButton>
						</Sidebar.MenuItem>
					{/each}
				</Sidebar.Menu>
			</Sidebar.Group>
		{/each}
	</Sidebar.Content>
	<Sidebar.Footer>
		<Sidebar.Menu>
			<Sidebar.MenuItem>
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Sidebar.MenuButton size="lg" {...props}>
								{@render account()}
								<ChevronsUpDownIcon class="ml-auto" />
							</Sidebar.MenuButton>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content side={sidebar.isMobile ? 'top' : 'right'} align="end" class="min-w-56">
						<div class="flex items-center gap-2 p-1.5">{@render account()}</div>
						<DropdownMenu.Separator />
						<DropdownMenu.Item onSelect={toggleMode}>
							{#if mode.current === 'dark'}<SunIcon />Tema terang{:else}<MoonIcon />Tema gelap{/if}
						</DropdownMenu.Item>
						<DropdownMenu.Item onSelect={logout}><LogOutIcon />Keluar</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</Sidebar.MenuItem>
		</Sidebar.Menu>
	</Sidebar.Footer>
</Sidebar.Root>
