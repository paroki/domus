---
name: Domus
description: Administrasi Paroki Digital — calm, tactile, and age-inclusive design system grounded in the Digital Sacristy metaphor.
colors:
  primary: "#1f4d3a"
  on-primary: "#ffffff"
  accent: "#8a5f12"
  terracotta-primary: "#b4492e"
  danger: "#a8342a"
  on-danger: "#ffffff"
  canvas: "#f3f5f1"
  surface: "#ffffff"
  surface-2: "#e9eee7"
  fg: "#17211c"
  muted: "#55645c"
  line: "#d9dfd6"
  success-bg: "#dcebe2"
  success-fg: "#17482f"
  warning-bg: "#f6e6c4"
  warning-fg: "#6b4a0b"
  danger-bg: "#f3d8d4"
  danger-fg: "#8a2a22"
  neutral-bg: "#e3e7e4"
  neutral-fg: "#3d4a43"
  plate-1: "#1f4d3a"
  plate-2: "#8a5f12"
  plate-3: "#2f6f8f"
  plate-4: "#7a4a8c"
  plate-5: "#5b6670"
  plate-6: "#a0522d"
typography:
  display:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 700
    lineHeight: 1.25
  headline:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.33
  title:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.5
  body:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 600
    lineHeight: 1.33
rounded:
  md: "6px"
  lg: "8px"
  xl: "12px"
  2xl: "16px"
  tile: "18px"
  plate: "20px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  base: "16px"
  lg: "20px"
  xl: "24px"
  2xl: "48px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 20px"
    height: "44px"
  button-outline:
    backgroundColor: "transparent"
    textColor: "{colors.primary}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 20px"
    height: "44px"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.primary}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 20px"
    height: "44px"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 20px"
    height: "44px"
  card-surface:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.fg}"
    rounded: "{rounded.xl}"
    padding: "16px"
  input-field:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.fg}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 14px"
    height: "44px"
  badge-success:
    backgroundColor: "{colors.success-bg}"
    textColor: "{colors.success-fg}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "4px 12px"
  badge-warning:
    backgroundColor: "{colors.warning-bg}"
    textColor: "{colors.warning-fg}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "4px 12px"
  badge-danger:
    backgroundColor: "{colors.danger-bg}"
    textColor: "{colors.danger-fg}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "4px 12px"
  badge-neutral:
    backgroundColor: "{colors.neutral-bg}"
    textColor: "{colors.neutral-fg}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "4px 12px"
---

# Design System: Domus

<!-- impeccable:design-map -->
Name: Domus
Colors: primary: primary #1f4d3a; secondary: accent #8a5f12; tertiary: danger #a8342a; neutral: canvas #f3f5f1; primary: on-primary #ffffff; secondary: terracotta-primary #b4492e (+20 more in the sidecar)
Fonts: IBM Plex Sans (display, headline, title, body, label)
Spacing: xs 4px, sm 8px, md 12px, base 16px, lg 20px, xl 24px, 2xl 48px
Radius: md 6px, lg 8px, xl 12px, 2xl 16px, tile 18px, plate 20px, full 9999px
North Star: "The Digital Sacristy"
Rules:
- The Theme-Tinted Neutral Rule. Never use raw Tailwind gray utilities (`bg-gray-*`, `text-slate-*`, `border-zinc-*`) for core surfaces or text; always route through semantic CSS variables (`bg-canvas`, `bg-surface`, `text-fg`, `text-muted`, `border-line`) so neutrals carry th...
- The Six-Plate Wayfinding Rule. Coloured icon plates (`bg-plate-1`..`bg-plate-6`) belong exclusively on app launcher tiles (`HomePage`) and inductive hub step cards (`InductiveStepCard`) with crisp white icons inside.
- The Anti-Zoom Input Rule. Every `<input>`, `<select>`, and `<textarea>` must render at `16px` (`text-base`) on mobile viewports and step down to `14px` (`sm:text-sm`) on larger screens so iOS Safari never triggers disorienting auto-zoom during form entry.
- The Flat-By-Default Rule. Static cards and form sections at rest use 1px structural borders (`border-line`) on `--surface` without drop shadows.
Elevation:
- Floating Menu & Collapsed Dock: shadow-lg
- Modal Dialog: shadow-xl
- Expanded Agent Sheet: shadow-2xl
Don't:
- Don't apply drop shadows to static cards, form sections, or list items at rest; reserve `shadow-lg`, `shadow-xl`, and `shadow-2xl` strictly for dropdown menus, modals, and the floating Gabriel dock.
- Don't hardcode raw Tailwind palette classes (`bg-white`, `text-gray-500`, `border-slate-200`, `bg-emerald-600`) that break dark mode or clash with the Warm Terracotta theme.
- Don't use the six wayfinding plate colors (`plate-1`..`plate-6`) as full card backgrounds or text colors; keep them strictly on `size-12` or `size-18` icon wells with white icons.
- Don't introduce decorative AI neon gradients, glowing borders, or multi-font pairings that undermine the calm, grounded character of The Digital Sacristy.
Full: .impeccable/design-full.md (read a section when you need its detail)
