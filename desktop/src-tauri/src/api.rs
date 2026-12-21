//! Komunikasi dengan server ExamBro (folder `web`).

use std::time::{Duration, Instant};

use serde::{Deserialize, Serialize};
use url::Url;

pub struct Client {
    http: reqwest::Client,
    base: Url,
}

#[derive(Serialize)]
pub struct LoginRequest<'a> {
    pub proctor_email: &'a str,
    pub token: &'a str,
    pub name: &'a str,
    pub device_id: &'a str,
    pub device_name: &'a str,
    pub platform: &'a str,
    pub app_version: &'a str,
}

#[derive(Deserialize, Clone)]
pub struct Session {
    pub session_token: String,
    pub exam_url: Url,
    pub allowed_hosts: Vec<String>,
    pub room_name: String,
    pub participant_name: String,
    pub violation_count: u32,
    pub sync_interval_seconds: u64,
}

#[derive(Clone)]
pub struct Event {
    pub id: uuid::Uuid,
    pub kind: String,
    pub detail: String,
    pub at: Instant,
}

#[derive(Serialize)]
struct EventBody<'a> {
    id: String,
    #[serde(rename = "type")]
    kind: &'a str,
    detail: &'a str,
    age_ms: u64,
}

#[derive(Serialize)]
struct SyncBody<'a> {
    locked: bool,
    events: Vec<EventBody<'a>>,
}

#[derive(Deserialize)]
pub struct SyncResponse {
    pub finished: bool,
    pub room_name: String,
    pub violation_count: u32,
}

#[derive(Debug)]
pub enum Error {
    /// Server menolak sesi ini; mencoba lagi tidak ada gunanya.
    SessionInvalid,
    /// Pesan siap tampil untuk siswa.
    Message(String),
}

#[derive(Deserialize)]
struct ErrorBody {
    error: ErrorDetail,
}
#[derive(Deserialize)]
struct ErrorDetail {
    code: String,
    message: String,
}

pub fn parse_server(raw: &str) -> Result<Url, String> {
    let raw = raw.trim().trim_end_matches('/');
    let full = if raw.contains("://") { raw.to_string() } else { format!("https://{raw}") };
    match Url::parse(&full) {
        Ok(u) if matches!(u.scheme(), "http" | "https") && u.has_host() => Ok(u),
        _ => Err("Alamat server tidak valid".into()),
    }
}

impl Client {
    pub fn new(base: Url) -> Result<Self, String> {
        let http = reqwest::Client::builder()
            .timeout(Duration::from_secs(10))
            .build()
            .map_err(|e| e.to_string())?;
        Ok(Self { http, base })
    }

    async fn post<T: for<'de> Deserialize<'de>>(
        &self,
        path: &str,
        token: Option<&str>,
        body: &impl Serialize,
    ) -> Result<T, Error> {
        let url = self.base.join(path).map_err(|e| Error::Message(e.to_string()))?;
        let mut req = self.http.post(url).json(body);
        if let Some(t) = token {
            req = req.bearer_auth(t);
        }
        let res = req.send().await.map_err(|_| {
            Error::Message("Server tidak dapat dihubungi. Periksa koneksi internet.".into())
        })?;
        let status = res.status();
        if status.is_success() {
            return res
                .json()
                .await
                .map_err(|_| Error::Message("Jawaban server tidak dikenali. Periksa alamat server.".into()));
        }
        match res.json::<ErrorBody>().await {
            Ok(b) if b.error.code == "session_invalid" => Err(Error::SessionInvalid),
            Ok(b) => Err(Error::Message(b.error.message)),
            Err(_) => Err(Error::Message(format!("Server menjawab dengan status {status}"))),
        }
    }

    pub async fn login(&self, req: &LoginRequest<'_>) -> Result<Session, Error> {
        self.post("/api/client/login", None, req).await
    }

    pub async fn sync(&self, token: &str, locked: bool, finish: bool, events: &[Event]) -> Result<SyncResponse, Error> {
        let body = SyncBody {
            locked,
            events: events
                .iter()
                .map(|e| EventBody {
                    id: e.id.to_string(),
                    kind: &e.kind,
                    detail: &e.detail,
                    age_ms: e.at.elapsed().as_millis() as u64,
                })
                .collect(),
        };
        let path = if finish { "/api/client/finish" } else { "/api/client/sync" };
        self.post(path, Some(token), &body).await
    }
}
