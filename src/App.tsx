import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Snackbar,
  Typography,
} from "@mui/material";
import { startTransition, useCallback, useEffect, useMemo, useState } from "react";
import useSWR from "swr";

import { AddAppDialog } from "./components/AddAppDialog";
import { AppDetail } from "./components/AppDetail";
import { AppList } from "./components/AppList";
import { ResizeHandle } from "./components/ResizeHandle";
import { TitleBar } from "./components/TitleBar";
import { useProcessEvents } from "./hooks/useProcessEvents";
import { getAutostartEnabled, setAutostartEnabled } from "./services/autostart";
import {
  clearProcessLogs,
  deleteApp,
  getProcessLogs,
  getProcessStates,
  killPort,
  openAppFolder,
  openAppUrl,
  listApps,
  saveApp,
  setAppLogging,
  startApp,
  stopApp,
} from "./services/commands";
import type { AppConfig, CommandError, LogEntry, ProcessState } from "./types";
import { applyLogEntries, mergeLogSnapshot } from "./utils/logs";

export default function App() {
  const { data: apps = [], mutate: mutateApps, isLoading: appsLoading } = useSWR("apps", listApps);
  const { data: states = [], mutate: mutateStates } = useSWR("process-states", getProcessStates);
  const {
    data: autostartEnabled = false,
    mutate: mutateAutostart,
    isLoading: autostartLoading,
  } = useSWR("autostart", getAutostartEnabled);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [logView, setLogView] = useState<{ appId: string | null; logs: LogEntry[] }>({
    appId: null,
    logs: [],
  });
  const [loadingLogId, setLoadingLogId] = useState<string | null>(null);
  const [autostartChanging, setAutostartChanging] = useState(false);
  const [editing, setEditing] = useState<AppConfig | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [deleteId, setDeleteId] = useState<string | null>(null);
  const [toast, setToast] = useState<{ severity: "success" | "error" | "warning"; message: string } | null>(null);

  const appendSelectedLogs = useCallback((appId: string, entries: LogEntry[]) => {
    startTransition(() => {
      setLogView((current) => {
        if (current.appId !== appId) return current;
        return { appId, logs: applyLogEntries(current.logs, entries) };
      });
    });
  }, []);

  useProcessEvents(mutateStates, selectedId, appendSelectedLogs);

  useEffect(() => {
    if (!selectedId && apps[0]) setSelectedId(apps[0].id);
    if (selectedId && !apps.some((app) => app.id === selectedId)) setSelectedId(apps[0]?.id ?? null);
  }, [apps, selectedId]);

  useEffect(() => {
    const appId = selectedId;
    let active = true;
    setLogView({ appId, logs: [] });
    setLoadingLogId(appId);
    if (!appId) return () => undefined;

    getProcessLogs(appId)
      .then((snapshot) => {
        if (!active) return;
        startTransition(() => {
          setLogView((current) => {
            if (current.appId !== appId) return current;
            return { appId, logs: mergeLogSnapshot(snapshot, current.logs) };
          });
        });
      })
      .catch((error: unknown) => {
        if (!active) return;
        const commandError = error as Partial<CommandError>;
        setToast({ severity: "error", message: commandError.message ?? String(error) });
      })
      .finally(() => {
        if (active) setLoadingLogId(null);
      });

    return () => {
      active = false;
    };
  }, [selectedId]);

  const stateMap = useMemo(() => new Map(states.map((state) => [state.id, state])), [states]);
  const selectedApp = apps.find((app) => app.id === selectedId) ?? null;
  const selectedState = selectedApp
    ? stateMap.get(selectedApp.id) ?? stoppedState(selectedApp.id)
    : null;

  const report = (error: unknown) => {
    const commandError = error as Partial<CommandError>;
    setToast({ severity: "error", message: commandError.message ?? String(error) });
  };

  const handleSave = async (app: AppConfig) => {
    try {
      await saveApp(app);
      await mutateApps();
      await mutateStates();
      setSelectedId(app.id);
      setDialogOpen(false);
      setEditing(null);
      setToast({ severity: "success", message: "App configuration saved" });
    } catch (error) {
      report(error);
      throw error;
    }
  };

  const handleStart = async (id: string) => {
    try {
      await startApp(id);
      await mutateStates();
    } catch (error) {
      report(error);
    }
  };

  const handleStop = async (id: string) => {
    try {
      await stopApp(id);
    } catch (error) {
      report(error);
    }
  };

  const handleDelete = async () => {
    if (!deleteId) return;
    try {
      await deleteApp(deleteId);
      await Promise.all([mutateApps(), mutateStates()]);
      setDeleteId(null);
      setToast({ severity: "success", message: "App deleted" });
    } catch (error) {
      report(error);
    }
  };

  const handleLogging = async (enabled: boolean) => {
    if (!selectedApp) return;
    try {
      const updated = await setAppLogging(selectedApp.id, enabled);
      await mutateApps((current) => current?.map((app) => (app.id === updated.id ? updated : app)), {
        revalidate: false,
      });
    } catch (error) {
      report(error);
    }
  };

  const handleClearLogs = async () => {
    if (!selectedApp) return;
    try {
      const state = await clearProcessLogs(selectedApp.id);
      await mutateStates((current) => replaceState(current, state), { revalidate: false });
      setLogView((current) =>
        current.appId === selectedApp.id ? { appId: selectedApp.id, logs: [] } : current,
      );
    } catch (error) {
      report(error);
    }
  };

  const handleAutostart = async (enabled: boolean) => {
    setAutostartChanging(true);
    try {
      const actual = await setAutostartEnabled(enabled);
      await mutateAutostart(actual, { revalidate: false });
      setToast({ severity: "success", message: actual ? "Autostart enabled" : "Autostart disabled" });
    } catch (error) {
      report(error);
    } finally {
      setAutostartChanging(false);
    }
  };

  const handleKillPort = async () => {
    if (!selectedApp?.port) return;
    if (!window.confirm(`Kill process occupying port ${selectedApp.port}?`)) return;
    try {
      const result = await killPort(selectedApp.port);
      setToast({ severity: result.success ? "success" : "warning", message: result.message });
      await mutateStates();
    } catch (error) {
      report(error);
    }
  };

  const handleOpenFolder = async (id: string) => {
    try {
      await openAppFolder(id);
    } catch (error) {
      report(error);
    }
  };

  const handleOpenBrowser = async (id: string) => {
    try {
      await openAppUrl(id);
    } catch (error) {
      report(error);
    }
  };
  return (
    <Box sx={{ height: "100%", display: "flex", flexDirection: "column", bgcolor: "background.default" }}>
      <ResizeHandle />
      <TitleBar
        autostartEnabled={autostartEnabled}
        autostartLoading={autostartLoading || autostartChanging}
        onToggleAutostart={(enabled) => void handleAutostart(enabled)}
      />
      <Box sx={{ flex: 1, minHeight: 0, display: "flex" }}>
        <AppList
          apps={apps}
          states={stateMap}
          selectedId={selectedId}
          onSelect={setSelectedId}
          onAdd={() => {
            setEditing(null);
            setDialogOpen(true);
          }}
          onEdit={(app) => {
            setEditing(app);
            setDialogOpen(true);
          }}
          onDelete={setDeleteId}
          onStart={(id) => void handleStart(id)}
          onStop={(id) => void handleStop(id)}
        />
        {appsLoading ? (
          <Box sx={{ flex: 1, display: "grid", placeItems: "center" }}>
            <CircularProgress />
          </Box>
        ) : selectedApp && selectedState ? (
          <AppDetail
            app={selectedApp}
            state={selectedState}
            logs={logView.appId === selectedApp.id ? logView.logs : []}
            logsLoading={loadingLogId === selectedApp.id}
            onStart={() => void handleStart(selectedApp.id)}
            onStop={() => void handleStop(selectedApp.id)}
            onEdit={() => {
              setEditing(selectedApp);
              setDialogOpen(true);
            }}
            onKillPort={() => void handleKillPort()}
            onOpenFolder={() => void handleOpenFolder(selectedApp.id)}
            onOpenBrowser={() => void handleOpenBrowser(selectedApp.id)}
            onToggleLogging={(enabled) => void handleLogging(enabled)}
            onClearLogs={() => void handleClearLogs()}
          />
        ) : (
          <Box sx={{ flex: 1, display: "grid", placeItems: "center" }}>
            <Typography color="text.disabled">Select or create an app to get started</Typography>
          </Box>
        )}
      </Box>

      <AddAppDialog
        open={dialogOpen}
        app={editing}
        onClose={() => {
          setDialogOpen(false);
          setEditing(null);
        }}
        onSave={handleSave}
      />

      <Dialog open={Boolean(deleteId)} onClose={() => setDeleteId(null)}>
        <DialogTitle>Confirm delete</DialogTitle>
        <DialogContent>
          <Typography>Deleting the app configuration will stop processes started by the current Temino session.</Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteId(null)}>Cancel</Button>
          <Button color="error" variant="contained" onClick={() => void handleDelete()}>
            Delete
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar open={Boolean(toast)} autoHideDuration={4000} onClose={() => setToast(null)}>
        {toast ? <Alert severity={toast.severity} onClose={() => setToast(null)}>{toast.message}</Alert> : undefined}
      </Snackbar>
    </Box>
  );
}

function stoppedState(id: string): ProcessState {
  return {
    id,
    status: "stopped",
    pid: null,
    startedAt: null,
    exitCode: null,
    error: null,
    recentLogs: [],
  };
}

function replaceState(states: ProcessState[] | undefined, state: ProcessState): ProcessState[] {
  const next = [...(states ?? [])];
  const index = next.findIndex((item) => item.id === state.id);
  if (index >= 0) next[index] = state;
  else next.push(state);
  return next;
}
