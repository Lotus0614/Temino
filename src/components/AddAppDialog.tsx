import { FolderOpen } from "@mui/icons-material";
import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  IconButton,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
  Tooltip,
} from "@mui/material";
import { open } from "@tauri-apps/plugin-dialog";
import { useEffect, useState } from "react";

import { emptyApp, type AppConfig, type LaunchMode, type ShellKind } from "../types";

interface Props {
  open: boolean;
  app: AppConfig | null;
  onClose: () => void;
  onSave: (app: AppConfig) => Promise<void>;
}

export function AddAppDialog({ open: isOpen, app, onClose, onSave }: Props) {
  const [draft, setDraft] = useState<AppConfig>(emptyApp);
  const [argsText, setArgsText] = useState("");
  const [envText, setEnvText] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const value = app ? structuredClone(app) : emptyApp();
    setDraft(value);
    setArgsText(value.args.join("\n"));
    setEnvText(Object.entries(value.env).map(([key, val]) => `${key}=${val}`).join("\n"));
    setError(null);
  }, [app, isOpen]);

  const update = <K extends keyof AppConfig>(key: K, value: AppConfig[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  const chooseWorkingDirectory = async () => {
    const selected = await open({ directory: true, multiple: false, title: "选择工作目录" });
    if (typeof selected === "string") update("workingDir", selected);
  };

  const submit = async () => {
    setError(null);
    const env: Record<string, string> = {};
    for (const line of envText.split("\n").map((item) => item.trim()).filter(Boolean)) {
      const separator = line.indexOf("=");
      if (separator <= 0) {
        setError(`环境变量格式错误：${line}`);
        return;
      }
      env[line.slice(0, separator).trim()] = line.slice(separator + 1);
    }
    const value: AppConfig = {
      ...draft,
      name: draft.name.trim(),
      script: draft.script.trim(),
      executable: draft.executable.trim(),
      workingDir: draft.workingDir.trim(),
      host: draft.host.trim() || "localhost",
      port: draft.port.trim(),
      args: argsText.split("\n").map((item) => item.trim()).filter(Boolean),
      env,
      files: app?.files ?? draft.files,
    };
    if (!value.name) return setError("应用名称不能为空");
    if (value.launchMode === "shell" && !value.script) return setError("启动脚本不能为空");
    if (value.launchMode === "command" && !value.executable) return setError("可执行程序不能为空");
    setSaving(true);
    try {
      await onSave(value);
    } catch (reason) {
      setError(
        typeof reason === "object" && reason !== null && "message" in reason
          ? String(reason.message)
          : String(reason),
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={isOpen} onClose={onClose} maxWidth="md" fullWidth>
      <DialogTitle>{app ? "编辑应用" : "新建应用"}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          {error && <Alert severity="error">{error}</Alert>}
          <TextField label="应用名称" required value={draft.name} onChange={(e) => update("name", e.target.value)} />
          <FormControl>
            <InputLabel>启动模式</InputLabel>
            <Select
              label="启动模式"
              value={draft.launchMode}
              onChange={(event) => update("launchMode", event.target.value as LaunchMode)}
            >
              <MenuItem value="shell">Shell 脚本</MenuItem>
              <MenuItem value="command">结构化命令</MenuItem>
            </Select>
          </FormControl>

          {draft.launchMode === "shell" ? (
            <>
              <FormControl>
                <InputLabel>Shell</InputLabel>
                <Select
                  label="Shell"
                  value={draft.shell}
                  onChange={(event) => update("shell", event.target.value as ShellKind)}
                >
                  <MenuItem value="auto">自动</MenuItem>
                  <MenuItem value="cmd">Command Prompt</MenuItem>
                  <MenuItem value="powerShell">PowerShell</MenuItem>
                  <MenuItem value="sh">sh</MenuItem>
                  <MenuItem value="bash">bash</MenuItem>
                  <MenuItem value="zsh">zsh</MenuItem>
                </Select>
              </FormControl>
              <TextField
                label="启动脚本"
                required
                multiline
                minRows={4}
                value={draft.script}
                onChange={(event) => update("script", event.target.value)}
                placeholder={'python app.py --port 7860\n# 可输入多行 Shell 脚本'}
              />
              <Alert severity="warning">Shell 模式会执行本地代码，请只保存你信任的脚本。</Alert>
            </>
          ) : (
            <>
              <TextField
                label="可执行程序"
                required
                value={draft.executable}
                onChange={(event) => update("executable", event.target.value)}
                placeholder="python / python.exe / node"
              />
              <TextField
                label="参数（每行一个）"
                multiline
                minRows={3}
                value={argsText}
                onChange={(event) => setArgsText(event.target.value)}
                placeholder={'app.py\n--port\n7860'}
              />
            </>
          )}

          <Box sx={{ display: "flex", gap: 1 }}>
            <TextField
              label="工作目录"
              value={draft.workingDir}
              onChange={(event) => update("workingDir", event.target.value)}
              fullWidth
            />
            <Tooltip title="选择目录">
              <IconButton onClick={() => void chooseWorkingDirectory()}>
                <FolderOpen />
              </IconButton>
            </Tooltip>
          </Box>
          <TextField
            label="环境变量（每行 KEY=VALUE）"
            multiline
            minRows={3}
            value={envText}
            onChange={(event) => setEnvText(event.target.value)}
          />
          <Stack direction="row" spacing={2}>
            <TextField label="主机" value={draft.host} onChange={(event) => update("host", event.target.value)} fullWidth />
            <TextField label="端口" value={draft.port} onChange={(event) => update("port", event.target.value.replace(/\D/g, ""))} fullWidth />
          </Stack>
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>取消</Button>
        <Button variant="contained" disabled={saving} onClick={() => void submit()}>
          {saving ? "保存中…" : "保存"}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
