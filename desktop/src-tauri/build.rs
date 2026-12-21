fn main() {
    // Mendaftarkan perintah di sini membuat semuanya tunduk pada capability,
    // sehingga halaman ujian dari internet tidak bisa memanggilnya.
    let commands = &["settings", "login", "exam_view", "reload_exam", "finish_exam"];
    tauri_build::try_build(
        tauri_build::Attributes::new()
            .app_manifest(tauri_build::AppManifest::new().commands(commands)),
    )
    .expect("gagal menjalankan tauri-build");
    println!("cargo:rerun-if-env-changed=EXAMBRO_SERVER");
}
