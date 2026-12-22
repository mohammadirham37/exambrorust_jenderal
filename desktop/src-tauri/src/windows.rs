//! Jendela ujian: bilah atas (halaman lokal) dan halaman ujian (internet).

use std::sync::Arc;

use tauri::{
    AppHandle, Manager, PhysicalPosition, PhysicalSize, Url, WebviewUrl, WebviewWindow, WebviewWindowBuilder,
    webview::{DownloadEvent, NewWindowResponse},
};

use crate::{exam::Exam, kiosk, policy};

pub const MAIN: &str = "main";
pub const BAR: &str = "bar";
pub const EXAM: &str = "exam";
const BAR_HEIGHT: f64 = 52.0;

pub fn open_exam(app: &AppHandle, exam: &Arc<Exam>) -> tauri::Result<()> {
    let main = app.get_webview_window(MAIN).ok_or(tauri::Error::WindowNotFound)?;
    let monitor = main.current_monitor()?.or(main.primary_monitor()?).ok_or(tauri::Error::WindowNotFound)?;
    let bar_px = (BAR_HEIGHT * monitor.scale_factor()).round() as u32;
    let (mut pos, mut size) = (*monitor.position(), *monitor.size());
    if !kiosk::is_enforced() {
        // Mode pengembangan: jendela kecil di tengah layar.
        size = PhysicalSize::new(size.width * 3 / 5, size.height * 3 / 5);
        pos = PhysicalPosition::new(pos.x + size.width as i32 / 3, pos.y + size.height as i32 / 3);
    }

    let bar = locked_window(app, BAR, WebviewUrl::App("bar.html".into())).build()?;
    place(&bar, pos, PhysicalSize::new(size.width, bar_px))?;

    let on_nav = exam.clone();
    let on_popup = exam.clone();
    let popup_app = app.clone();
    let page = locked_window(app, EXAM, WebviewUrl::External(exam.session.exam_url.clone()))
        .initialization_script_for_all_frames(include_str!("guard.js"))
        .initialization_script(watermark_script(&exam.session.room_name, &exam.session.participant_name))
        .incognito(true) // komputer lab dipakai bergantian; jangan simpan login siswa
        .on_navigation(move |url| check(&on_nav, url))
        .on_new_window(move |url, _| {
            // Tautan "tab baru" dibuka di jendela yang sama.
            if check(&on_popup, &url) && url.scheme().starts_with("http") {
                let app = popup_app.clone();
                let _ = popup_app.run_on_main_thread(move || {
                    if let Some(w) = app.get_webview_window(EXAM) {
                        let _ = w.navigate(url);
                    }
                });
            }
            NewWindowResponse::Deny
        })
        .on_download(|_, event| !matches!(event, DownloadEvent::Requested { .. }))
        .build()?;
    place(
        &page,
        PhysicalPosition::new(pos.x, pos.y + bar_px as i32),
        PhysicalSize::new(size.width, size.height - bar_px),
    )?;

    cover_displays(app, exam)?;
    main.hide()?;
    page.set_focus()
}

/// Menutup layar selain layar ujian. Dipanggil lagi selama ujian karena monitor
/// atau proyektor bisa dicolok belakangan.
pub fn cover_displays(app: &AppHandle, exam: &Exam) -> tauri::Result<()> {
    let Some(page) = app.get_webview_window(EXAM).filter(|_| kiosk::is_enforced()) else { return Ok(()) };
    let Some(main) = page.current_monitor()? else { return Ok(()) };
    for m in page.available_monitors()? {
        let (pos, size) = (*m.position(), *m.size());
        let label = format!("cover-{}-{}", pos.x, pos.y);
        if pos == *main.position() || app.get_webview_window(&label).is_some() {
            continue;
        }
        let cover = locked_window(app, &label, WebviewUrl::App("cover.html".into())).build()?;
        place(&cover, pos, size)?;
        exam.report("multiple_displays", "");
    }
    Ok(())
}

fn place(window: &WebviewWindow, position: PhysicalPosition<i32>, size: PhysicalSize<u32>) -> tauri::Result<()> {
    // Ukuran dulu: di macOS mengubah ukuran menggeser posisi jendela.
    window.set_size(size)?;
    window.set_position(position)?;
    window.show()
}

fn check(exam: &Exam, url: &Url) -> bool {
    let ok = policy::navigation_allowed(url, &exam.session.allowed_hosts);
    if !ok {
        exam.report("navigation_blocked", url.host_str().unwrap_or(url.scheme()));
    }
    ok
}

fn locked_window<'a>(
    app: &'a AppHandle,
    label: &str,
    url: WebviewUrl,
) -> WebviewWindowBuilder<'a, tauri::Wry, AppHandle> {
    let enforced = kiosk::is_enforced();
    WebviewWindowBuilder::new(app, label, url)
        .title("ExamBro Jenderal")
        .decorations(false)
        .resizable(false)
        .minimizable(false)
        .maximizable(false)
        .visible(false)
        .shadow(false)
        .always_on_top(enforced)
        .skip_taskbar(enforced)
        .content_protected(enforced)
        .devtools(false)
}

fn watermark_script(room: &str, name: &str) -> String {
    let text = serde_json::to_string(&format!("{room} · {name}")).unwrap_or_default();
    include_str!("watermark.js").replace("\"__TEXT__\"", &text)
}

pub fn focus_exam(app: &AppHandle) {
    if let Some(w) = app.get_webview_window(EXAM) {
        let _ = w.set_focus();
    }
}

pub fn close_exam(app: &AppHandle) {
    for (label, window) in app.webview_windows() {
        if label != MAIN {
            let _ = window.destroy();
        }
    }
    if let Some(main) = app.get_webview_window(MAIN) {
        let _ = main.show();
        let _ = main.set_focus();
    }
}
