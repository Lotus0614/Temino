import { Close, CropSquare, Remove } from "@mui/icons-material";
import { Box, FormControlLabel, IconButton, Switch, Tooltip, Typography } from "@mui/material";
import { getCurrentWindow } from "@tauri-apps/api/window";
import type { ReactNode } from "react";

const appWindow = getCurrentWindow();

const TEXT = {
  appName: "Temino",
  autostart: "\u5f00\u673a\u81ea\u542f",
  autostartTooltip: "\u767b\u5f55\u7cfb\u7edf\u540e\u9759\u9ed8\u542f\u52a8\u5230\u6258\u76d8",
  minimize: "\u6700\u5c0f\u5316",
  maximize: "\u6700\u5927\u5316/\u8fd8\u539f",
  close: "\u9690\u85cf\u5230\u6258\u76d8",
};

interface Props {
  autostartEnabled: boolean;
  autostartLoading: boolean;
  onToggleAutostart: (enabled: boolean) => void;
}

export function TitleBar({ autostartEnabled, autostartLoading, onToggleAutostart }: Props) {
  return (
    <Box
      data-tauri-drag-region
      sx={{
        height: 38,
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        pl: 1.5,
        bgcolor: "rgba(9,11,18,0.94)",
        borderBottom: 1,
        borderColor: "divider",
        userSelect: "none",
        flexShrink: 0,
      }}
    >
      <Box data-tauri-drag-region sx={{ display: "flex", alignItems: "center", gap: 1.5 }}>
        <Typography data-tauri-drag-region variant="body2" sx={{ fontWeight: 700, color: "text.secondary" }}>
          {TEXT.appName}
        </Typography>
        <Tooltip title={TEXT.autostartTooltip}>
          <FormControlLabel
            sx={{ m: 0, color: "text.secondary", "& .MuiFormControlLabel-label": { fontSize: 12 } }}
            control={
              <Switch
                size="small"
                checked={autostartEnabled}
                disabled={autostartLoading}
                onChange={(event) => onToggleAutostart(event.target.checked)}
              />
            }
            label={TEXT.autostart}
          />
        </Tooltip>
      </Box>
      <Box sx={{ display: "flex", alignSelf: "stretch" }}>
        <WindowButton label={TEXT.minimize} onClick={() => appWindow.minimize()}>
          <Remove fontSize="small" />
        </WindowButton>
        <WindowButton label={TEXT.maximize} onClick={() => appWindow.toggleMaximize()}>
          <CropSquare sx={{ fontSize: 15 }} />
        </WindowButton>
        <WindowButton label={TEXT.close} danger onClick={() => appWindow.close()}>
          <Close fontSize="small" />
        </WindowButton>
      </Box>
    </Box>
  );
}

function WindowButton({
  children,
  label,
  danger = false,
  onClick,
}: {
  children: ReactNode;
  label: string;
  danger?: boolean;
  onClick: () => Promise<void>;
}) {
  return (
    <IconButton
      aria-label={label}
      title={label}
      onClick={() => void onClick()}
      sx={{
        width: 44,
        borderRadius: 0,
        color: "text.secondary",
        "&:hover": danger
          ? { bgcolor: "error.main", color: "common.white" }
          : { bgcolor: "action.hover", color: "text.primary" },
      }}
    >
      {children}
    </IconButton>
  );
}