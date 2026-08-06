use std::collections::HashMap;

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

fn default_host() -> String {
    "localhost".to_owned()
}

fn default_logging() -> bool {
    true
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct AppConfig {
    pub id: String,
    pub name: String,
    #[serde(default)]
    pub script: String,
    #[serde(default)]
    pub working_dir: String,
    #[serde(default)]
    pub files: Vec<String>,
    #[serde(default = "default_logging")]
    pub enable_logging: bool,
    #[serde(default = "default_host")]
    pub host: String,
    #[serde(default)]
    pub port: String,
    #[serde(default)]
    pub launch_mode: LaunchMode,
    #[serde(default)]
    pub executable: String,
    #[serde(default)]
    pub args: Vec<String>,
    #[serde(default)]
    pub env: HashMap<String, String>,
    #[serde(default)]
    pub shell: ShellKind,
}

impl AppConfig {
    pub fn validate(&self) -> crate::error::Result<()> {
        if self.id.trim().is_empty() {
            return Err(crate::error::TeminoError::Validation(
                "应用 ID 不能为空".into(),
            ));
        }
        if self.name.trim().is_empty() {
            return Err(crate::error::TeminoError::Validation(
                "应用名称不能为空".into(),
            ));
        }
        match self.launch_mode {
            LaunchMode::Shell if self.script.trim().is_empty() => {
                return Err(crate::error::TeminoError::Validation(
                    "启动脚本不能为空".into(),
                ));
            }
            LaunchMode::Command if self.executable.trim().is_empty() => {
                return Err(crate::error::TeminoError::Validation(
                    "可执行程序不能为空".into(),
                ));
            }
            _ => {}
        }
        if !self.port.trim().is_empty() {
            self.port.parse::<u16>().map_err(|_| {
                crate::error::TeminoError::Validation("端口必须是 1 到 65535 的整数".into())
            })?;
        }
        Ok(())
    }

    pub fn port_number(&self) -> Option<u16> {
        self.port.parse().ok()
    }
}

#[derive(Clone, Copy, Debug, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum LaunchMode {
    #[default]
    Shell,
    Command,
}

#[derive(Clone, Copy, Debug, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum ShellKind {
    #[default]
    Auto,
    Cmd,
    PowerShell,
    Sh,
    Bash,
    Zsh,
}

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub enum ProcessStatus {
    Stopped,
    Starting,
    Running,
    Stopping,
    Exited,
    Failed,
    External,
}

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub enum LogStream {
    Stdout,
    Stderr,
    System,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct LogEntry {
    pub sequence: u64,
    pub timestamp: DateTime<Utc>,
    pub stream: LogStream,
    pub text: String,
    #[serde(default)]
    pub replace_last: bool,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ProcessState {
    pub id: String,
    pub status: ProcessStatus,
    pub pid: Option<u32>,
    pub started_at: Option<DateTime<Utc>>,
    pub exit_code: Option<i32>,
    pub error: Option<String>,
    pub recent_logs: Vec<LogEntry>,
}

impl ProcessState {
    pub fn stopped(id: impl Into<String>) -> Self {
        Self {
            id: id.into(),
            status: ProcessStatus::Stopped,
            pid: None,
            started_at: None,
            exit_code: None,
            error: None,
            recent_logs: Vec::new(),
        }
    }
}

#[derive(Clone, Debug, Serialize)]
#[serde(tag = "type", content = "payload", rename_all = "camelCase")]
pub enum ProcessEvent {
    Output(ProcessOutputEvent),
    StateChanged(ProcessState),
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ProcessOutputEvent {
    pub app_id: String,
    pub entry: LogEntry,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct RuntimeEntry {
    pub app_id: String,
    pub pid: u32,
    pub command_hash: String,
    pub started_at: DateTime<Utc>,
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct KillPortResult {
    pub success: bool,
    pub message: String,
    pub pids: Vec<u32>,
}
