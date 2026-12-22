import type { Me } from '#lib/api.js';

// Akun yang sedang login, dimuat oleh layout (app).
export const session = $state<{ me?: Me }>({});
