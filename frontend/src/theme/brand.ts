export interface ClientBrand {
  name?: string
  tagline?: string
  version?: string
  primary?: string
  title?: string
  favicon?: string
  footer?: string
  theme_color?: string
  custom_css?: string
}

function normalizeImageSrc(src: string): string {
  const s = String(src || "").trim();
  if (s.startsWith("<svg") || s.startsWith("<?xml")) {
    return "data:image/svg+xml;charset=utf-8," + encodeURIComponent(s);
  }
  return s;
}

export function applyBrand(b: ClientBrand) {
  if (!b) return;
  if (b.title || b.name) document.title = b.title || b.name || "RemLink";

  const href = normalizeImageSrc(b.favicon || "");
  if (href) {
    let link = document.querySelector<HTMLLinkElement>("link[rel='icon']:not([media])");
    if (!link) {
      link = document.createElement("link");
      link.rel = "icon";
      document.head.appendChild(link);
    }
    link.href = href;
  }

  const primary = b.theme_color || b.primary;
  if (primary && /^#[0-9a-fA-F]{6}$/.test(primary)) {
    document.documentElement.style.setProperty("--color-primary", primary);
  }

  const old = document.getElementById("portal-custom-css");
  if (old) old.remove();
  if (b.custom_css) {
    const style = document.createElement("style");
    style.id = "portal-custom-css";
    style.textContent = b.custom_css;
    document.head.appendChild(style);
  }
}
