import { createTheme } from "@mui/material/styles";

export const theme = createTheme({
  palette: {
    mode: "dark",
    primary: { main: "#8b7cf6" },
    secondary: { main: "#4dd0e1" },
    background: { default: "#090b12", paper: "#121521" },
    success: { main: "#55d6a2" },
    warning: { main: "#ffb86b" },
    error: { main: "#ff6b81" },
  },
  shape: { borderRadius: 10 },
  typography: {
    fontFamily: 'Inter, "Segoe UI", "PingFang SC", sans-serif',
    button: { textTransform: "none", fontWeight: 600 },
  },
  components: {
    MuiCssBaseline: {
      styleOverrides: {
        body: { overflow: "hidden" },
        "*": { boxSizing: "border-box" },
      },
    },
    MuiPaper: {
      styleOverrides: { root: { backgroundImage: "none" } },
    },
  },
});
