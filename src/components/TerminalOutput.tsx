import {
  ClearAll,
  ContentCopy,
  KeyboardDoubleArrowDown,
  Search,
} from "@mui/icons-material";
import {
  Box,
  Chip,
  FormControlLabel,
  IconButton,
  InputAdornment,
  Switch,
  TextField,
  Tooltip,
  Typography,
} from "@mui/material";
import { useVirtualizer } from "@tanstack/react-virtual";
import { memo, useDeferredValue, useEffect, useMemo, useRef, useState } from "react";

import type { LogEntry, LogStream } from "../types";

const ansiPattern = new RegExp("[\\u001B\\u009B][[\\]()#;?]*(?:(?:(?:[a-zA-Z\\d]*(?:;[-a-zA-Z\\d\\/#&.:=?%@~_]+)*)?\\u0007)|(?:(?:\\d{1,4}(?:[;:]\\d{0,4})*)?[\\dA-PR-TZcf-nq-uy=><~]))", "g");

const TEXT = {
  search: "\u641c\u7d22\u7ec8\u7aef\u8f93\u51fa",
  matches: "\u6761\u5339\u914d",
  copyAll: "\u590d\u5236\u5168\u90e8",
  clear: "\u6e05\u5c4f",
  disableAutoScroll: "\u5173\u95ed\u81ea\u52a8\u6eda\u52a8",
  enableAutoScroll: "\u5f00\u542f\u81ea\u52a8\u6eda\u52a8",
  saveLogs: "\u4fdd\u5b58\u65e5\u5fd7",
  loading: "\u6b63\u5728\u52a0\u8f7d\u7ec8\u7aef\u8f93\u51fa...",
  waiting: "\u7b49\u5f85\u8f93\u51fa...",
  empty: "\u7ec8\u7aef\u8f93\u51fa\u5c06\u5728\u6b64\u663e\u793a",
};

interface Props {
  logs: LogEntry[];
  loading?: boolean;
  enableLogging: boolean;
  isRunning: boolean;
  onToggleLogging: (enabled: boolean) => void;
  onClear: () => void;
}

interface ParsedLine {
  time: string;
  level: string;
  message: string;
}

export const TerminalOutput = memo(function TerminalOutput({
  logs,
  loading = false,
  enableLogging,
  isRunning,
  onToggleLogging,
  onClear,
}: Props) {
  const [search, setSearch] = useState("");
  const [autoScroll, setAutoScroll] = useState(true);
  const containerRef = useRef<HTMLDivElement>(null);
  const deferredSearch = useDeferredValue(search);
  const filtered = useMemo(() => {
    const keyword = deferredSearch.trim().toLowerCase();
    return keyword
      ? logs.filter((entry) => stripAnsi(entry.text).toLowerCase().includes(keyword))
      : logs;
  }, [deferredSearch, logs]);
  const virtualizer = useVirtualizer({
    count: filtered.length,
    getScrollElement: () => containerRef.current,
    estimateSize: () => 30,
    getItemKey: (index) => filtered[index]?.sequence ?? index,
    overscan: 24,
  });

  useEffect(() => {
    if (autoScroll && filtered.length > 0) {
      virtualizer.scrollToIndex(filtered.length - 1, { align: "end" });
    }
  }, [autoScroll, filtered.length, virtualizer]);

  const copyAll = async () => {
    await navigator.clipboard.writeText(logs.map((entry) => stripAnsi(entry.text)).join("\n"));
  };

  return (
    <Box sx={{ display: "flex", flexDirection: "column", flex: 1, minHeight: 260, gap: 1 }}>
      <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
        <TextField
          size="small"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder={TEXT.search}
          sx={{ width: 324, maxWidth: "100%" }}
          slotProps={{
            input: {
              startAdornment: (
                <InputAdornment position="start">
                  <Search fontSize="small" />
                </InputAdornment>
              ),
            },
          }}
        />
        {search && <Chip size="small" label={`${filtered.length} ${TEXT.matches}`} color={filtered.length ? "primary" : "default"} />}
        <Box sx={{ flex: 1 }} />
        <Tooltip title={TEXT.copyAll}>
          <span>
            <IconButton size="small" disabled={!logs.length} onClick={() => void copyAll()}>
              <ContentCopy fontSize="small" />
            </IconButton>
          </span>
        </Tooltip>
        <Tooltip title={TEXT.clear}>
          <span>
            <IconButton size="small" disabled={!logs.length} onClick={onClear}>
              <ClearAll fontSize="small" />
            </IconButton>
          </span>
        </Tooltip>
        <Tooltip title={autoScroll ? TEXT.disableAutoScroll : TEXT.enableAutoScroll}>
          <IconButton size="small" color={autoScroll ? "primary" : "default"} onClick={() => setAutoScroll((value) => !value)}>
            <KeyboardDoubleArrowDown fontSize="small" />
          </IconButton>
        </Tooltip>
        <FormControlLabel
          sx={{ m: 0, ml: 0.5, whiteSpace: "nowrap" }}
          control={<Switch size="small" checked={enableLogging} onChange={(event) => onToggleLogging(event.target.checked)} />}
          label={TEXT.saveLogs}
        />
      </Box>

      <Box
        ref={containerRef}
        sx={{
          position: "relative",
          flex: 1,
          minHeight: 220,
          overflow: "auto",
          border: 1,
          borderColor: "divider",
          borderRadius: 1,
          bgcolor: "#070910",
          fontFamily: '"Cascadia Mono", Consolas, "SFMono-Regular", monospace',
          scrollbarGutter: "stable",
        }}
      >
        {filtered.length === 0 ? (
          <Typography variant="body2" sx={{ color: "text.disabled", textAlign: "center", py: 8 }}>
            {loading ? TEXT.loading : isRunning ? TEXT.waiting : TEXT.empty}
          </Typography>
        ) : (
          <Box sx={{ height: virtualizer.getTotalSize(), position: "relative", width: "100%" }}>
            {virtualizer.getVirtualItems().map((item) => {
              const entry = filtered[item.index];
              const parsed = parseLogLine(stripAnsi(entry.text));
              return (
                <Box
                  key={entry.sequence}
                  data-index={item.index}
                  ref={virtualizer.measureElement}
                  className="terminal-line"
                  sx={{
                    position: "absolute",
                    top: 0,
                    left: 0,
                    width: "100%",
                    minHeight: item.size,
                    transform: `translateY(${item.start}px)`,
                    display: "grid",
                    gridTemplateColumns: parsed.time ? "76px 62px minmax(0, 1fr)" : "minmax(0, 1fr)",
                    columnGap: 1.25,
                    px: 1.5,
                    py: 0.45,
                    fontSize: 13,
                    lineHeight: 1.45,
                    borderBottom: "1px solid rgba(255,255,255,0.035)",
                    color: streamColor(entry.stream),
                    "&:hover": { bgcolor: "rgba(255,255,255,0.04)" },
                  }}
                >
                  {parsed.time && (
                    <Box component="span" sx={{ color: "text.disabled", fontVariantNumeric: "tabular-nums", whiteSpace: "nowrap" }}>
                      {parsed.time}
                    </Box>
                  )}
                  {parsed.level && (
                    <Box component="span" sx={{ color: levelColor(parsed.level, entry.stream), fontWeight: 700, whiteSpace: "nowrap" }}>
                      {parsed.level}
                    </Box>
                  )}
                  <Box
                    component="span"
                    sx={{
                      minWidth: 0,
                      whiteSpace: "pre-wrap",
                      overflowWrap: "anywhere",
                      color: entry.stream === "stderr" ? "error.light" : "inherit",
                    }}
                  >
                    {parsed.message}
                  </Box>
                </Box>
              );
            })}
          </Box>
        )}
      </Box>
    </Box>
  );
});

function parseLogLine(text: string): ParsedLine {
  const normalized = text.replace(/\r\n/g, "\n");
  const match = /^(\d{2}:\d{2}:\d{2})\s+([A-Z]+)\s+([\s\S]*)$/.exec(normalized);
  if (!match) return { time: "", level: "", message: normalized };
  return { time: match[1], level: match[2], message: match[3] };
}

function stripAnsi(text: string): string {
  return text.replace(ansiPattern, "");
}

function streamColor(stream: LogStream): string {
  if (stream === "stderr") return "error.light";
  if (stream === "system") return "warning.light";
  return "text.primary";
}

function levelColor(level: string, stream: LogStream): string {
  if (stream === "stderr" || level === "ERROR") return "error.light";
  if (level === "WARN" || level === "WARNING") return "warning.light";
  if (level === "OK") return "success.light";
  return "text.disabled";
}