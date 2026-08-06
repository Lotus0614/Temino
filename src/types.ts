export type LaunchMode = "shell" | "command";
export type ShellKind = "auto" | "cmd" | "powerShell" | "sh" | "bash" | "zsh";
export type ProcessStatus =
  | "stopped"
  | "starting"
  | "running"
  | "stopping"
  | "exited"
  | "failed"
  | "external";
export type LogStream = "stdout" | "stderr" | "system";

export interface AppConfig {
  id: string;
  name: string;
  script: string;
  workingDir: string;
  files: string[];
  enableLogging: boolean;
  host: string;
  port: string;
  launchMode: LaunchMode;
  executable: string;
  args: string[];
  env: Record<string, string>;
  shell: ShellKind;
}

export interface LogEntry {
  sequence: number;
  timestamp: string;
  stream: LogStream;
  text: string;
  replaceLast: boolean;
}

export interface ProcessState {
  id: string;
  status: ProcessStatus;
  pid: number | null;
  startedAt: string | null;
  exitCode: number | null;
  error: string | null;
  recentLogs: LogEntry[];
}

export type ProcessEvent =
  | { type: "output"; payload: { appId: string; entry: LogEntry } }
  | { type: "stateChanged"; payload: ProcessState };

export interface KillPortResult {
  success: boolean;
  message: string;
  pids: number[];
}

export interface CommandError {
  code: string;
  message: string;
}

export const emptyApp = (): AppConfig => ({
  id: crypto.randomUUID(),
  name: "",
  script: "",
  workingDir: "",
  files: [],
  enableLogging: true,
  host: "localhost",
  port: "",
  launchMode: "shell",
  executable: "",
  args: [],
  env: {},
  shell: "auto",
});
