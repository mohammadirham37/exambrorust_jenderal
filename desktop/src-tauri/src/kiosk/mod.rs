//! Penguncian perangkat. Setiap OS menyediakan `lock`, `unlock`, `is_foreground`.

use std::sync::Arc;

use tauri::AppHandle;

#[cfg(target_os = "linux")]
#[path = "linux.rs"]
mod platform;
#[cfg(target_os = "macos")]
#[path = "macos.rs"]
mod platform;
#[cfg(windows)]
#[path = "windows.rs"]
mod platform;

/// Menerima jenis aktivitas dan rinciannya.
pub type Reporter = Arc<dyn Fn(&str, &str) + Send + Sync>;

/// Build debug dengan `EXAMBRO_NO_LOCK=1` berjalan tanpa mengunci atau menutup
/// aplikasi apa pun. Build rilis selalu mengunci.
pub fn is_enforced() -> bool {
    !(cfg!(debug_assertions) && std::env::var_os("EXAMBRO_NO_LOCK").is_some())
}

pub fn lock(app: &AppHandle, report: Reporter) {
    if is_enforced() {
        platform::lock(app, report);
    }
}

pub fn unlock(app: &AppHandle) {
    if is_enforced() {
        platform::unlock(app);
    }
}

/// Jendela aplikasi lain yang tampil di atas soal (mis. asisten AI melayang), sekaligus
/// menaikkan kembali jendela ujian. Baru tersedia di Windows.
pub fn overlays(app: &AppHandle) -> Vec<String> {
    platform::overlays(app)
}

/// Komputer sedang dikendalikan lewat Remote Desktop. Baru tersedia di Windows.
pub fn is_remote_session() -> bool {
    platform::is_remote_session()
}

/// Apakah aplikasi ini (termasuk dialog pilih berkasnya) sedang di depan.
pub fn is_foreground() -> bool {
    platform::is_foreground()
}
