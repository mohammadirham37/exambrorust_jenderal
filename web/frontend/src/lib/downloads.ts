// Isi `url` setelah installer dirilis. Selama null, halaman menampilkan "Segera hadir".
export const downloads: { name: string; note: string; url: string | null }[] = [
	{ name: 'Windows', note: 'Windows 10/11, 64-bit', url: null },
	{ name: 'macOS', note: 'macOS 11 ke atas', url: null },
	{ name: 'Linux', note: 'deb, rpm, AppImage', url: null },
	{ name: 'Android', note: 'Android 8 ke atas', url: null }
];
