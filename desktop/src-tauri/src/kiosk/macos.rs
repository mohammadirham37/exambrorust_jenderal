use objc2::MainThreadMarker;
use objc2_app_kit::{NSApplication, NSApplicationPresentationOptions as Opt, NSRunningApplication};
use tauri::AppHandle;

use super::Reporter;

fn set_options(app: &AppHandle, options: Opt) {
    let _ = app.run_on_main_thread(move || {
        if let Some(mtm) = MainThreadMarker::new() {
            NSApplication::sharedApplication(mtm).setPresentationOptions(options);
        }
    });
}

/// Mode kiosk resmi macOS: Dock dan menu bar hilang; Cmd+Tab, Mission Control,
/// Force Quit, serta logout tidak berfungsi selama aplikasi ini aktif.
pub fn lock(app: &AppHandle, _report: Reporter) {
    set_options(
        app,
        Opt::HideDock
            | Opt::HideMenuBar
            | Opt::DisableAppleMenu
            | Opt::DisableProcessSwitching
            | Opt::DisableForceQuit
            | Opt::DisableSessionTermination
            | Opt::DisableHideApplication,
    );
}

pub fn unlock(app: &AppHandle) {
    set_options(app, Opt::empty());
}

pub fn is_foreground() -> bool {
    NSRunningApplication::currentApplication().isActive()
}

pub fn overlays(_app: &AppHandle) -> Vec<String> {
    vec![]
}

pub fn is_remote_session() -> bool {
    false
}
