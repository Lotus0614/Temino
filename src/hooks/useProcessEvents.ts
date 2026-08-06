import { useEffect, useRef } from "react";
import type { KeyedMutator } from "swr";

import { subscribeProcessEvents } from "../services/commands";
import type { LogEntry, ProcessEvent, ProcessState } from "../types";

const FLUSH_INTERVAL_MS = 32;
const MAX_BATCH_SIZE = 200;

export function applyProcessStateEvent(
  states: ProcessState[] | undefined,
  event: ProcessEvent,
): ProcessState[] | undefined {
  if (event.type !== "stateChanged") return states;
  const next = [...(states ?? [])];
  const summary = { ...event.payload, recentLogs: [] };
  const index = next.findIndex((state) => state.id === summary.id);
  if (index >= 0) next[index] = summary;
  else next.push(summary);
  return next;
}

export function useProcessEvents(
  mutate: KeyedMutator<ProcessState[]>,
  selectedId: string | null,
  onLogs: (appId: string, entries: LogEntry[]) => void,
) {
  const selectedIdRef = useRef(selectedId);
  const onLogsRef = useRef(onLogs);

  useEffect(() => {
    selectedIdRef.current = selectedId;
  }, [selectedId]);

  useEffect(() => {
    onLogsRef.current = onLogs;
  }, [onLogs]);

  useEffect(() => {
    let dispose: (() => void) | undefined;
    let mounted = true;
    let timer: number | undefined;
    let pendingAppId: string | null = null;
    let pendingEntries: LogEntry[] = [];

    const flush = () => {
      if (timer !== undefined) window.clearTimeout(timer);
      timer = undefined;
      const appId = pendingAppId;
      const entries = pendingEntries;
      pendingAppId = null;
      pendingEntries = [];
      if (appId && entries.length && selectedIdRef.current === appId) {
        onLogsRef.current(appId, entries);
      }
    };

    subscribeProcessEvents((event) => {
      if (event.type === "stateChanged") {
        void mutate((states) => applyProcessStateEvent(states, event), { revalidate: false });
        return;
      }
      if (event.payload.appId !== selectedIdRef.current) return;

      if (pendingAppId && pendingAppId !== event.payload.appId) flush();
      pendingAppId = event.payload.appId;
      const entry = event.payload.entry;
      if (entry.replaceLast) {
        const index = findLastPendingStreamIndex(pendingEntries, entry.stream);
        if (index >= 0) {
          pendingEntries[index] = {
            ...entry,
            replaceLast: pendingEntries[index].replaceLast,
          };
        } else {
          pendingEntries.push(entry);
        }
      } else {
        pendingEntries.push(entry);
      }
      if (pendingEntries.length >= MAX_BATCH_SIZE) flush();
      else if (timer === undefined) timer = window.setTimeout(flush, FLUSH_INTERVAL_MS);
    }).then((unsubscribe) => {
      if (mounted) dispose = unsubscribe;
      else unsubscribe();
    });

    return () => {
      mounted = false;
      if (timer !== undefined) window.clearTimeout(timer);
      dispose?.();
    };
  }, [mutate]);
}

function findLastPendingStreamIndex(
  entries: LogEntry[],
  stream: LogEntry["stream"],
): number {
  for (let index = entries.length - 1; index >= 0; index -= 1) {
    if (entries[index].stream === stream) return index;
  }
  return -1;
}
