import { Add, DeleteOutlined, EditOutlined, PlayArrow, Stop } from "@mui/icons-material";
import {
  Box,
  Button,
  Chip,
  IconButton,
  List,
  ListItemButton,
  Tooltip,
  Typography,
} from "@mui/material";
import type { ReactNode } from "react";

import type { AppConfig, ProcessState } from "../types";

const TEXT = {
  newApp: "\u65b0\u5efa\u5e94\u7528",
  noApps: "\u6682\u65e0\u5e94\u7528",
  external: "\u5916\u90e8",
  start: "\u542f\u52a8",
  stop: "\u505c\u6b62",
  edit: "\u7f16\u8f91",
  delete: "\u5220\u9664",
};

interface Props {
  apps: AppConfig[];
  states: Map<string, ProcessState>;
  selectedId: string | null;
  onSelect: (id: string) => void;
  onAdd: () => void;
  onEdit: (app: AppConfig) => void;
  onDelete: (id: string) => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
}

export function AppList(props: Props) {
  return (
    <Box
      sx={{
        width: 292,
        flexShrink: 0,
        display: "flex",
        flexDirection: "column",
        borderRight: 1,
        borderColor: "divider",
        bgcolor: "background.paper",
      }}
    >
      <Box sx={{ p: 1.5, borderBottom: 1, borderColor: "divider" }}>
        <Button fullWidth variant="contained" startIcon={<Add />} onClick={props.onAdd}>
          {TEXT.newApp}
        </Button>
      </Box>
      <List dense disablePadding sx={{ p: 1, overflow: "auto", flex: 1 }}>
        {props.apps.length === 0 ? (
          <Typography variant="body2" sx={{ color: "text.disabled", textAlign: "center", py: 6 }}>
            {TEXT.noApps}
          </Typography>
        ) : (
          props.apps.map((app) => {
            const state = props.states.get(app.id);
            const running = state?.status === "running" || state?.status === "starting";
            const stopping = state?.status === "stopping";
            const external = state?.status === "external";
            const selected = props.selectedId === app.id;
            return (
              <ListItemButton
                key={app.id}
                selected={selected}
                onClick={() => props.onSelect(app.id)}
                sx={{
                  mb: 0.5,
                  px: 1.25,
                  py: 0.9,
                  minHeight: 48,
                  borderRadius: 1,
                  display: "flex",
                  alignItems: "center",
                  gap: 1,
                  "&.Mui-selected": {
                    bgcolor: "rgba(139,124,246,0.18)",
                  },
                  "&.Mui-selected:hover": {
                    bgcolor: "rgba(139,124,246,0.24)",
                  },
                  "& .app-actions": {
                    opacity: selected ? 1 : 0,
                    pointerEvents: selected ? "auto" : "none",
                    transition: "opacity 120ms ease",
                  },
                  "&:hover .app-actions": {
                    opacity: 1,
                    pointerEvents: "auto",
                  },
                }}
              >
                <Tooltip title={state?.status ?? "stopped"}>
                  <Box
                    component="span"
                    sx={{
                      width: 8,
                      height: 8,
                      borderRadius: "50%",
                      bgcolor: external ? "warning.main" : running ? "success.main" : "text.disabled",
                      flexShrink: 0,
                    }}
                  />
                </Tooltip>
                <Box sx={{ minWidth: 0, flex: 1 }}>
                  <Typography variant="body2" noWrap sx={{ fontWeight: 700 }}>
                    {app.name}
                  </Typography>
                </Box>
                {external && <Chip size="small" color="warning" label={TEXT.external} />}
                <Box className="app-actions" sx={{ display: "flex", alignItems: "center", gap: 0.25, flexShrink: 0 }}>
                  {running || stopping ? (
                    <Action title={TEXT.stop} color="error" onClick={() => props.onStop(app.id)} disabled={stopping}>
                      <Stop sx={{ fontSize: 17 }} />
                    </Action>
                  ) : (
                    <Action title={TEXT.start} color="success" onClick={() => props.onStart(app.id)} disabled={external}>
                      <PlayArrow sx={{ fontSize: 18 }} />
                    </Action>
                  )}
                  <Action title={TEXT.edit} onClick={() => props.onEdit(app)}>
                    <EditOutlined sx={{ fontSize: 17 }} />
                  </Action>
                  <Action title={TEXT.delete} onClick={() => props.onDelete(app.id)}>
                    <DeleteOutlined sx={{ fontSize: 17 }} />
                  </Action>
                </Box>
              </ListItemButton>
            );
          })
        )}
      </List>
    </Box>
  );
}

function Action({
  children,
  title,
  color = "default",
  disabled = false,
  onClick,
}: {
  children: ReactNode;
  title: string;
  color?: "default" | "error" | "success";
  disabled?: boolean;
  onClick: () => void;
}) {
  return (
    <Tooltip title={title}>
      <span>
        <IconButton
          size="small"
          color={color}
          disabled={disabled}
          sx={{ width: 28, height: 28 }}
          onClick={(event) => {
            event.stopPropagation();
            onClick();
          }}
        >
          {children}
        </IconButton>
      </span>
    </Tooltip>
  );
}