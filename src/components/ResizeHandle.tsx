import { Box } from "@mui/material";
import { getCurrentWindow } from "@tauri-apps/api/window";

const appWindow = getCurrentWindow();

type ResizeDirection =
  | "East"
  | "North"
  | "NorthEast"
  | "NorthWest"
  | "South"
  | "SouthEast"
  | "SouthWest"
  | "West";

const handles: Array<{
  direction: ResizeDirection;
  sx: Record<string, string | number>;
}> = [
  { direction: "North", sx: { top: 0, left: 8, right: 8, height: 5, cursor: "ns-resize" } },
  { direction: "South", sx: { bottom: 0, left: 8, right: 8, height: 5, cursor: "ns-resize" } },
  { direction: "West", sx: { left: 0, top: 8, bottom: 8, width: 5, cursor: "ew-resize" } },
  { direction: "East", sx: { right: 0, top: 8, bottom: 8, width: 5, cursor: "ew-resize" } },
  { direction: "NorthWest", sx: { top: 0, left: 0, width: 9, height: 9, cursor: "nwse-resize" } },
  { direction: "NorthEast", sx: { top: 0, right: 0, width: 9, height: 9, cursor: "nesw-resize" } },
  { direction: "SouthWest", sx: { bottom: 0, left: 0, width: 9, height: 9, cursor: "nesw-resize" } },
  { direction: "SouthEast", sx: { bottom: 0, right: 0, width: 9, height: 9, cursor: "nwse-resize" } },
];

export function ResizeHandle() {
  return (
    <>
      {handles.map(({ direction, sx }) => (
        <Box
          key={direction}
          onMouseDown={(event) => {
            if (event.button === 0) void appWindow.startResizeDragging(direction);
          }}
          sx={{ position: "fixed", zIndex: 2000, ...sx }}
        />
      ))}
    </>
  );
}