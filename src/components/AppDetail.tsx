import {
  DeleteSweep,
  FolderOpen,
  Language,
  PlayArrow,
  Settings,
  Stop,
  WarningAmber,
} from "@mui/icons-material";
import {
  Alert,
  Box,
  Button,
  Chip,
  Divider,
  IconButton,
  Paper,
  Tooltip,
  Typography,
} from "@mui/material";
import type { ReactNode } from "react";

import type { AppConfig, LogEntry, ProcessState } from "../types";
import { TerminalOutput } from "./TerminalOutput";

const TEXT = {
  start: "\u542f\u52a8",
  stop: "\u505c\u6b62",
  stoppingAction: "\u505c\u6b62\u4e2d...",
  edit: "\u7f16\u8f91",
  externalWarning:
    "\u68c0\u6d4b\u5230\u7aef\u53e3\u88ab\u5f53\u524d Temino \u4f1a\u8bdd\u4e4b\u5916\u7684\u8fdb\u7a0b\u5360\u7528\u3002Temino \u4e0d\u4f1a\u81ea\u52a8\u63a5\u7ba1\u6216\u7ec8\u6b62\u8be5\u8fdb\u7a0b\u3002",
  openDirectory: "\u6253\u5f00\u5de5\u4f5c\u76ee\u5f55",
  openAddress: "\u6253\u5f00\u5730\u5740",
  mode: "\u6a21\u5f0f",
  directory: "\u76ee\u5f55",
  address: "\u5730\u5740",
  command: "\u547d\u4ee4",
  terminalOutput: "\u7ec8\u7aef\u8f93\u51fa",
};

interface Props {
  app: AppConfig;
  state: ProcessState;
  logs: LogEntry[];
  logsLoading: boolean;
  onStart: () => void;
  onStop: () => void;
  onEdit: () => void;
  onKillPort: () => void;
  onOpenFolder: () => void;
  onOpenBrowser: () => void;
  onToggleLogging: (enabled: boolean) => void;
  onClearLogs: () => void;
}

export function AppDetail({
  app,
  state,
  logs,
  logsLoading,
  onStart,
  onStop,
  onEdit,
  onKillPort,
  onOpenFolder,
  onOpenBrowser,
  onToggleLogging,
  onClearLogs,
}: Props) {
  const running = state.status === "running" || state.status === "starting";
  const stopping = state.status === "stopping";
  const external = state.status === "external";
  const command = app.launchMode === "command" ? [app.executable, ...app.args].join(" ") : app.script;
  const address = `${app.host || "localhost"}:${app.port}`;

  return (
    <Box
      sx={{
        flex: 1,
        minWidth: 0,
        p: 3,
        display: "flex",
        flexDirection: "column",
        gap: 2,
        overflow: "auto",
      }}
    >
      <Box sx={{ display: "flex", alignItems: "center", gap: 2, minHeight: 44 }}>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1.25, minWidth: 0, flex: 1 }}>
          <Typography variant="h5" noWrap sx={{ fontWeight: 800, minWidth: 0 }}>
            {app.name}
          </Typography>
          <StatusChip state={state} />
          {state.pid && <Chip label={`PID ${state.pid}`} size="small" variant="outlined" />}
        </Box>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexShrink: 0 }}>
          {running || stopping ? (
            <Button variant="contained" color="error" startIcon={<Stop />} disabled={stopping} onClick={onStop}>
              {stopping ? TEXT.stoppingAction : TEXT.stop}
            </Button>
          ) : (
            <Button variant="contained" color="success" startIcon={<PlayArrow />} disabled={external} onClick={onStart}>
              {TEXT.start}
            </Button>
          )}
          <Button variant="outlined" startIcon={<Settings />} onClick={onEdit}>
            {TEXT.edit}
          </Button>
        </Box>
      </Box>

      {external && (
        <Alert
          severity="warning"
          icon={<WarningAmber />}
          action={
            app.port ? (
              <Button color="warning" size="small" startIcon={<DeleteSweep />} onClick={onKillPort}>
                Kill Port
              </Button>
            ) : undefined
          }
        >
          {TEXT.externalWarning}
        </Alert>
      )}
      {state.error && !external && <Alert severity="error">{state.error}</Alert>}

      <Paper
        variant="outlined"
        sx={{
          p: 1.5,
          borderRadius: 1,
          bgcolor: "rgba(139,124,246,0.05)",
        }}
      >
        <Box sx={{ display: "flex", gap: 1.25, alignItems: "flex-start" }}>
          <InfoPill label={TEXT.command} value={`$ ${command}`} mono wide />
        </Box>
        <Box sx={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: 1, mt: 1.25 }}>
          <InfoPill label={TEXT.mode} value={app.launchMode === "command" ? "Command" : `Shell (${app.shell})`} />
          {app.workingDir && (
            <InfoPill
              label={TEXT.directory}
              value={app.workingDir}
              action={
                <Tooltip title={TEXT.openDirectory}>
                  <IconButton size="small" onClick={onOpenFolder}>
                    <FolderOpen fontSize="small" />
                  </IconButton>
                </Tooltip>
              }
            />
          )}
          {app.port && (
            <InfoPill
              label={TEXT.address}
              value={address}
              action={
                <Tooltip title={TEXT.openAddress}>
                  <IconButton size="small" color="secondary" onClick={onOpenBrowser}>
                    <Language fontSize="small" />
                  </IconButton>
                </Tooltip>
              }
            />
          )}
        </Box>
      </Paper>

      <Divider />
      <Typography variant="subtitle2" sx={{ color: "text.secondary", fontWeight: 700 }}>
        {TEXT.terminalOutput}
      </Typography>
      <TerminalOutput
        logs={logs}
        loading={logsLoading}
        enableLogging={app.enableLogging}
        isRunning={running || stopping}
        onToggleLogging={onToggleLogging}
        onClear={onClearLogs}
      />
    </Box>
  );
}

function InfoPill({
  label,
  value,
  action,
  mono = false,
  wide = false,
}: {
  label: string;
  value: string;
  action?: ReactNode;
  mono?: boolean;
  wide?: boolean;
}) {
  return (
    <Box
      sx={{
        display: "inline-flex",
        alignItems: "center",
        gap: 0.75,
        minWidth: 0,
        maxWidth: "100%",
        flex: wide ? "1 1 100%" : "0 1 auto",
        px: 1,
        py: 0.5,
        border: "1px solid rgba(255,255,255,0.08)",
        borderRadius: 1,
        bgcolor: "rgba(255,255,255,0.03)",
      }}
    >
      <Typography component="span" variant="caption" sx={{ color: "text.disabled", flexShrink: 0 }}>
        {label}
      </Typography>
      <Typography
        component="span"
        variant="caption"
        noWrap={!wide}
        sx={{
          minWidth: 0,
          color: mono ? "primary.light" : "text.primary",
          fontFamily: mono ? "monospace" : undefined,
          whiteSpace: wide ? "pre-wrap" : undefined,
          overflowWrap: wide ? "anywhere" : undefined,
        }}
      >
        {value}
      </Typography>
      {action}
    </Box>
  );
}

function StatusChip({ state }: { state: ProcessState }) {
  const labels: Record<ProcessState["status"], string> = {
    stopped: "\u5df2\u505c\u6b62",
    starting: "\u542f\u52a8\u4e2d",
    running: "\u8fd0\u884c\u4e2d",
    stopping: "\u505c\u6b62\u4e2d",
    exited: state.exitCode === null ? "\u5df2\u9000\u51fa" : `\u5df2\u9000\u51fa (${state.exitCode})`,
    failed: "\u542f\u52a8\u5931\u8d25",
    external: "\u5916\u90e8\u8fd0\u884c",
  };
  const colors: Record<ProcessState["status"], "default" | "success" | "warning" | "error" | "info"> = {
    stopped: "default",
    starting: "info",
    running: "success",
    stopping: "warning",
    exited: "default",
    failed: "error",
    external: "warning",
  };
  return <Chip size="small" label={labels[state.status]} color={colors[state.status]} />;
}