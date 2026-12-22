#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod api;
mod exam;
mod kiosk;
mod policy;
mod update;
mod windows;

use std::{
    fs,
    path::PathBuf,
    sync::{Arc, Mutex},
    thread,
};

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, RunEvent, State, WindowEvent};

use exam::{Exam, View};

/// Alamat server tertanam di aplikasi; siswa tidak bisa mengubahnya.
/// Bisa diganti saat build: EXAMBRO_SERVER=https://... npm run build
const SERVER: &str = match option_env!("EXAMBRO_SERVER") {
    Some(url) => url,
    None if cfg!(debug_assertions) => "http://localhost:8080",
    None => "https://exambro.jenderalcorp.com",
};

#[derive(Clone, Serialize, Deserialize)]
struct Settings {
    device_id: String,
    #[serde(default)]
    proctor_email: String,
}

pub struct AppState {
    pub exam: Mutex<Option<Arc<Exam>>>,
    settings: Mutex<Settings>,
    /// Mencegah klik ganda pada tombol masuk, dan ditahan selama pembaruan agar ujian tidak terputus.
    logging_in: tokio::sync::Mutex<()>,
}

impl AppState {
    fn current(&self) -> Option<Arc<Exam>> {
        self.exam.lock().unwrap().clone()
    }
}

fn settings_path(app: &AppHandle) -> Option<PathBuf> {
    app.path().app_config_dir().ok().map(|d| d.join("settings.json"))
}

fn load_settings(app: &AppHandle) -> Settings {
    let saved = settings_path(app)
        .and_then(|p| fs::read_to_string(p).ok())
        .and_then(|s| serde_json::from_str(&s).ok());
    saved.unwrap_or_else(|| {
        let s = Settings {
            device_id: uuid::Uuid::new_v4().to_string(),
            proctor_email: String::new(),
        };
        save_settings(app, &s);
        s
    })
}

fn save_settings(app: &AppHandle, settings: &Settings) {
    let Some(path) = settings_path(app) else { return };
    let result = path
        .parent()
        .map_or(Ok(()), fs::create_dir_all)
        .and_then(|()| fs::write(&path, serde_json::to_vec_pretty(settings).unwrap_or_default()));
    if let Err(e) = result {
        eprintln!("gagal menyimpan pengaturan: {e}");
    }
}

#[tauri::command]
fn settings(state: State<AppState>) -> Settings {
    state.settings.lock().unwrap().clone()
}

#[tauri::command]
async fn login(
    app: AppHandle,
    state: State<'_, AppState>,
    email: String,
    token: String,
    name: String,
) -> Result<(), String> {
    let Ok(_guard) = state.logging_in.try_lock() else { return Ok(()) };
    if state.current().is_some() {
        return Ok(());
    }
    let device_id = {
        let mut s = state.settings.lock().unwrap();
        s.proctor_email = email.trim().to_string();
        save_settings(&app, &s);
        s.device_id.clone()
    };
    let client = api::Client::new(SERVER)?;
    let session = client
        .login(&api::LoginRequest {
            proctor_email: &email,
            token: &token,
            name: &name,
            device_id: &device_id,
            device_name: &sysinfo::System::host_name().unwrap_or_default(),
            platform: std::env::consts::OS,
            app_version: env!("CARGO_PKG_VERSION"),
        })
        .await
        .map_err(|e| match e {
            api::Error::Message(m) => m,
            api::Error::SessionInvalid => "Sesi tidak valid".into(),
        })?;

    if kiosk::is_enforced()
        && let Ok(mut system) = sysinfo::System::new()
    {
        exam::close_blocked_apps(&mut system);
    }
    let exam = Exam::new(app.clone(), client, session);
    *state.exam.lock().unwrap() = Some(exam.clone());
    let reporter = exam.clone();
    kiosk::lock(&app, Arc::new(move |kind, detail| reporter.report(kind, detail)));
    if let Err(e) = windows::open_exam(&app, &exam) {
        exam.end("Halaman ujian gagal dibuka.");
        return Err(format!("Halaman ujian gagal dibuka: {e}"));
    }

    let vendor = sysinfo::Product::vendor_name().unwrap_or_default();
    let product = sysinfo::Product::name().unwrap_or_default();
    if let Some(vm) = policy::virtual_machine(&vendor, &product) {
        exam.report("virtual_machine", vm);
    }
    tauri::async_runtime::spawn(exam.clone().run_sync());
    if kiosk::is_enforced() {
        thread::spawn(move || exam.watch());
    }
    Ok(())
}

#[tauri::command]
fn exam_view(state: State<AppState>) -> Option<View> {
    state.current().map(|e| e.view())
}

#[tauri::command]
async fn reload_exam(app: AppHandle, state: State<'_, AppState>) -> Result<(), String> {
    let (Some(window), Some(exam)) = (app.get_webview_window(windows::EXAM), state.current()) else {
        return Ok(());
    };
    // Halaman galat (mis. internet putus) tidak punya URL yang bisa dimuat ulang.
    match window.url() {
        Ok(url) if url.scheme().starts_with("http") => window.reload(),
        _ => window.navigate(exam.session.exam_url.clone()),
    }
    .map_err(|e| e.to_string())
}

#[tauri::command]
async fn finish_exam(state: State<'_, AppState>) -> Result<(), String> {
    if let Some(exam) = state.current() {
        exam.finish().await;
    }
    Ok(())
}

fn main() {
    // Wayland tidak mengizinkan aplikasi mengatur posisi jendelanya sendiri.
    #[cfg(target_os = "linux")]
    unsafe {
        std::env::set_var("GDK_BACKEND", "x11")
    };

    tauri::Builder::default()
        .enable_macos_default_menu(false) // menu bawaan berisi Cmd+Q
        .plugin(tauri_plugin_updater::Builder::new().build())
        .setup(|app| {
            let settings = load_settings(app.handle());
            app.manage(AppState {
                exam: Mutex::default(),
                settings: Mutex::new(settings),
                logging_in: tokio::sync::Mutex::default(),
            });
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            settings,
            login,
            update::check_update,
            update::install_update,
            exam_view,
            reload_exam,
            finish_exam
        ])
        .on_window_event(|window, event| {
            if let WindowEvent::CloseRequested { api, .. } = event
                && window.state::<AppState>().current().is_some()
            {
                api.prevent_close();
            }
        })
        .build(tauri::generate_context!())
        .expect("aplikasi gagal dijalankan")
        .run(|app, event| {
            if let RunEvent::ExitRequested { api, .. } = event
                && app.state::<AppState>().current().is_some()
            {
                api.prevent_exit();
            }
        });
}
