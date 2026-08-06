mod commands;
mod error;
mod models;
mod platform;
mod process;
mod store;
mod tray;

use std::sync::{
    Arc,
    atomic::{AtomicBool, Ordering},
};

use process::ProcessManager;
use store::{AppStore, RuntimeStore, TeminoPaths};
use tauri::{Manager, WindowEvent};

pub struct AppState {
    pub apps: Arc<AppStore>,
    pub processes: Arc<ProcessManager>,
    pub quitting: AtomicBool,
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_autostart::init(
            tauri_plugin_autostart::MacosLauncher::LaunchAgent,
            Some(vec!["--hidden"]),
        ))
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_window_state::Builder::default().build())
        .setup(|app| {
            let paths = TeminoPaths::discover()?;
            let apps = AppStore::load(paths.apps)?;
            let runtime = RuntimeStore::load(paths.runtime)?;
            let processes = ProcessManager::new(paths.logs, runtime);
            let current_apps = tauri::async_runtime::block_on(apps.list());
            tauri::async_runtime::block_on(processes.recover_external(&current_apps));

            app.manage(AppState {
                apps: apps.clone(),
                processes: processes.clone(),
                quitting: AtomicBool::new(false),
            });
            tray::install(app.handle())?;
            if std::env::args_os().any(|argument| argument.to_string_lossy() == "--hidden") {
                if let Some(window) = app.get_webview_window("main") {
                    window.hide()?;
                }
            }
            Ok(())
        })
        .on_window_event(|window, event| {
            if let WindowEvent::CloseRequested { api, .. } = event {
                let state = window.state::<AppState>();
                if !state.quitting.load(Ordering::Acquire) {
                    api.prevent_close();
                    let _ = window.hide();
                }
            }
        })
        .invoke_handler(tauri::generate_handler![
            commands::list_apps,
            commands::save_app,
            commands::delete_app,
            commands::start_app,
            commands::stop_app,
            commands::stop_all_apps,
            commands::get_process_states,
            commands::get_process_logs,
            commands::clear_process_logs,
            commands::set_app_logging,
            commands::kill_port,
            commands::open_app_folder,
            commands::open_app_url,
            commands::subscribe_process_events,
        ])
        .run(tauri::generate_context!())
        .expect("failed to run Temino");
}
