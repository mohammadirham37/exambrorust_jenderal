// Selalu menunjuk rilis GitHub terbaru; nama berkas di setiap rilis harus sama.
const base = 'https://github.com/mohammadirham37/exambrorust_jenderal/releases/latest/download/';

export type Download = { name: string; note: string; files: { label: string; url: string }[] };

export const downloads: Download[] = [
	{ name: 'Windows', note: 'Windows 10/11, 64-bit', files: [{ label: 'Download', url: base + 'ExamBro-Windows.exe' }] },
	{ name: 'macOS', note: 'macOS 11 ke atas', files: [{ label: 'Download', url: base + 'ExamBro-macOS.dmg' }] },
	{
		name: 'Linux',
		note: 'Ubuntu/Debian pakai deb, Fedora pakai rpm',
		files: [
			{ label: 'deb', url: base + 'ExamBro-Linux.deb' },
			{ label: 'rpm', url: base + 'ExamBro-Linux.rpm' },
			{ label: 'AppImage', url: base + 'ExamBro-Linux.AppImage' }
		]
	},
	{ name: 'Android', note: 'Android 8 ke atas', files: [{ label: 'Download', url: base + 'ExamBro-Android.apk' }] }
];
