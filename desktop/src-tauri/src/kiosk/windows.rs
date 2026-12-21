use std::{
    ptr::null_mut,
    sync::{
        RwLock,
        atomic::{AtomicU32, Ordering},
        mpsc,
    },
    thread,
};

use tauri::AppHandle;
use windows_sys::Win32::{
    Foundation::{CloseHandle, LPARAM, LRESULT, WPARAM},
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
            CallNextHookEx, GetForegroundWindow, GetMessageW, GetWindowThreadProcessId, HC_ACTION, KBDLLHOOKSTRUCT,
            LLKHF_ALTDOWN, MSG, PostThreadMessageW, SetWindowsHookExW, UnhookWindowsHookEx, WH_KEYBOARD_LL, WM_KEYDOWN,
            WM_QUIT, WM_SYSKEYDOWN,
        },
    },
};

use super::Reporter;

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
        let process = OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, 0, pid);
        if process.is_null() {
            return false;
        }
        let mut buf = [0u16; 1024];
        let mut len = buf.len() as u32;
        let ok = QueryFullProcessImageNameW(process, 0, buf.as_mut_ptr(), &mut len);
        CloseHandle(process);
        ok != 0
            && String::from_utf16_lossy(&buf[..len as usize])
                .to_lowercase()
                .ends_with("\\msedgewebview2.exe")
    }
}
