//! Aturan yang tidak bergantung pada OS: situs yang boleh dibuka, aplikasi
//! terlarang, dan pengenalan mesin virtual.

use url::Url;

/// Cocok dengan domain yang diizinkan beserta subdomainnya.
pub fn navigation_allowed(url: &Url, allowed_hosts: &[String]) -> bool {
    match url.scheme() {
        "about" | "blob" | "data" => return true,
        "http" | "https" => {}
        _ => return false,
    }
    let Some(host) = url.host_str() else { return false };
    if allowed_hosts
        .iter()
        .any(|h| host == h || host.strip_suffix(h.as_str()).is_some_and(|rest| rest.ends_with('.')))
    {
        return true;
    }
    // Di macOS dan Linux, isi iframe ikut melewati pemeriksaan ini. Izinkan
    // captcha dan video tersemat, tetapi tidak situs induknya.
    let path = url.path();
    match host {
        "www.google.com" | "www.recaptcha.net" => path.starts_with("/recaptcha/"),
        "www.youtube.com" | "www.youtube-nocookie.com" => path.starts_with("/embed/"),
        _ => false,
    }
}

/// Nama proses (huruf kecil, tanpa .exe) dan nama yang tampil di dashboard.
/// `msedgewebview2` tidak boleh masuk daftar: itu mesin tampilan aplikasi ini.
const BLOCKED_APPS: &[(&str, &str)] = &[
    // Browser
    ("chrome", "Google Chrome"),
    ("google chrome", "Google Chrome"),
    ("chromium", "Chromium"),
    ("chromium-browse", "Chromium"),
    ("msedge", "Microsoft Edge"),
    ("microsoft edge", "Microsoft Edge"),
    ("firefox", "Firefox"),
    ("firefox-bin", "Firefox"),
    ("safari", "Safari"),
    ("opera", "Opera"),
    ("brave", "Brave"),
    ("brave browser", "Brave"),
    ("vivaldi", "Vivaldi"),
    ("vivaldi-bin", "Vivaldi"),
    ("arc", "Arc"),
    ("iexplore", "Internet Explorer"),
    ("librewolf", "LibreWolf"),
    ("waterfox", "Waterfox"),
    ("zen", "Zen Browser"),
    ("comet", "Comet"),
    ("duckduckgo", "DuckDuckGo"),
    ("maxthon", "Maxthon"),
    // Chat dan rapat
    ("whatsapp", "WhatsApp"),
    ("whatsapp.root", "WhatsApp"),
    ("telegram", "Telegram"),
    ("telegram-deskto", "Telegram"),
    ("telegram-desktop", "Telegram"),
    ("discord", "Discord"),
    ("slack", "Slack"),
    ("line", "LINE"),
    ("zoom", "Zoom"),
    ("zoom.us", "Zoom"),
    ("ms-teams", "Microsoft Teams"),
    ("msteams", "Microsoft Teams"),
    ("teams", "Microsoft Teams"),
    ("signal", "Signal"),
    ("signal-desktop", "Signal"),
    ("messenger", "Messenger"),
    ("skype", "Skype"),
    ("wechat", "WeChat"),
    // Asisten AI
    ("copilot", "Copilot"),
    ("m365copilot", "Copilot"),
    ("perplexity", "Perplexity"),
    ("gemini", "Gemini"),
    ("deepseek", "DeepSeek"),
    ("cluely", "Cluely"),
    ("lm studio", "LM Studio"),
    ("chatgpt", "ChatGPT"),
    ("claude", "Claude"),
    // Remote desktop
    ("anydesk", "AnyDesk"),
    ("teamviewer", "TeamViewer"),
    ("rustdesk", "RustDesk"),
    ("mstsc", "Remote Desktop"),
    ("ultraviewer_desktop", "UltraViewer"),
    ("parsecd", "Parsec"),
    ("quickassist", "Quick Assist"),
    ("remoting_host", "Chrome Remote Desktop"),
    ("scrcpy", "scrcpy"),
    // Perekam dan tangkapan layar
    ("obs", "OBS Studio"),
    ("obs64", "OBS Studio"),
    ("bdcam", "Bandicam"),
    ("sharex", "ShareX"),
    ("snippingtool", "Snipping Tool"),
    ("screensketch", "Snipping Tool"),
    ("quicktime player", "QuickTime Player"),
    ("lightshot", "Lightshot"),
    ("greenshot", "Greenshot"),
    ("flameshot", "Flameshot"),
    ("snipaste", "Snipaste"),
    ("gamebar", "Xbox Game Bar"),
    // Bisa mematikan aplikasi ini atau mengetik otomatis
    ("processhacker", "Process Hacker"),
    ("systeminformer", "System Informer"),
    ("procexp", "Process Explorer"),
    ("procexp64", "Process Explorer"),
    ("autohotkey", "AutoHotkey"),
    ("autohotkey64", "AutoHotkey"),
    ("autohotkeyu64", "AutoHotkey"),
    ("taskmgr", "Task Manager"),
    ("activity monitor", "Activity Monitor"),
];

pub fn blocked_app(process_name: &str) -> Option<&'static str> {
    let name = process_name.to_lowercase();
    let name = name.strip_suffix(".exe").unwrap_or(&name);
    BLOCKED_APPS.iter().find(|(p, _)| *p == name).map(|(_, label)| *label)
}

/// Menerima vendor dan nama produk dari firmware (SMBIOS / IORegistry).
pub fn virtual_machine(vendor: &str, product: &str) -> Option<&'static str> {
    let text = format!("{vendor} {product}").to_lowercase();
    if text.contains("microsoft") && text.contains("virtual machine") {
        return Some("Hyper-V");
    }
    [
        ("vmware", "VMware"),
        ("virtualbox", "VirtualBox"),
        ("innotek", "VirtualBox"),
        ("qemu", "QEMU"),
        ("kvm", "KVM"),
        ("parallels", "Parallels"),
        ("virtualmac", "macOS virtual"),
        ("xen", "Xen"),
        ("bochs", "Bochs"),
    ]
    .iter()
    .find(|(key, _)| text.contains(key))
    .map(|(_, label)| *label)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn allowed(url: &str) -> bool {
        navigation_allowed(&Url::parse(url).unwrap(), &["sekolah.sch.id".into(), "docs.google.com".into()])
    }

    #[test]
    fn navigation() {
        assert!(allowed("https://sekolah.sch.id/ujian"));
        assert!(allowed("https://cbt.sekolah.sch.id/"));
        assert!(allowed("https://docs.google.com/forms/d/e/x/viewform"));
        assert!(allowed("https://www.google.com/recaptcha/api2/anchor"));
        assert!(allowed("about:blank"));
        assert!(!allowed("https://www.google.com/search?q=jawaban"));
        assert!(!allowed("https://google.com/"));
        assert!(!allowed("https://palsusekolah.sch.id/"));
        assert!(!allowed("https://sekolah.sch.id.jahat.com/"));
        assert!(!allowed("https://www.youtube.com/watch?v=1"));
        assert!(!allowed("file:///etc/passwd"));
    }

    #[test]
    fn blocked_apps() {
        assert_eq!(blocked_app("chrome.exe"), Some("Google Chrome"));
        assert_eq!(blocked_app("Telegram"), Some("Telegram"));
        assert_eq!(blocked_app("msedgewebview2.exe"), None);
        assert_eq!(blocked_app("exambro-desktop"), None);
        assert_eq!(blocked_app("explorer.exe"), None);
    }

    #[test]
    fn virtual_machines() {
        assert_eq!(virtual_machine("innotek GmbH", "VirtualBox"), Some("VirtualBox"));
        assert_eq!(virtual_machine("Microsoft Corporation", "Virtual Machine"), Some("Hyper-V"));
        assert_eq!(virtual_machine("Microsoft Corporation", "Surface Pro"), None);
        assert_eq!(virtual_machine("Apple Inc.", "Mac14,2"), None);
    }
}
