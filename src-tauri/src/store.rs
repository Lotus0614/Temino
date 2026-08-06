use std::{
    collections::HashMap,
    fs, io,
    path::{Path, PathBuf},
    sync::Arc,
};

use atomicwrites::{AllowOverwrite, AtomicFile, Error as AtomicWriteError};
use chrono::Utc;
use tokio::sync::RwLock;

use crate::{
    error::{Result, TeminoError},
    models::{AppConfig, RuntimeEntry},
};

#[derive(Clone)]
pub struct TeminoPaths {
    pub root: PathBuf,
    pub apps: PathBuf,
    pub runtime: PathBuf,
    pub logs: PathBuf,
}

impl TeminoPaths {
    pub fn discover() -> Result<Self> {
        let home = dirs::home_dir().ok_or_else(|| {
            TeminoError::Io(io::Error::new(io::ErrorKind::NotFound, "无法确定用户目录"))
        })?;
        let root = home.join(".temino");
        let logs = root.join("logs");
        fs::create_dir_all(&logs)?;
        Ok(Self {
            apps: root.join("apps.json"),
            runtime: root.join("runtime.json"),
            root,
            logs,
        })
    }
}

pub struct AppStore {
    path: PathBuf,
    apps: RwLock<Vec<AppConfig>>,
}

impl AppStore {
    pub fn load(path: PathBuf) -> Result<Arc<Self>> {
        let apps = load_or_backup::<Vec<AppConfig>>(&path)?.unwrap_or_default();
        Ok(Arc::new(Self {
            path,
            apps: RwLock::new(apps),
        }))
    }

    pub async fn list(&self) -> Vec<AppConfig> {
        self.apps.read().await.clone()
    }

    pub async fn get(&self, id: &str) -> Option<AppConfig> {
        self.apps
            .read()
            .await
            .iter()
            .find(|app| app.id == id)
            .cloned()
    }

    pub async fn save(&self, app: AppConfig) -> Result<AppConfig> {
        app.validate()?;
        let mut apps = self.apps.write().await;
        if let Some(existing) = apps.iter_mut().find(|item| item.id == app.id) {
            *existing = app.clone();
        } else {
            apps.push(app.clone());
        }
        persist_json(&self.path, &*apps)?;
        Ok(app)
    }

    pub async fn delete(&self, id: &str) -> Result<()> {
        let mut apps = self.apps.write().await;
        let previous_len = apps.len();
        apps.retain(|app| app.id != id);
        if apps.len() == previous_len {
            return Err(TeminoError::NotFound(format!("应用 {id} 不存在")));
        }
        persist_json(&self.path, &*apps)
    }

    pub async fn set_logging(&self, id: &str, enabled: bool) -> Result<AppConfig> {
        let mut app = self
            .get(id)
            .await
            .ok_or_else(|| TeminoError::NotFound(format!("应用 {id} 不存在")))?;
        app.enable_logging = enabled;
        self.save(app).await
    }
}

pub struct RuntimeStore {
    path: PathBuf,
    entries: RwLock<HashMap<String, RuntimeEntry>>,
}

impl RuntimeStore {
    pub fn load(path: PathBuf) -> Result<Arc<Self>> {
        let entries = load_or_backup::<Vec<RuntimeEntry>>(&path)?
            .unwrap_or_default()
            .into_iter()
            .map(|entry| (entry.app_id.clone(), entry))
            .collect();
        Ok(Arc::new(Self {
            path,
            entries: RwLock::new(entries),
        }))
    }

    pub async fn list(&self) -> Vec<RuntimeEntry> {
        self.entries.read().await.values().cloned().collect()
    }

    pub async fn upsert(&self, entry: RuntimeEntry) -> Result<()> {
        let mut entries = self.entries.write().await;
        entries.insert(entry.app_id.clone(), entry);
        persist_json(&self.path, &entries.values().cloned().collect::<Vec<_>>())
    }

    pub async fn remove(&self, app_id: &str) -> Result<()> {
        let mut entries = self.entries.write().await;
        entries.remove(app_id);
        persist_json(&self.path, &entries.values().cloned().collect::<Vec<_>>())
    }
}

fn load_or_backup<T>(path: &Path) -> Result<Option<T>>
where
    T: serde::de::DeserializeOwned,
{
    if !path.exists() {
        return Ok(None);
    }
    let content = fs::read_to_string(path)?;
    match serde_json::from_str(&content) {
        Ok(value) => Ok(Some(value)),
        Err(_) => {
            let suffix = Utc::now().format("%Y%m%d-%H%M%S");
            let backup = path.with_extension(format!("corrupt-{suffix}.json"));
            fs::rename(path, backup)?;
            Ok(None)
        }
    }
}

fn persist_json<T: serde::Serialize + ?Sized>(path: &Path, value: &T) -> Result<()> {
    let parent = path.parent().ok_or_else(|| {
        TeminoError::Io(io::Error::new(io::ErrorKind::InvalidInput, "配置路径无效"))
    })?;
    fs::create_dir_all(parent)?;
    let bytes = serde_json::to_vec_pretty(value)?;
    AtomicFile::new(path, AllowOverwrite)
        .write(|file| std::io::Write::write_all(file, &bytes))
        .map_err(|error| match error {
            AtomicWriteError::Internal(error) | AtomicWriteError::User(error) => {
                TeminoError::Io(error)
            }
        })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::models::{LaunchMode, ShellKind};

    #[tokio::test]
    async fn legacy_config_round_trips_without_losing_files() {
        let root = tempfile::tempdir().unwrap();
        let path = root.path().join("apps.json");
        fs::write(
            &path,
            r#"[{"id":"demo","name":"Demo","script":"python app.py","workingDir":"/tmp","files":["a.yaml"],"enableLogging":true,"host":"localhost","port":"7860"}]"#,
        )
        .unwrap();

        let store = AppStore::load(path.clone()).unwrap();
        let app = store.get("demo").await.unwrap();
        assert!(matches!(app.launch_mode, LaunchMode::Shell));
        assert!(matches!(app.shell, ShellKind::Auto));
        store.save(app).await.unwrap();

        let saved = fs::read_to_string(path).unwrap();
        assert!(saved.contains("a.yaml"));
    }
}
