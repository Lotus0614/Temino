use std::{
    collections::HashMap,
    path::PathBuf,
    process::Stdio,
    sync::{
        Arc,
        atomic::{AtomicBool, AtomicU64, Ordering},
    },
};

use chrono::Utc;
use sha2::{Digest, Sha256};
use sysinfo::{Pid, ProcessesToUpdate, System};
use tauri::ipc::Channel;
use tokio::{
    fs::OpenOptions,
    io::{AsyncRead, AsyncReadExt, AsyncWriteExt},
    process::Command,
    sync::{Mutex, RwLock},
    task::JoinSet,
};

use crate::{
    error::{Result, TeminoError},
    models::{
        AppConfig, LaunchMode, LogEntry, LogStream, ProcessEvent, ProcessOutputEvent, ProcessState,
        ProcessStatus, RuntimeEntry, ShellKind,
    },
    platform::{self, ProcessTree},
    store::RuntimeStore,
};

const MAX_LOG_LINES: usize = 10_000;

struct ActiveProcess {
    tree: Arc<ProcessTree>,
    logging: AtomicBool,
    log_path: PathBuf,
}

pub struct ProcessManager {
    active: RwLock<HashMap<String, Arc<ActiveProcess>>>,
    states: RwLock<HashMap<String, ProcessState>>,
    subscribers: Mutex<Vec<Channel<ProcessEvent>>>,
    sequence: AtomicU64,
    logs_root: PathBuf,
    runtime: Arc<RuntimeStore>,
}

impl ProcessManager {
    pub fn new(logs_root: PathBuf, runtime: Arc<RuntimeStore>) -> Arc<Self> {
        Arc::new(Self {
            active: RwLock::new(HashMap::new()),
            states: RwLock::new(HashMap::new()),
            subscribers: Mutex::new(Vec::new()),
            sequence: AtomicU64::new(1),
            logs_root,
            runtime,
        })
    }

    pub async fn subscribe(&self, channel: Channel<ProcessEvent>) {
        self.subscribers.lock().await.push(channel);
    }

    pub async fn states_for(&self, apps: &[AppConfig]) -> Vec<ProcessState> {
        let states = self.states.read().await;
        apps.iter()
            .map(|app| {
                let mut state = states
                    .get(&app.id)
                    .cloned()
                    .unwrap_or_else(|| ProcessState::stopped(&app.id));
                state.recent_logs.clear();
                state
            })
            .collect()
    }

    pub async fn logs_for(&self, app_id: &str) -> Vec<LogEntry> {
        self.states
            .read()
            .await
            .get(app_id)
            .map(|state| state.recent_logs.clone())
            .unwrap_or_default()
    }

    pub async fn recover_external(self: &Arc<Self>, apps: &[AppConfig]) {
        let runtime = self
            .runtime
            .list()
            .await
            .into_iter()
            .map(|entry| (entry.app_id.clone(), entry))
            .collect::<HashMap<_, _>>();
        let mut system = System::new();
        system.refresh_processes(ProcessesToUpdate::All, true);

        for app in apps {
            let Some(port) = app.port_number() else {
                continue;
            };
            let is_open = platform::is_port_open(&app.host, port).await;
            let metadata = runtime.get(&app.id);
            if is_open {
                let pid = metadata
                    .filter(|entry| system.process(Pid::from_u32(entry.pid)).is_some())
                    .map(|entry| entry.pid);
                let state = ProcessState {
                    id: app.id.clone(),
                    status: ProcessStatus::External,
                    pid,
                    started_at: metadata.map(|entry| entry.started_at),
                    exit_code: None,
                    error: Some("检测到端口已被当前 Temino 会话之外的进程占用".into()),
                    recent_logs: Vec::new(),
                };
                self.set_state(state).await;
            } else if metadata.is_some() {
                let _ = self.runtime.remove(&app.id).await;
            }
        }
    }

    pub async fn start(self: &Arc<Self>, app: AppConfig) -> Result<ProcessState> {
        app.validate()?;
        if self.active.read().await.contains_key(&app.id) {
            return Err(TeminoError::Conflict(format!("{} 已在运行", app.name)));
        }
        if self
            .states
            .read()
            .await
            .get(&app.id)
            .is_some_and(|state| state.status == ProcessStatus::External)
        {
            return Err(TeminoError::Conflict(format!(
                "{} 的端口正被外部进程占用",
                app.name
            )));
        }

        let mut command = build_command(&app)?;
        let working_dir = if app.working_dir.trim().is_empty() {
            std::env::current_dir()?
        } else {
            PathBuf::from(&app.working_dir)
        };
        let starting = ProcessState {
            id: app.id.clone(),
            status: ProcessStatus::Starting,
            pid: None,
            started_at: Some(Utc::now()),
            exit_code: None,
            error: None,
            recent_logs: Vec::new(),
        };
        self.set_state(starting).await;

        command
            .current_dir(working_dir)
            .env("PATH", platform::child_path())
            .env("LANG", "en_US.UTF-8")
            .env("PYTHONIOENCODING", "utf-8")
            .env("PYTHONUTF8", "1")
            .envs(&app.env)
            .stdin(Stdio::null())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped());
        platform::configure_process_group(&mut command);

        let mut child = match command.spawn() {
            Ok(child) => child,
            Err(error) => {
                let message = format!("启动失败: {error}");
                self.fail_start(&app.id, message.clone()).await;
                return Err(TeminoError::Process(message));
            }
        };
        let pid = child
            .id()
            .ok_or_else(|| TeminoError::Process("启动后未获得 PID".into()))?;
        let tree = match ProcessTree::attach(pid) {
            Ok(tree) => Arc::new(tree),
            Err(error) => {
                let _ = child.kill().await;
                self.fail_start(&app.id, error.to_string()).await;
                return Err(error);
            }
        };
        let started_at = Utc::now();
        let log_path = self
            .logs_root
            .join(safe_segment(&app.id))
            .join(format!("{}.log", started_at.format("%Y%m%d-%H%M%S")));
        let active = Arc::new(ActiveProcess {
            tree,
            logging: AtomicBool::new(app.enable_logging),
            log_path,
        });
        self.active.write().await.insert(app.id.clone(), active);

        let _ = self
            .runtime
            .upsert(RuntimeEntry {
                app_id: app.id.clone(),
                pid,
                command_hash: command_hash(&app),
                started_at,
            })
            .await;

        let running = ProcessState {
            id: app.id.clone(),
            status: ProcessStatus::Running,
            pid: Some(pid),
            started_at: Some(started_at),
            exit_code: None,
            error: None,
            recent_logs: Vec::new(),
        };
        self.set_state(running.clone()).await;

        let stdout_task = child.stdout.take().map(|stdout| {
            let manager = Arc::clone(self);
            let app_id = app.id.clone();
            tokio::spawn(async move {
                manager.read_output(app_id, stdout, LogStream::Stdout).await;
            })
        });
        let stderr_task = child.stderr.take().map(|stderr| {
            let manager = Arc::clone(self);
            let app_id = app.id.clone();
            tokio::spawn(async move {
                manager.read_output(app_id, stderr, LogStream::Stderr).await;
            })
        });

        let manager = Arc::clone(self);
        let app_id = app.id.clone();
        tokio::spawn(async move {
            let result = child.wait().await;
            if let Some(task) = stdout_task {
                let _ = task.await;
            }
            if let Some(task) = stderr_task {
                let _ = task.await;
            }
            match result {
                Ok(status) => {
                    manager
                        .finish(&app_id, status.code().unwrap_or(-1), None)
                        .await
                }
                Err(error) => manager.finish(&app_id, -1, Some(error.to_string())).await,
            }
        });

        Ok(running)
    }

    pub async fn stop(self: &Arc<Self>, app_id: &str) -> Result<()> {
        if self
            .states
            .read()
            .await
            .get(app_id)
            .is_some_and(|state| state.status == ProcessStatus::External)
        {
            return Err(TeminoError::Conflict(
                "外部进程不能通过普通停止操作终止，请使用 Kill Port".into(),
            ));
        }
        let active = self
            .active
            .read()
            .await
            .get(app_id)
            .cloned()
            .ok_or_else(|| TeminoError::NotFound(format!("应用 {app_id} 未运行")))?;
        let state = { self.states.read().await.get(app_id).cloned() };
        if let Some(mut state) = state {
            state.status = ProcessStatus::Stopping;
            self.set_state(state).await;
        }
        active.tree.terminate().await
    }

    pub async fn stop_all(self: &Arc<Self>) {
        let ids = self.active.read().await.keys().cloned().collect::<Vec<_>>();
        let mut tasks = JoinSet::new();
        for id in ids {
            let manager = Arc::clone(self);
            tasks.spawn(async move {
                let _ = manager.stop(&id).await;
            });
        }
        while tasks.join_next().await.is_some() {}
    }

    pub async fn clear_logs(&self, app_id: &str) -> Result<ProcessState> {
        let mut states = self.states.write().await;
        let state = states
            .entry(app_id.to_owned())
            .or_insert_with(|| ProcessState::stopped(app_id));
        state.recent_logs.clear();
        let state = state.clone();
        drop(states);
        self.emit(ProcessEvent::StateChanged(state.clone())).await;
        Ok(state)
    }

    pub async fn set_logging(&self, app_id: &str, enabled: bool) {
        if let Some(active) = self.active.read().await.get(app_id) {
            active.logging.store(enabled, Ordering::Release);
        }
    }

    pub async fn clear_external(&self, app_id: &str) {
        let mut states = self.states.write().await;
        let state = if states
            .get(app_id)
            .is_some_and(|state| state.status == ProcessStatus::External)
        {
            let state = ProcessState::stopped(app_id);
            states.insert(app_id.to_owned(), state.clone());
            Some(state)
        } else {
            None
        };
        drop(states);
        if let Some(state) = state {
            self.emit(ProcessEvent::StateChanged(state)).await;
        }
    }

    async fn read_output<R>(self: Arc<Self>, app_id: String, reader: R, stream: LogStream)
    where
        R: AsyncRead + Unpin,
    {
        let mut reader = reader;
        let mut buffer = [0_u8; 8192];
        let mut decoder = OutputDecoder::default();
        loop {
            match reader.read(&mut buffer).await {
                Ok(0) => {
                    if let Some(output) = decoder.finish() {
                        self.push_log(&app_id, stream, output.text, output.replace_last)
                            .await;
                    }
                    break;
                }
                Ok(read) => {
                    for output in decoder.push(&buffer[..read]) {
                        self.push_log(&app_id, stream, output.text, output.replace_last)
                            .await;
                    }
                }
                Err(error) => {
                    self.push_log(
                        &app_id,
                        LogStream::System,
                        format!("读取输出失败: {error}"),
                        false,
                    )
                    .await;
                    break;
                }
            }
        }
    }

    async fn push_log(&self, app_id: &str, stream: LogStream, text: String, replace_last: bool) {
        let entry = LogEntry {
            sequence: self.sequence.fetch_add(1, Ordering::Relaxed),
            timestamp: Utc::now(),
            stream,
            text,
            replace_last,
        };
        {
            let mut states = self.states.write().await;
            let state = states
                .entry(app_id.to_owned())
                .or_insert_with(|| ProcessState::stopped(app_id));
            if replace_last {
                if let Some(previous) = state
                    .recent_logs
                    .iter_mut()
                    .rev()
                    .find(|previous| previous.stream == stream)
                {
                    *previous = entry.clone();
                } else {
                    state.recent_logs.push(entry.clone());
                }
            } else {
                state.recent_logs.push(entry.clone());
            }
            if state.recent_logs.len() > MAX_LOG_LINES {
                let excess = state.recent_logs.len() - MAX_LOG_LINES;
                state.recent_logs.drain(0..excess);
            }
        }

        if let Some(active) = self.active.read().await.get(app_id).cloned() {
            if active.logging.load(Ordering::Acquire) {
                if let Some(parent) = active.log_path.parent() {
                    let _ = tokio::fs::create_dir_all(parent).await;
                }
                if let Ok(mut file) = OpenOptions::new()
                    .create(true)
                    .append(true)
                    .open(&active.log_path)
                    .await
                {
                    let line = format!(
                        "{} [{:?}] {}\n",
                        entry.timestamp.to_rfc3339(),
                        entry.stream,
                        entry.text
                    );
                    let _ = file.write_all(line.as_bytes()).await;
                }
            }
        }
        self.emit(ProcessEvent::Output(ProcessOutputEvent {
            app_id: app_id.to_owned(),
            entry,
        }))
        .await;
    }

    async fn finish(&self, app_id: &str, exit_code: i32, error: Option<String>) {
        self.push_log(
            app_id,
            LogStream::System,
            format!("进程退出，代码: {exit_code}"),
            false,
        )
        .await;
        self.active.write().await.remove(app_id);
        let _ = self.runtime.remove(app_id).await;
        let mut state = self
            .states
            .read()
            .await
            .get(app_id)
            .cloned()
            .unwrap_or_else(|| ProcessState::stopped(app_id));
        state.status = if error.is_some() {
            ProcessStatus::Failed
        } else {
            ProcessStatus::Exited
        };
        state.pid = None;
        state.exit_code = Some(exit_code);
        state.error = error;
        self.set_state(state).await;
    }

    async fn fail_start(&self, app_id: &str, message: String) {
        let mut state = self
            .states
            .read()
            .await
            .get(app_id)
            .cloned()
            .unwrap_or_else(|| ProcessState::stopped(app_id));
        state.status = ProcessStatus::Failed;
        state.pid = None;
        state.exit_code = None;
        state.error = Some(message);
        self.set_state(state).await;
    }

    async fn set_state(&self, state: ProcessState) {
        self.states
            .write()
            .await
            .insert(state.id.clone(), state.clone());
        let mut summary = state;
        summary.recent_logs.clear();
        self.emit(ProcessEvent::StateChanged(summary)).await;
    }

    async fn emit(&self, event: ProcessEvent) {
        self.subscribers
            .lock()
            .await
            .retain(|channel| channel.send(event.clone()).is_ok());
    }
}

#[derive(Debug, PartialEq, Eq)]
struct DecodedOutput {
    text: String,
    replace_last: bool,
}

#[derive(Default)]
struct OutputDecoder {
    buffer: Vec<u8>,
    active_line: bool,
}

impl OutputDecoder {
    fn push(&mut self, bytes: &[u8]) -> Vec<DecodedOutput> {
        let mut outputs = Vec::new();
        for byte in bytes {
            match byte {
                b'\r' => self.emit(true, &mut outputs),
                b'\n' => self.emit(false, &mut outputs),
                byte => self.buffer.push(*byte),
            }
        }
        outputs
    }

    fn finish(&mut self) -> Option<DecodedOutput> {
        if self.buffer.is_empty() {
            self.active_line = false;
            return None;
        }
        let output = DecodedOutput {
            text: String::from_utf8_lossy(&self.buffer).into_owned(),
            replace_last: self.active_line,
        };
        self.buffer.clear();
        self.active_line = false;
        Some(output)
    }

    fn emit(&mut self, carriage_return: bool, outputs: &mut Vec<DecodedOutput>) {
        if self.buffer.is_empty() {
            if !carriage_return {
                self.active_line = false;
            }
            return;
        }
        outputs.push(DecodedOutput {
            text: String::from_utf8_lossy(&self.buffer).into_owned(),
            replace_last: self.active_line,
        });
        self.buffer.clear();
        self.active_line = carriage_return;
    }
}

fn build_command(app: &AppConfig) -> Result<Command> {
    let mut command = match app.launch_mode {
        LaunchMode::Command => {
            let mut command = Command::new(&app.executable);
            command.args(&app.args);
            command
        }
        LaunchMode::Shell => shell_command(app)?,
    };
    command.kill_on_drop(false);
    Ok(command)
}

fn shell_command(app: &AppConfig) -> Result<Command> {
    #[cfg(windows)]
    {
        match app.shell {
            ShellKind::Auto | ShellKind::Cmd => {
                let mut command = Command::new("cmd.exe");
                command.args(["/D", "/S", "/C", &app.script]);
                Ok(command)
            }
            ShellKind::PowerShell => {
                let mut command = Command::new("powershell.exe");
                command.args([
                    "-NoLogo",
                    "-NoProfile",
                    "-ExecutionPolicy",
                    "Bypass",
                    "-Command",
                    &app.script,
                ]);
                Ok(command)
            }
            _ => Err(TeminoError::Validation("Windows 不支持所选 Shell".into())),
        }
    }
    #[cfg(not(windows))]
    {
        let executable = match app.shell {
            ShellKind::Auto | ShellKind::Sh => "/bin/sh",
            ShellKind::Bash => "/bin/bash",
            ShellKind::Zsh => "/bin/zsh",
            _ => return Err(TeminoError::Validation("当前系统不支持所选 Shell".into())),
        };
        let mut command = Command::new(executable);
        command.args(["-lc", &app.script]);
        Ok(command)
    }
}

fn command_hash(app: &AppConfig) -> String {
    let bytes = serde_json::to_vec(&(
        app.launch_mode,
        &app.script,
        &app.executable,
        &app.args,
        &app.env,
        &app.working_dir,
    ))
    .unwrap_or_default();
    hex::encode(Sha256::digest(bytes))
}

fn safe_segment(value: &str) -> String {
    value
        .chars()
        .map(|character| {
            if character.is_ascii_alphanumeric() || matches!(character, '-' | '_') {
                character
            } else {
                '_'
            }
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::HashMap;

    fn app() -> AppConfig {
        AppConfig {
            id: "demo".into(),
            name: "Demo".into(),
            script: "echo hello".into(),
            working_dir: String::new(),
            files: vec![],
            enable_logging: true,
            host: "localhost".into(),
            port: "7860".into(),
            launch_mode: LaunchMode::Shell,
            executable: String::new(),
            args: vec![],
            env: HashMap::new(),
            shell: ShellKind::Auto,
        }
    }

    #[test]
    fn validates_port_and_launch_mode() {
        assert!(app().validate().is_ok());
        let mut invalid = app();
        invalid.port = "70000".into();
        assert!(invalid.validate().is_err());
    }

    #[test]
    fn sanitizes_log_segments() {
        assert_eq!(safe_segment("../../demo app"), "______demo_app");
    }

    #[test]
    fn decodes_carriage_return_progress_as_replacements() {
        let mut decoder = OutputDecoder::default();
        assert_eq!(
            decoder.push(b"\r0%\r50%\r100%\n"),
            vec![
                DecodedOutput {
                    text: "0%".into(),
                    replace_last: false,
                },
                DecodedOutput {
                    text: "50%".into(),
                    replace_last: true,
                },
                DecodedOutput {
                    text: "100%".into(),
                    replace_last: true,
                },
            ]
        );
        assert_eq!(decoder.finish(), None);
    }

    #[test]
    fn decodes_crlf_as_normal_lines() {
        let mut decoder = OutputDecoder::default();
        assert_eq!(
            decoder.push(b"hello\r\nworld\n"),
            vec![
                DecodedOutput {
                    text: "hello".into(),
                    replace_last: false,
                },
                DecodedOutput {
                    text: "world".into(),
                    replace_last: false,
                },
            ]
        );
    }

    #[test]
    fn preserves_output_across_read_chunks() {
        let mut decoder = OutputDecoder::default();
        assert!(decoder.push(b"down").is_empty());
        assert_eq!(
            decoder.push(b"load 50%\r"),
            vec![DecodedOutput {
                text: "download 50%".into(),
                replace_last: false,
            }]
        );
        assert!(decoder.push(b"download 100%").is_empty());
        assert_eq!(
            decoder.finish(),
            Some(DecodedOutput {
                text: "download 100%".into(),
                replace_last: true,
            })
        );
    }
}
