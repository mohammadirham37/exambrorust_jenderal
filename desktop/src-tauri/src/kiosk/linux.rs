use std::{
    cell::OnceCell,
    error::Error,
    sync::atomic::{AtomicBool, Ordering},
    thread,
    time::Duration,
};

use tauri::AppHandle;
use x11rb::{
    connection::Connection,
    protocol::{
        Event,
        xproto::{AtomEnum, ConnectionExt, GrabMode, ModMask},
    },
    rust_connection::RustConnection,
};

use super::Reporter;

static LOCKED: AtomicBool = AtomicBool::new(false);

const ALT: ModMask = ModMask::M1;
/// (keysym, modifier, nama)
const FORBIDDEN: &[(u32, ModMask, &str)] = &[
    (0xffeb, ModMask::ANY, "Tombol Super"),
    (0xffec, ModMask::ANY, "Tombol Super"),
    (0xff61, ModMask::ANY, "PrintScreen"),
    (0xff09, ALT, "Alt+Tab"),
    (0xffc1, ALT, "Alt+F4"),
    (0xffbf, ALT, "Alt+F2"),
    (0xff1b, ALT, "Alt+Esc"),
    (0x0020, ALT, "Alt+Spasi"),
];

/// X11 hanya mengizinkan satu program menangkap satu pintasan. Bila desktop
/// (GNOME, KDE) sudah memegangnya, penguncian tidak penuh dan itu dilaporkan;
/// perpindahan aplikasi tetap terdeteksi lewat `is_foreground`.
pub fn lock(_app: &AppHandle, report: Reporter) {
    LOCKED.store(true, Ordering::SeqCst);
    if std::env::var("XDG_SESSION_TYPE").is_ok_and(|s| s == "wayland") {
        report("lock_limited", "Sesi Wayland, gunakan sesi Xorg");
    }
    thread::spawn(move || {
        if grab_loop(&report).is_err() {
            report("lock_limited", "Tidak dapat terhubung ke X11");
        }
    });
}

pub fn unlock(_app: &AppHandle) {
    LOCKED.store(false, Ordering::SeqCst);
}

fn grab_loop(report: &Reporter) -> Result<(), Box<dyn Error>> {
    let (conn, screen) = x11rb::connect(None)?;
    let setup = conn.setup();
    let root = setup.roots[screen].root;
    let (min, max) = (setup.min_keycode, setup.max_keycode);
    let map = conn.get_keyboard_mapping(min, max - min + 1)?.reply()?;
    let per = map.keysyms_per_keycode as usize;

    let mut grabbed = vec![];
    let mut failed = vec![];
    for &(keysym, modifier, name) in FORBIDDEN {
        for (i, syms) in map.keysyms.chunks(per).enumerate() {
            if syms.first() != Some(&keysym) {
                continue;
            }
            let code = min + i as u8;
            // Caps Lock dan Num Lock ikut dihitung sebagai modifier.
            let variants = if modifier == ModMask::ANY {
                vec![modifier]
            } else {
                vec![modifier, modifier | ModMask::LOCK, modifier | ModMask::M2, modifier | ModMask::LOCK | ModMask::M2]
            };
            for m in variants {
                match conn.grab_key(true, root, m, code, GrabMode::ASYNC, GrabMode::ASYNC)?.check() {
                    Ok(()) => grabbed.push((code, name)),
                    Err(_) if !failed.contains(&name) => failed.push(name),
                    Err(_) => {}
                }
            }
        }
    }
    if !failed.is_empty() {
        report("lock_limited", &format!("Dipegang desktop: {}", failed.join(", ")));
    }
    while LOCKED.load(Ordering::SeqCst) {
        while let Some(event) = conn.poll_for_event()? {
            if let Event::KeyPress(key) = event
                && let Some((_, name)) = grabbed.iter().find(|(code, _)| *code == key.detail)
            {
                report("blocked_shortcut", name);
            }
        }
        thread::sleep(Duration::from_millis(50));
    }
    Ok(()) // menutup koneksi melepas semua tangkapan
}

thread_local! {
    static CONN: OnceCell<Option<(RustConnection, usize)>> = const { OnceCell::new() };
}

pub fn is_foreground() -> bool {
    CONN.with(|c| {
        let Some((conn, screen)) = c.get_or_init(|| x11rb::connect(None).ok()) else {
            return true; // tidak bisa memeriksa: jangan menuduh siswa
        };
        active_pid(conn, *screen).ok().flatten().is_none_or(|pid| pid == std::process::id())
    })
}

fn active_pid(conn: &RustConnection, screen: usize) -> Result<Option<u32>, Box<dyn Error>> {
    let root = conn.setup().roots[screen].root;
    let read = |window, name: &[u8], kind| -> Result<Option<u32>, Box<dyn Error>> {
        let atom = conn.intern_atom(false, name)?.reply()?.atom;
        let reply = conn.get_property(false, window, atom, kind, 0, 1)?.reply()?;
        Ok(reply.value32().and_then(|mut v| v.next()))
    };
    match read(root, b"_NET_ACTIVE_WINDOW", AtomEnum::WINDOW)? {
        Some(window) if window != 0 => read(window, b"_NET_WM_PID", AtomEnum::CARDINAL),
        _ => Ok(None),
    }
}

pub fn overlays(_app: &AppHandle) -> Vec<String> {
    vec![]
}

pub fn is_remote_session() -> bool {
    false
}
