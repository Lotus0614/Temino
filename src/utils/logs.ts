import type { LogEntry } from "../types";

export const MAX_UI_LOG_LINES = 10_000;

export function applyLogEntries(current: LogEntry[], incoming: LogEntry[]): LogEntry[] {
  const logs = [...current];
  for (const entry of incoming) {
    if (entry.replaceLast) {
      const index = findLastStreamIndex(logs, entry.stream);
      if (index >= 0) {
        logs[index] = entry;
        continue;
      }
    }
    logs.push(entry);
  }
  return logs.length > MAX_UI_LOG_LINES ? logs.slice(-MAX_UI_LOG_LINES) : logs;
}

export function mergeLogSnapshot(snapshot: LogEntry[], pending: LogEntry[]): LogEntry[] {
  const latestSnapshotSequence = snapshot.reduce(
    (latest, entry) => Math.max(latest, entry.sequence),
    -1,
  );
  return applyLogEntries(
    snapshot,
    pending.filter((entry) => entry.sequence > latestSnapshotSequence),
  );
}

function findLastStreamIndex(logs: LogEntry[], stream: LogEntry["stream"]): number {
  for (let index = logs.length - 1; index >= 0; index -= 1) {
    if (logs[index].stream === stream) return index;
  }
  return -1;
}
