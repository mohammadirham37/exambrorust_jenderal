//! Pembaruan aplikasi dari rilis GitHub. Berkasnya diverifikasi dengan kunci publik
//! di tauri.conf.json sebelum dipasang.

use std::time::Duration;

use tauri::{AppHandle, Emitter, State};
use tauri_plugin_updater::{Update, UpdaterExt};

use crate::AppState;

const FAILED: &str = "Pembaruan gagal. Coba lagi, atau unduh versi terbaru dari exambro.jenderalcorp.com.";

async fn find(app: &AppHandle) -> tauri_plugin_updater::Result<Option<Update>> {
    app.updater_builder().timeout(Duration::from_secs(10)).build()?.check().await
}

/// Mengembalikan versi baru bila ada. Gagal memeriksa (mis. GitHub diblokir di lab)
/// tidak ditampilkan karena siswa tetap bisa ujian dengan versi yang terpasang.
#[tauri::command]
pub async fn check_update(app: AppHandle) -> Option<String> {
    find(&app)
        .await
        .inspect_err(|e| eprintln!("gagal memeriksa pembaruan: {e}"))
        .ok()
        .flatten()
        .map(|u| u.version)
}

#[tauri::command]
pub async fn install_update(app: AppHandle, state: State<'_, AppState>) -> Result<(), String> {
    let Ok(_guard) = state.logging_in.try_lock() else { return Ok(()) };
    if state.current().is_some() {
        return Ok(());
    }
    let failed = |e: tauri_plugin_updater::Error| {
        eprintln!("pembaruan gagal: {e}");
        FAILED.to_string()
    };
    let Some(update) = find(&app).await.map_err(failed)? else { return Ok(()) };
    let (mut done, mut shown) = (0u64, 0u64);
    update
        .download_and_install(
            |chunk, total| {
                done += chunk as u64;
                let percent = total.filter(|t| *t > 0).map_or(0, |t| done * 100 / t);
                if percent != shown {
                    shown = percent;
                    let _ = app.emit("update-progress", percent);
                }
            },
            || {},
        )
        .await
        .map_err(failed)?;
    app.restart() // di Windows installer yang membuka ulang aplikasi
}
