const activityLabels: Record<string, string> = {
	joined: 'Masuk ujian',
	rejoined: 'Masuk ulang di tengah ujian',
	finished: 'Menekan Selesai Ujian',
	app_left: 'Keluar dari aplikasi',
	screen_unpinned: 'Melepas kunci layar',
	split_screen: 'Membuka layar terpisah',
	floating_window: 'Membuka jendela melayang',
	overlay_window: 'Jendela lain di atas soal',
	remote_session: 'Komputer dikendalikan jarak jauh',
	duplicate_name: 'Nama sama dipakai di perangkat lain',
	file_picker: 'Membuka pemilih berkas',
	blocked_app: 'Membuka aplikasi terlarang',
	blocked_shortcut: 'Menekan pintasan terlarang',
	virtual_machine: 'Berjalan di mesin virtual atau emulator',
	navigation_blocked: 'Mencoba membuka situs lain',
	multiple_displays: 'Memakai lebih dari satu layar',
	lock_limited: 'Penguncian perangkat tidak penuh'
};

const platformLabels: Record<string, string> = {
	windows: 'Windows',
	macos: 'macOS',
	linux: 'Linux',
	android: 'Android'
};

export const activityLabel = (type: string) => activityLabels[type] ?? type;
export const platformLabel = (p: string) => platformLabels[p] ?? p;

const clock = new Intl.DateTimeFormat('id-ID', {
	hour: '2-digit',
	minute: '2-digit',
	second: '2-digit'
});
const day = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
export const time = (iso: string) => clock.format(new Date(iso));
export const dateTime = (iso: string) => day.format(new Date(iso));
