import { Channel, invoke } from "@tauri-apps/api/core";

import type {
  AppConfig,
  CommandError,
  KillPortResult,
  LogEntry,
  ProcessEvent,
  ProcessState,
} from "../types";

async function command<T>(name: string, args?: Record<string, unknown>): Promise<T> {
  try {
    return await invoke<T>(name, args);
  } catch (error) {
    if (typeof error === "object" && error !== null && "message" in error) {
      throw error as CommandError;
    }
    throw { code: "UNKNOWN", message: String(error) } satisfies CommandError;
  }
}

export const listApps = () => command<AppConfig[]>("list_apps");
export const saveApp = (app: AppConfig) => command<AppConfig>("save_app", { app });
export const deleteApp = (id: string) => command<void>("delete_app", { id });
export const startApp = (id: string) => command<ProcessState>("start_app", { id });
export const stopApp = (id: string) => command<void>("stop_app", { id });
export const stopAllApps = () => command<void>("stop_all_apps");
export const getProcessStates = () => command<ProcessState[]>("get_process_states");
export const getProcessLogs = (id: string) => command<LogEntry[]>("get_process_logs", { id });
export const clearProcessLogs = (id: string) =>
  command<ProcessState>("clear_process_logs", { id });
export const setAppLogging = (id: string, enabled: boolean) =>
  command<AppConfig>("set_app_logging", { id, enabled });
export const killPort = (port: string) => command<KillPortResult>("kill_port", { port });
export const openAppFolder = (id: string) => command<void>("open_app_folder", { id });
export const openAppUrl = (id: string) => command<void>("open_app_url", { id });

export async function subscribeProcessEvents(
  onEvent: (event: ProcessEvent) => void,
): Promise<() => void> {
  let active = true;
  const channel = new Channel<ProcessEvent>();
  channel.onmessage = (event) => {
    if (active) onEvent(event);
  };
  await command<void>("subscribe_process_events", { channel });
  return () => {
    active = false;
    channel.onmessage = () => undefined;
  };
}
