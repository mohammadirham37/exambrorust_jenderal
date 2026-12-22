use std::{
    ptr::null_mut,
    sync::{
        RwLock,
        atomic::{AtomicU32, Ordering},
        mpsc,
    },
    thread,
};

use tauri::{AppHandle, Manager};
use windows_sys::Win32::{
    Foundation::{CloseHandle, HWND, LPARAM, LRESULT, RECT, WPARAM},
    Graphics::Dwm::{DWMWA_CLOAKED, DwmGetWindowAttribute},
    System::{
        LibraryLoader::GetModuleHandleW,
        Threading::{
            GetCurrentProcessId, GetCurrentThreadId, OpenProcess, PROCESS_QUERY_LIMITED_INFORMATION,
            QueryFullProcessImageNameW,
        },
    },
    UI::{
        Input::KeyboardAndMouse::{
            GetAsyncKeyState, VK_APPS, VK_CONTROL, VK_ESCAPE, VK_F4, VK_LWIN, VK_RWIN, VK_SNAPSHOT, VK_SPACE, VK_TAB,
        },
        WindowsAndMessaging::{
            CallNextHookEx, EnumWindows, GetForegroundWindow, GetMessageW, GetSystemMetrics, GetWindowRect,
            GetWindowThreadProcessId, HC_ACTION, HWND_TOPMOST, IsWindowVisible, KBDLLHOOKSTRUCT, LLKHF_ALTDOWN, MSG,
            PostThreadMessageW, SM_REMOTESESSION, SWP_ASYNCWINDOWPOS, SWP_NOACTIVATE, SWP_NOMOVE, SWP_NOSIZE,
            SetWindowPos, SetWindowsHookExW, UnhookWindowsHookEx, WH_KEYBOARD_LL, WM_KEYDOWN, WM_QUIT, WM_SYSKEYDOWN,
        },
    },
};
use windows_sys::core::BOOL;

use super::Reporter;

const WEBVIEW: &str = "msedgewebview2";

static REPORT: RwLock<Option<Reporter>> = RwLock::new(None);
static HOOK_THREAD: AtomicU32 = AtomicU32::new(0);

/// Memasang keyboard hook di thread tersendiri karena hook butuh message loop.
/// Ctrl+Alt+Del ditangani kernel dan tidak bisa diblokir aplikasi mana pun.
pub fn lock(_app: &AppHandle, report: Reporter) {
    *REPORT.write().unwrap() = Some(report.clone());
    let (ready, wait) = mpsc::channel();
    thread::spawn(move || unsafe {
        let hook = SetWindowsHookExW(WH_KEYBOARD_LL, Some(on_key), GetModuleHandleW(std::ptr::null()), 0);
        HOOK_THREAD.store(GetCurrentThreadId(), Ordering::SeqCst);
        let mut msg: MSG = std::mem::zeroed();
        let _ = ready.send(!hook.is_null());
        if hook.is_null() {
            return;
        }
        while GetMessageW(&mut msg, null_mut(), 0, 0) > 0 {}
        UnhookWindowsHookEx(hook);
    });
    if !wait.recv().unwrap_or(false) {
        report("lock_limited", "Keyboard hook gagal dipasang");
    }
}

pub fn unlock(_app: &AppHandle) {
    let thread = HOOK_THREAD.swap(0, Ordering::SeqCst);
    if thread != 0 {
        unsafe { PostThreadMessageW(thread, WM_QUIT, 0, 0) };
    }
    *REPORT.write().unwrap() = None;
}

fn forbidden(vk: u16, alt: bool, ctrl: bool) -> Option<&'static str> {
    match vk {
        VK_LWIN | VK_RWIN => Some("Tombol Windows"),
        VK_SNAPSHOT => Some("PrintScreen"),
        VK_APPS => Some("Tombol Menu"),
        VK_TAB if alt => Some("Alt+Tab"),
        VK_F4 if alt => Some("Alt+F4"),
        VK_SPACE if alt => Some("Alt+Spasi"),
        VK_ESCAPE if alt => Some("Alt+Esc"),
        VK_ESCAPE if ctrl => Some("Ctrl+Esc"), // termasuk Ctrl+Shift+Esc
        _ => None,
    }
}

unsafe extern "system" fn on_key(code: i32, wparam: WPARAM, lparam: LPARAM) -> LRESULT {
    unsafe {
        if code == HC_ACTION as i32 {
            let key = &*(lparam as *const KBDLLHOOKSTRUCT);
            let alt = key.flags & LLKHF_ALTDOWN != 0;
            let ctrl = GetAsyncKeyState(VK_CONTROL as i32) < 0;
            if let Some(name) = forbidden(key.vkCode as u16, alt, ctrl) {
                if matches!(wparam as u32, WM_KEYDOWN | WM_SYSKEYDOWN)
                    && let Ok(guard) = REPORT.try_read()
                    && let Some(report) = guard.as_ref()
                {
                    report("blocked_shortcut", name);
                }
                return 1;
            }
        }
        CallNextHookEx(null_mut(), code, wparam, lparam)
    }
}

pub fn is_foreground() -> bool {
    unsafe {
        let window = GetForegroundWindow();
        if window.is_null() {
            return true; // sedang beralih jendela, atau layar aman Windows
        }
        let mut pid = 0;
        GetWindowThreadProcessId(window, &mut pid);
        if pid == GetCurrentProcessId() {
            return true;
        }
        // Dialog "pilih berkas" milik halaman ujian dibuka oleh proses WebView2.
        process_name(pid).is_some_and(|name| name == WEBVIEW)
    }
}

/// Nama berkas proses, huruf kecil tanpa .exe.
fn process_name(pid: u32) -> Option<String> {
    unsafe {
        let process = OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, 0, pid);
        if process.is_null() {
            return None;
        }
        let mut buf = [0u16; 1024];
        let mut len = buf.len() as u32;
        let ok = QueryFullProcessImageNameW(process, 0, buf.as_mut_ptr(), &mut len);
        CloseHandle(process);
        let path = String::from_utf16_lossy(&buf[..len as usize]).to_lowercase();
        let file = path.rsplit('\\').next()?;
        (ok != 0).then(|| file.trim_end_matches(".exe").to_string())
    }
}

/// Jendela bawaan Windows dan driver grafis yang wajar berada di atas layar penuh.
const SYSTEM_WINDOWS: &[&str] = &[
    WEBVIEW,
    "explorer",
    "dwm",
    "ctfmon",
    "textinputhost",
    "tabtip",
    "shellexperiencehost",
    "shellhost",
    "startmenuexperiencehost",
    "searchhost",
    "searchapp",
    "lockapp",
    "consent",
    "nvidia overlay",
    "nvidia share",
    "radeonsoftware",
    "amdrsserv",
];

struct Scan {
    exam: HWND,
    reached: bool,
    found: Vec<String>,
}

pub fn overlays(app: &AppHandle) -> Vec<String> {
    let Some(exam) = app.get_webview_window(crate::windows::EXAM).and_then(|w| w.hwnd().ok()) else {
        return vec![];
    };
    let mut scan = Scan { exam: exam.0, reached: false, found: vec![] };
    unsafe {
        EnumWindows(Some(above_exam), &raw mut scan as LPARAM);
        if !scan.reached || scan.found.is_empty() {
            return vec![];
        }
        let flags = SWP_NOMOVE | SWP_NOSIZE | SWP_NOACTIVATE | SWP_ASYNCWINDOWPOS;
        SetWindowPos(scan.exam, HWND_TOPMOST, 0, 0, 0, 0, flags);
    }
    scan.found
}

/// EnumWindows berjalan dari jendela teratas, jadi berhenti begitu bertemu jendela ujian.
unsafe extern "system" fn above_exam(window: HWND, data: LPARAM) -> BOOL {
    unsafe {
        let scan = &mut *(data as *mut Scan);
        if window == scan.exam {
            scan.reached = true;
            return 0;
        }
        let mut pid = 0;
        GetWindowThreadProcessId(window, &mut pid);
        if pid == GetCurrentProcessId() || IsWindowVisible(window) == 0 {
            return 1;
        }
        // Aplikasi Store yang tertutup tetap punya jendela "terlihat" yang disembunyikan DWM.
        let mut cloaked = 0u32;
        DwmGetWindowAttribute(window, DWMWA_CLOAKED as u32, (&raw mut cloaked).cast(), size_of::<u32>() as u32);
        let mut rect: RECT = std::mem::zeroed();
        GetWindowRect(window, &mut rect);
        if cloaked != 0 || rect.right - rect.left < 80 || rect.bottom - rect.top < 40 {
            return 1;
        }
        if let Some(name) = process_name(pid)
            && !SYSTEM_WINDOWS.contains(&name.as_str())
            && !scan.found.contains(&name)
        {
            scan.found.push(name);
        }
        1
    }
}

pub fn is_remote_session() -> bool {
    unsafe { GetSystemMetrics(SM_REMOTESESSION) != 0 }
}
