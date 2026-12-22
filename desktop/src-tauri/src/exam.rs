//! Satu sesi ujian: antrean aktivitas, laporan berkala, dan pengawasan.

use std::{
    collections::HashMap,
    sync::{
        Arc, Mutex,
        atomic::{AtomicBool, Ordering},
    },
    thread,
    time::{Duration, Instant},
};

use serde::Serialize;
use sysinfo::{ProcessesToUpdate, System};
use tauri::{AppHandle, Emitter, Manager};
use tokio::sync::Notify;

use crate::{
    api::{Client, Error, Event, Session},
    kiosk, policy, windows,
};

const BATCH: usize = 100;
const QUEUE_LIMIT: usize = 2000;

/// Data yang ditampilkan bilah atas.
#[derive(Clone, Serialize)]
pub struct View {
    pub room: String,
    pub name: String,
    pub violations: u32,
    pub online: bool,
}

pub struct Exam {
    app: AppHandle,
    client: Client,
    pub session: Session,
    view: Mutex<View>,
    queue: Mutex<Vec<Event>>,
    recent: Mutex<HashMap<(String, String), Instant>>,
    wake: Notify,
    ended: AtomicBool,
}

impl Exam {
    pub fn new(app: AppHandle, client: Client, session: Session) -> Arc<Self> {
        let view = View {
            room: session.room_name.clone(),
            name: session.participant_name.clone(),
            violations: session.violation_count,
            online: true,
        };
        Arc::new(Self {
            app,
            client,
            session,
            view: Mutex::new(view),
            queue: Mutex::default(),
            recent: Mutex::default(),
            wake: Notify::new(),
            ended: AtomicBool::new(false),
        })
    }

    pub fn view(&self) -> View {
        self.view.lock().unwrap().clone()
    }

    pub fn ended(&self) -> bool {
        self.ended.load(Ordering::SeqCst)
    }

    /// Catat aktivitas dan kirim secepatnya. Kejadian identik dalam 3 detik
    /// digabung, misalnya tombol yang ditahan.
    pub fn report(&self, kind: &str, detail: &str) {
        if self.ended() {
            return;
        }
        let key = (kind.to_string(), detail.to_string());
        if let Some(last) = self.recent.lock().unwrap().insert(key, Instant::now())
            && last.elapsed() < Duration::from_secs(3)
        {
            return;
        }
        let mut queue = self.queue.lock().unwrap();
        if queue.len() < QUEUE_LIMIT {
            queue.push(Event {
                id: uuid::Uuid::new_v4(),
                kind: kind.into(),
                detail: detail.into(),
                at: Instant::now(),
            });
        }
        drop(queue);
        self.wake.notify_one();
    }

    fn update_view(&self, change: impl FnOnce(&mut View)) {
        let view = {
            let mut v = self.view.lock().unwrap();
            change(&mut v);
            v.clone()
        };
        let _ = self.app.emit_to(windows::BAR, "view", view);
    }

    /// Kirim satu gelombang laporan. Aktivitas baru dihapus dari antrean
    /// setelah server mengonfirmasi, jadi tidak hilang saat internet putus.
    async fn send(&self, finish: bool) -> Result<bool, Error> {
        let events: Vec<Event> = self.queue.lock().unwrap().iter().take(BATCH).cloned().collect();
        let res = self
            .client
            .sync(&self.session.session_token, kiosk::is_enforced(), finish, &events)
            .await?;
        self.queue.lock().unwrap().drain(..events.len());
        self.update_view(|v| {
            v.online = true;
            v.room = res.room_name;
            v.violations = res.violation_count;
        });
        Ok(res.finished)
    }

    pub async fn run_sync(self: Arc<Self>) {
        let interval = Duration::from_secs(self.session.sync_interval_seconds.clamp(5, 120));
        while !self.ended() {
            let mut wait = interval;
            match self.send(false).await {
                Ok(true) => return self.end("Ujian telah diakhiri oleh proktor."),
                Ok(false) if !self.queue.lock().unwrap().is_empty() => continue,
                Ok(false) => {}
                Err(Error::SessionInvalid) => {
                    return self.end("Sesi ini tidak berlaku lagi. Minta token baru ke proktor untuk masuk kembali.");
                }
                Err(Error::Message(_)) => {
                    self.update_view(|v| v.online = false);
                    wait = Duration::from_secs(5);
                    // Aktivitas baru tidak boleh memicu percobaan beruntun saat offline.
                    tokio::time::sleep(wait).await;
                    continue;
                }
            }
            let _ = tokio::time::timeout(wait, self.wake.notified()).await;
        }
    }

    pub async fn finish(&self) {
        // Siswa tetap boleh keluar meskipun internet putus; di dashboard
        // statusnya akan terlihat Offline, bukan Selesai.
        let sent = self.send(true).await.is_ok();
        self.end(if sent {
            "Ujian selesai. Perangkat sudah tidak terkunci."
        } else {
            "Ujian selesai, tetapi server tidak terhubung. Beri tahu proktor bahwa Anda sudah selesai."
        });
    }

    pub fn end(&self, message: &str) {
        if self.ended.swap(true, Ordering::SeqCst) {
            return;
        }
        self.wake.notify_one();
        self.app.state::<crate::AppState>().exam.lock().unwrap().take();
        kiosk::unlock(&self.app);
        windows::close_exam(&self.app);
        let _ = self.app.emit_to(windows::MAIN, "exam-ended", message);
    }

    /// Memeriksa fokus setiap 0,5 detik dan aplikasi terlarang setiap 3 detik.
    pub fn watch(self: Arc<Self>) {
        let started = Instant::now();
        let mut system = System::new().ok();
        let mut away = false;
        let mut running: Vec<&str> = vec![];
        let mut stubborn: Vec<&str> = vec![];
        let mut overlays: Vec<String> = vec![];
        if kiosk::is_remote_session() {
            self.report("remote_session", "");
        }
        for tick in 0u32.. {
            thread::sleep(Duration::from_millis(500));
            if self.ended() {
                return;
            }
            let foreground = kiosk::is_foreground();
            if !foreground {
                if !away {
                    self.report("app_left", "");
                }
                windows::focus_exam(&self.app);
            }
            away = !foreground;
            if tick % 6 != 0 {
                continue;
            }
            if let Err(e) = windows::cover_displays(&self.app, &self) {
                eprintln!("gagal menutup layar lain: {e}");
            }
            let above = kiosk::overlays(&self.app);
            for name in above.iter().filter(|n| !overlays.contains(n)) {
                self.report("overlay_window", name);
            }
            overlays = above;
            if let Some(system) = &mut system {
                let found = close_blocked_apps(system);
                // Aplikasi yang memang sudah terbuka sebelum ujian tidak dihitung
                // sebagai pelanggaran.
                if started.elapsed() > Duration::from_secs(15) {
                    for app in &found {
                        if !running.contains(app) {
                            self.report("blocked_app", app);
                        } else if !stubborn.contains(app) {
                            // Menyala lagi sendiri atau tidak bisa ditutup, mis. layanan AnyDesk.
                            self.report("lock_limited", &format!("{app} tetap berjalan"));
                            stubborn.push(app);
                        }
                    }
                }
                running = found;
            }
        }
    }
}

/// Menutup semua aplikasi terlarang dan mengembalikan namanya tanpa duplikat.
pub fn close_blocked_apps(system: &mut System) -> Vec<&'static str> {
    system.refresh_processes(ProcessesToUpdate::All, true);
    let mut found = vec![];
    for process in system.processes().values() {
        if let Some(label) = policy::blocked_app(&process.name().to_string_lossy()) {
            process.kill();
            if !found.contains(&label) {
                found.push(label);
            }
        }
    }
    found
}
