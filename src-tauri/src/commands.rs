use std::path::Path;

use tauri::{AppHandle, State, ipc::Channel};
use tauri_plugin_opener::OpenerExt;

use crate::{
    AppState,
    error::{Result, TeminoError},
    models::{AppConfig, KillPortResult, LogEntry, ProcessEvent, ProcessState},
    platform,
};

#[tauri::command]
pub async fn list_apps(state: State<'_, AppState>) -> Result<Vec<AppConfig>> {
    Ok(state.apps.list().await)
}

#[tauri::command]
pub async fn save_app(state: State<'_, AppState>, app: AppConfig) -> Result<AppConfig> {
    state.apps.save(app).await
}

#[tauri::command]
pub async fn delete_app(state: State<'_, AppState>, id: String) -> Result<()> {
    if state
        .processes
        .states_for(&state.apps.list().await)
        .await
        .into_iter()
        .find(|process| process.id == id)
        .is_some_and(|process| {
            matches!(
                process.status,
                crate::models::ProcessStatus::Running
                    | crate::models::ProcessStatus::Starting
                    | crate::models::ProcessStatus::Stopping
            )
        })
    {
        let _ = state.processes.stop(&id).await;
    }
    state.apps.delete(&id).await
}

#[tauri::command]
pub async fn start_app(state: State<'_, AppState>, id: String) -> Result<ProcessState> {
    let app = state
        .apps
        .get(&id)
        .await
        .ok_or_else(|| TeminoError::NotFound(format!("App {id} does not exist")))?;
    state.processes.start(app).await
}

#[tauri::command]
pub async fn stop_app(state: State<'_, AppState>, id: String) -> Result<()> {
    state.processes.stop(&id).await
}

#[tauri::command]
pub async fn stop_all_apps(state: State<'_, AppState>) -> Result<()> {
    state.processes.stop_all().await;
    Ok(())
}

#[tauri::command]
pub async fn get_process_states(state: State<'_, AppState>) -> Result<Vec<ProcessState>> {
    Ok(state.processes.states_for(&state.apps.list().await).await)
}

#[tauri::command]
pub async fn get_process_logs(state: State<'_, AppState>, id: String) -> Result<Vec<LogEntry>> {
    Ok(state.processes.logs_for(&id).await)
}

#[tauri::command]
pub async fn clear_process_logs(state: State<'_, AppState>, id: String) -> Result<ProcessState> {
    state.processes.clear_logs(&id).await
}

#[tauri::command]
pub async fn set_app_logging(
    state: State<'_, AppState>,
    id: String,
    enabled: bool,
) -> Result<AppConfig> {
    let app = state.apps.set_logging(&id, enabled).await?;
    state.processes.set_logging(&id, enabled).await;
    Ok(app)
}

#[tauri::command]
pub async fn kill_port(state: State<'_, AppState>, port: String) -> Result<KillPortResult> {
    let port_number = port
        .parse::<u16>()
        .map_err(|_| TeminoError::Validation("Port must be an integer from 1 to 65535".into()))?;
    let result = platform::kill_port(port_number).await?;
    if result.success {
        for app in state
            .apps
            .list()
            .await
            .into_iter()
            .filter(|app| app.port == port)
        {
            state.processes.clear_external(&app.id).await;
        }
    }
    Ok(result)
}

#[tauri::command]
pub async fn open_app_folder<R: tauri::Runtime>(
    app_handle: AppHandle<R>,
    state: State<'_, AppState>,
    id: String,
) -> Result<()> {
    let app = state
        .apps
        .get(&id)
        .await
        .ok_or_else(|| TeminoError::NotFound(format!("App {id} does not exist")))?;
    let working_dir = app.working_dir.trim();
    if working_dir.is_empty() {
        return Err(TeminoError::Validation("Working directory is empty".into()));
    }
    let path = Path::new(working_dir);
    if !path.exists() {
        return Err(TeminoError::NotFound(format!(
            "Working directory does not exist: {working_dir}"
        )));
    }
    if !path.is_dir() {
        return Err(TeminoError::Validation(format!(
            "Working directory is not a directory: {working_dir}"
        )));
    }
    app_handle
        .opener()
        .open_path(working_dir, None::<&str>)
        .map_err(|error| {
            TeminoError::Platform(format!("Failed to open working directory: {error}"))
        })
}

#[tauri::command]
pub async fn open_app_url<R: tauri::Runtime>(
    app_handle: AppHandle<R>,
    state: State<'_, AppState>,
    id: String,
) -> Result<()> {
    let app = state
        .apps
        .get(&id)
        .await
        .ok_or_else(|| TeminoError::NotFound(format!("App {id} does not exist")))?;
    let port = app
        .port
        .trim()
        .parse::<u16>()
        .map_err(|_| TeminoError::Validation("Port is empty or invalid".into()))?;
    let host = browser_host(&app.host);
    let url = format!("http://{host}:{port}");
    app_handle
        .opener()
        .open_url(url, None::<&str>)
        .map_err(|error| TeminoError::Platform(format!("Failed to open browser: {error}")))
}

fn browser_host(host: &str) -> String {
    let host = host.trim();
    let host = if host.is_empty() || host == "0.0.0.0" || host == "::" {
        "localhost"
    } else {
        host
    };

    if host.contains(':') && !host.starts_with('[') && !host.ends_with(']') {
        format!("[{host}]")
    } else {
        host.to_owned()
    }
}
#[tauri::command]
pub async fn subscribe_process_events(
    state: State<'_, AppState>,
    channel: Channel<ProcessEvent>,
) -> Result<()> {
    state.processes.subscribe(channel).await;
    Ok(())
}
