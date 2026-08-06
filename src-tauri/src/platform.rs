use std::{collections::HashSet, ffi::OsString, process::Stdio, time::Duration};

use tokio::{process::Command, time::sleep};

use crate::{
    error::{Result, TeminoError},
    models::KillPortResult,
};

pub fn configure_process_group(command: &mut Command) {
    #[cfg(unix)]
    {
        use std::os::unix::process::CommandExt;
        command.as_std_mut().process_group(0);
    }
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        const CREATE_NEW_PROCESS_GROUP: u32 = 0x0000_0200;
        const CREATE_NO_WINDOW: u32 = 0x0800_0000;
        command
            .as_std_mut()
            .creation_flags(CREATE_NEW_PROCESS_GROUP | CREATE_NO_WINDOW);
    }
}

pub fn child_path() -> OsString {
    #[cfg(windows)]
    {
        return windows_path();
    }
    #[cfg(not(windows))]
    {
        std::env::var_os("PATH").unwrap_or_default()
    }
}

#[cfg(windows)]
fn windows_path() -> OsString {
    use winreg::{RegKey, enums::*};

    fn read_path(root: &RegKey, key: &str) -> String {
        root.open_subkey(key)
            .ok()
            .and_then(|key| key.get_value::<String, _>("Path").ok())
            .map(expand_windows_env)
            .unwrap_or_default()
    }

    let machine = read_path(
        &RegKey::predef(HKEY_LOCAL_MACHINE),
        r"SYSTEM\CurrentControlSet\Control\Session Manager\Environment",
    );
    let user = read_path(&RegKey::predef(HKEY_CURRENT_USER), r"Environment");
    let current = std::env::var("PATH").unwrap_or_default();
    let extras = [
        std::env::var("APPDATA")
            .ok()
            .map(|value| format!(r"{value}\npm")),
        std::env::var("LOCALAPPDATA")
            .ok()
            .map(|value| format!(r"{value}\pnpm")),
        std::env::var("USERPROFILE")
            .ok()
            .map(|value| format!(r"{value}\.bun\bin")),
    ];
    deduplicate_path(
        extras
            .into_iter()
            .flatten()
            .chain([machine, user, current])
            .flat_map(|value| value.split(';').map(str::to_owned).collect::<Vec<_>>()),
        ';',
    )
}

#[cfg(windows)]
fn expand_windows_env(value: String) -> String {
    let mut expanded = value;
    for (key, replacement) in std::env::vars() {
        expanded = expanded.replace(&format!("%{key}%"), &replacement);
    }
    expanded
}

#[cfg(windows)]
fn deduplicate_path(values: impl Iterator<Item = String>, separator: char) -> OsString {
    let mut seen = HashSet::new();
    let values = values
        .filter_map(|value| {
            let value = value.trim().trim_end_matches(['\\', '/']).to_owned();
            let key = value.to_lowercase();
            (!value.is_empty() && seen.insert(key)).then_some(value)
        })
        .collect::<Vec<_>>()
        .join(&separator.to_string());
    OsString::from(values)
}

pub struct ProcessTree {
    pid: u32,
    #[cfg(windows)]
    job: WindowsJob,
}

impl ProcessTree {
    pub fn attach(pid: u32) -> Result<Self> {
        #[cfg(windows)]
        {
            Ok(Self {
                pid,
                job: WindowsJob::attach(pid)?,
            })
        }
        #[cfg(not(windows))]
        {
            Ok(Self { pid })
        }
    }

    pub async fn terminate(&self) -> Result<()> {
        #[cfg(unix)]
        {
            use nix::{
                sys::signal::{Signal, killpg},
                unistd::Pid,
            };
            let group = Pid::from_raw(self.pid as i32);
            let _ = killpg(group, Signal::SIGTERM);
            sleep(Duration::from_secs(3)).await;
            let _ = killpg(group, Signal::SIGKILL);
            Ok(())
        }
        #[cfg(windows)]
        {
            let mut taskkill = Command::new("taskkill");
            taskkill
                .args(["/PID", &self.pid.to_string(), "/T"])
                .stdout(Stdio::null())
                .stderr(Stdio::null());
            let _ = taskkill.status().await;
            sleep(Duration::from_secs(3)).await;
            self.job.terminate()
        }
    }
}

#[cfg(windows)]
struct WindowsJob(windows::Win32::Foundation::HANDLE);

#[cfg(windows)]
unsafe impl Send for WindowsJob {}
#[cfg(windows)]
unsafe impl Sync for WindowsJob {}

#[cfg(windows)]
impl WindowsJob {
    fn attach(pid: u32) -> Result<Self> {
        use std::mem::size_of;
        use windows::Win32::{
            Foundation::CloseHandle,
            System::{
                JobObjects::{
                    AssignProcessToJobObject, CreateJobObjectW, JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
                    JOBOBJECT_EXTENDED_LIMIT_INFORMATION, JobObjectExtendedLimitInformation,
                    SetInformationJobObject,
                },
                Threading::{OpenProcess, PROCESS_SET_QUOTA, PROCESS_TERMINATE},
            },
        };

        unsafe {
            let job = CreateJobObjectW(None, None)
                .map_err(|error| TeminoError::Platform(error.to_string()))?;
            let mut info = JOBOBJECT_EXTENDED_LIMIT_INFORMATION::default();
            info.BasicLimitInformation.LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
            SetInformationJobObject(
                job,
                JobObjectExtendedLimitInformation,
                &info as *const _ as *const _,
                size_of::<JOBOBJECT_EXTENDED_LIMIT_INFORMATION>() as u32,
            )
            .map_err(|error| TeminoError::Platform(error.to_string()))?;
            let process = OpenProcess(PROCESS_SET_QUOTA | PROCESS_TERMINATE, false, pid)
                .map_err(|error| TeminoError::Platform(error.to_string()))?;
            let assigned = AssignProcessToJobObject(job, process);
            let _ = CloseHandle(process);
            assigned.map_err(|error| TeminoError::Platform(error.to_string()))?;
            Ok(Self(job))
        }
    }

    fn terminate(&self) -> Result<()> {
        unsafe {
            windows::Win32::System::JobObjects::TerminateJobObject(self.0, 1)
                .map_err(|error| TeminoError::Platform(error.to_string()))
        }
    }
}

#[cfg(windows)]
impl Drop for WindowsJob {
    fn drop(&mut self) {
        unsafe {
            let _ = windows::Win32::Foundation::CloseHandle(self.0);
        }
    }
}

pub async fn is_port_open(host: &str, port: u16) -> bool {
    let address = format!("{host}:{port}");
    tokio::time::timeout(
        Duration::from_millis(350),
        tokio::net::TcpStream::connect(address),
    )
    .await
    .is_ok_and(|result| result.is_ok())
}

pub async fn kill_port(port: u16) -> Result<KillPortResult> {
    let pids = find_port_pids(port).await?;
    if pids.is_empty() {
        return Ok(KillPortResult {
            success: false,
            message: format!("No process is listening on port {port}"),
            pids,
        });
    }
    for pid in &pids {
        kill_pid_tree(*pid).await?;
    }
    Ok(KillPortResult {
        success: true,
        message: format!("Stopped processes occupying port {port}"),
        pids,
    })
}

async fn find_port_pids(port: u16) -> Result<Vec<u32>> {
    #[cfg(windows)]
    let output = Command::new("netstat")
        .args(["-ano", "-p", "tcp"])
        .output()
        .await?;
    #[cfg(target_os = "macos")]
    let output = Command::new("lsof")
        .args(["-nP", &format!("-iTCP:{port}"), "-sTCP:LISTEN", "-t"])
        .output()
        .await?;
    #[cfg(all(unix, not(target_os = "macos")))]
    let output = Command::new("lsof")
        .args(["-nP", &format!("-iTCP:{port}"), "-sTCP:LISTEN", "-t"])
        .output()
        .await
        .or_else(|_| {
            std::process::Command::new("fuser")
                .args(["-n", "tcp", &port.to_string()])
                .output()
        })?;

    let text = String::from_utf8_lossy(&output.stdout);
    let mut pids = HashSet::new();
    #[cfg(windows)]
    for line in text.lines().filter(|line| line.contains("LISTENING")) {
        let columns = line.split_whitespace().collect::<Vec<_>>();
        if columns
            .get(1)
            .is_some_and(|value| value.ends_with(&format!(":{port}")))
        {
            if let Some(pid) = columns.last().and_then(|value| value.parse::<u32>().ok()) {
                pids.insert(pid);
            }
        }
    }
    #[cfg(not(windows))]
    for token in text.split_whitespace() {
        if let Ok(pid) = token.parse::<u32>() {
            pids.insert(pid);
        }
    }
    Ok(pids.into_iter().collect())
}

async fn kill_pid_tree(pid: u32) -> Result<()> {
    #[cfg(windows)]
    {
        let status = Command::new("taskkill")
            .args(["/PID", &pid.to_string(), "/T", "/F"])
            .status()
            .await?;
        if !status.success() {
            return Err(TeminoError::Platform(format!("Failed to kill process {pid}")));
        }
    }
    #[cfg(unix)]
    {
        use nix::{sys::signal::Signal, unistd::Pid};
        nix::sys::signal::kill(Pid::from_raw(pid as i32), Signal::SIGKILL)
            .map_err(|error| TeminoError::Platform(error.to_string()))?;
    }
    Ok(())
}
