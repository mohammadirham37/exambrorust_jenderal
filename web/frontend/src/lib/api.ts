export type Proctor = {
	id: string;
	email: string;
	name: string;
	avatar_url: string;
	room_name: string;
};

export type Me = Proctor & { is_superadmin: boolean };

export type ProctorSummary = {
	id: string;
	email: string;
	name: string;
	room_name: string;
	created_at: string;
	exam_count: number;
	exam_open: boolean;
	student_count: number;
	online_count: number;
};

export type Exam = {
	id: string;
	url: string;
	extra_hosts: string[];
	token: string;
	token_expires_at: string;
	created_at: string;
	closed_at: string | null;
	participant_count: number;
};

export type Participant = {
	id: string;
	name: string;
	device_name: string;
	platform: string;
	app_version: string;
	locked: boolean;
	online: boolean;
	violation_count: number;
	joined_at: string;
	last_seen_at: string;
	finished_at: string | null;
};

export type Activity = {
	id: number;
	type: string;
	detail: string;
	is_violation: boolean;
	occurred_at: string;
};

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

// Selisih jam server dan jam laptop proktor, agar hitung mundur token akurat.
let clockSkew = 0;
export const serverNow = () => Date.now() + clockSkew;

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	let res: Response;
	try {
		res = await fetch(path, {
			method,
			headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
	} catch {
		throw new ApiError(0, 'Server tidak dapat dihubungi. Periksa koneksi Anda.');
	}
	const date = Date.parse(res.headers.get('Date') ?? '');
	if (date) clockSkew = date - Date.now();
	if (res.status === 204) return undefined as T;
	const data = await res.json().catch(() => null);
	if (!res.ok) throw new ApiError(res.status, data?.error?.message ?? 'Permintaan gagal');
	return data as T;
}

export const api = {
	config: () => request<{ google: boolean; dev_login: boolean }>('GET', '/api/config'),
	devLogin: (email: string) => request<void>('POST', '/auth/dev', { email }),
	logout: () => request<void>('POST', '/api/logout'),
	me: () => request<Me>('GET', '/api/me'),
	setRoom: (room_name: string) => request<Me>('PATCH', '/api/me', { room_name }),
	exams: () => request<Exam[]>('GET', '/api/exams'),
	exam: (id: string) =>
		request<{ exam: Exam; participants: Participant[] }>('GET', `/api/exams/${id}`),
	issueToken: (url: string, extra_hosts: string[]) =>
		request<Exam>('POST', '/api/exams', { url, extra_hosts }),
	closeExam: (id: string) => request<void>('POST', `/api/exams/${id}/close`),
	activities: (id: string) => request<Activity[]>('GET', `/api/participants/${id}/activities`),
	finishParticipant: (id: string) => request<void>('POST', `/api/participants/${id}/finish`),
	admin: {
		proctors: () => request<ProctorSummary[]>('GET', '/api/admin/proctors'),
		proctor: (id: string) =>
			request<{ proctor: Proctor; exams: Exam[] }>('GET', `/api/admin/proctors/${id}`),
		exam: (id: string) =>
			request<{ exam: Exam; participants: Participant[] }>('GET', `/api/admin/exams/${id}`),
		activities: (id: string) =>
			request<Activity[]>('GET', `/api/admin/participants/${id}/activities`)
	}
};
