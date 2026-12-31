import { darkTheme, lightTheme } from "naive-ui";
import type { GlobalThemeOverrides } from "naive-ui";

export const BRAND = "#409EFF";
export const GOOD = "#67c23a";
export const WARN = "#e6a23c";
export const DANGER = "#f56c6c";

function overrides(dark: boolean): GlobalThemeOverrides {
  return {
    common: {
      primaryColor: BRAND,
      primaryColorHover: "#66b1ff",
      primaryColorPressed: "#337ecc",
      primaryColorSuppl: "#337ecc",
      successColor: GOOD,
      warningColor: WARN,
      errorColor: DANGER,
      bodyColor: dark ? "#0d1117" : "#f0f2f5",
      cardColor: dark ? "#161b2e" : "#ffffff",
      modalColor: dark ? "#161b2e" : "#ffffff",
      popoverColor: dark ? "#161b2e" : "#ffffff",
      borderColor: dark ? "#30363d" : "#e4e7ed",
      inputColor: dark ? "rgba(22, 32, 54, 0.8)" : "rgba(255, 255, 255, 0.86)",
      borderRadius: "8px",
      fontSize: "13px",
    },
    Card: { borderRadius: "8px", paddingLarge: "20px" },
    Button: { borderRadiusMedium: "6px", fontWeightStrong: "600" },
    Input: { borderRadius: "6px" },
  };
}

export type ThemeMode = "dark" | "light";

export function initialTheme(): ThemeMode {
  const saved = localStorage.getItem("dark-mode");
  if (saved === "dark" || saved === "light") {
    applyTheme(saved);
    return saved;
  }
  // 手机端首启默认浅色，桌面端跟随系统
  const mode: ThemeMode =
    window.innerWidth <= 768
      ? "light"
      : window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  applyTheme(mode);
  return mode;
}

export function applyTheme(mode: ThemeMode) {
  document.documentElement.classList.toggle("dark", mode === "dark");
}

export function naiveThemeOf(mode: ThemeMode) {
  return mode === "dark" ? darkTheme : lightTheme;
}

export function themeOverridesOf(mode: ThemeMode) {
  return overrides(mode === "dark");
}
