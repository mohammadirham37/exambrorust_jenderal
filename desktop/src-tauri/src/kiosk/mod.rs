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

/// Apakah aplikasi ini (termasuk dialog pilih berkasnya) sedang di depan.
pub fn is_foreground() -> bool {
    platform::is_foreground()
}
