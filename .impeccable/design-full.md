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
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 700
    lineHeight: 1.25
  headline:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.33
  title:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.5
  body:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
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

## Overview

**Creative North Star: "The Digital Sacristy"**

Domus embodies the calm, orderly, and grounded atmosphere of a parish sacristy—a space where liturgical books, vestments, and schedules are prepared with quiet care so the community can worship and serve without friction. Every screen prioritizes clarity and warmth across generations, ensuring both a teenage altar server checking duty on a phone and an elderly lingkungan coordinator reviewing parish records feel immediately at home.

The aesthetic philosophy is calm, functional, and age-inclusive. It relies on an Inductive UI pattern where each screen answers one clear purpose at a time, guided by explicit breadcrumbs, warm natural surfaces, and generous 44px touch targets. Domus explicitly rejects cold, over-dense corporate ERP dashboards as well as flashy AI neon gradients, glowing glassmorphism, or decorative visual clutter.

**Key Characteristics:**
- **Dual Liturgical Palette (`data-theme` & `data-mode`)**: Ships with Deep Sacristy Green as the default theme and Warm Terracotta as an alternative theme, each with full light and dark modes applied before first paint.
- **Inductive Task Flow (`iui`)**: Complex administrative hierarchies (Keuskupan → Kevikepan → Paroki → Wilayah → Lingkungan) are broken into scannable step cards (`InductiveStepCard`), hub grids (`InductiveHubGrid`), and focused form sections (`InductiveFormSection`).
- **Cross-Generational Ergonomics**: Strict minimum 44×44px (`h-11` / `size-11`) interactive targets, iOS anti-auto-zoom 16px (`text-base`) mobile inputs, and native PWA safe-area insets.
- **Contextual AI Companion**: The Gabriel bottom dock (`AgentBottomDock`) floats unobtrusively above the bottom safe area, carrying a monospace route badge and expanding into a full conversational workspace only when summoned.

## Colors

The palette draws from natural architectural and liturgical materials—deep pine wood, aged brass, warm terracotta clay, and soft sage parchment—maintaining high contrast and zero visual fatigue in both bright church courtyards and dim evening rooms.

### Primary
- **Deep Sacristy Pine** (`--primary`, default light): Anchors primary action buttons, active navigation states, focus outlines, and user avatar badges in the default green theme. In dark mode, it shifts to luminous sage mint (`#6fbf9a`) against deep forest ink (`#0f1a15`) so contrast remains effortless.
- **Warm Terracotta Clay** (`--primary` under `data-theme="terracotta"`): Provides an earthy brick-red alternative theme (`#b4492e` in light mode, `#e58c6e` in dark mode) inspired by parish roof tiles and clay masonry.
- **Pure White On-Primary** (`--on-primary`): High-contrast label and icon fill atop primary actions.

### Secondary
- **Sanctuary Brass** (`--accent`): A muted antique gold (`#8a5f12` in light mode, `#d9a441` in dark mode) used for secondary accents and warm liturgical highlights without competing with primary calls to action.

### Tertiary
- **Wayfinding Icon Plates** (`--plate-1` through `--plate-6`): Six distinct, muted jewel-and-earth tones—Sacristy Pine (`plate-1`), Sanctuary Brass (`plate-2`), Marian Slate Blue (`plate-3`), Penance Amethyst (`plate-4`), Stone Pewter (`plate-5`), and Siena Clay (`plate-6`)—assigned deterministically to app launcher tiles and inductive step cards for rapid visual recognition.
- **Semantic Status Tones**: Paired soft backgrounds and deep foreground inks for status badges and inline alerts—Emerald Sage (`--success-bg` / `--success-fg`), Candle Amber (`--warning-bg` / `--warning-fg`), and Carmine Seal (`--danger` / `--danger-bg` / `--danger-fg`).

### Neutral
- **Sage Parchment Canvas** (`--canvas`): The root page background (`#f3f5f1` in Green light, `#faf5f0` in Terracotta light, `#0f1a15` in Green dark), eliminating harsh pure-white glare on mobile screens.
- **Altar Linen Surface** (`--surface`): Pure crisp white (`#ffffff` in light mode, `#172620` in Green dark) reserved for elevated cards, headers, and modal dialogs so content groups stand out cleanly against the parchment canvas.
- **Muted Stone Container** (`--surface-2`): A subtle secondary fill (`#e9eee7`) used for hover tinting on interactive cards, empty-state icon wells, and secondary A2UI surfaces.
- **Deep Forest Ink** (`--fg`): Primary reading and heading color (`#17211c`), tinted with the active theme's hue rather than sterile pure black.
- **Weathered Slate** (`--muted`): Secondary metadata, subtitles, breadcrumbs, and input placeholders (`#55645c`).
- **Stone Hairline** (`--line`): Structural 1px borders separating cards, headers, inputs, and table rows (`#d9dfd6`).

### Named Rules
**The Theme-Tinted Neutral Rule.** Never use raw Tailwind gray utilities (`bg-gray-*`, `text-slate-*`, `border-zinc-*`) for core surfaces or text; always route through semantic CSS variables (`bg-canvas`, `bg-surface`, `text-fg`, `text-muted`, `border-line`) so neutrals carry the warmth of the active Green or Terracotta theme.

**The Six-Plate Wayfinding Rule.** Coloured icon plates (`bg-plate-1`..`bg-plate-6`) belong exclusively on app launcher tiles (`HomePage`) and inductive hub step cards (`InductiveStepCard`) with crisp white icons inside. Never paint full card backgrounds with plate colors.

## Typography

**Display Font:** Inter (with `ui-sans-serif, system-ui, sans-serif` fallback)
**Body Font:** Inter (with `ui-sans-serif, system-ui, sans-serif` fallback)
**Label/Mono Font:** System Monospace (`ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace`) for 6-digit OTP verification codes, active route context pills, and technical identifiers (`kode`).

**Character:** Single-family humanist clarity across all administrative and liturgical workflows. By relying on a single variable sans-serif (`Inter`, optical size 14–32) paired with disciplined weight contrast (`400`, `500`, `600`, `700`), the interface loads fast on mobile networks and stays legible for older parishioners.

### Hierarchy
- **Display** (`700` bold, `1.75rem` / `28px`, line-height `1.25`): Used exclusively on the home app launcher greeting (`HomePage`).
- **Headline** (`700` bold, `1.5rem` / `24px`, line-height `1.33`): Primary page titles inside `InductivePageHeader` and standalone authentication cards (`LoginPage`).
- **Title** (`600` semibold, `1rem` / `16px`, line-height `1.5`): Card section headings (`InductiveFormSection`, `InductiveStepCard`, `InductiveEmptyState`), modal titles (`ConfirmDialog` uses `1.125rem` / `18px` bold), and navigation group headers.
- **Body** (`400` regular / `500` medium, `0.875rem` / `14px` on desktop, `1rem` / `16px` on mobile inputs, line-height `1.5`): Standard copy, form descriptions, and list item details. Empty state and introductory descriptions constrain width to `max-w-md` (`28rem`) for comfortable scanning.
- **Label** (`600` semibold, `0.75rem` / `12px` to `0.8125rem` / `13px`, line-height `1.33`): Status pills (`Badge` at `13px`), header parish switcher pills (`12px`), breadcrumb trails (`12px`), and monospace route indicators (`11px`).

### Named Rules
**The Anti-Zoom Input Rule.** Every `<input>`, `<select>`, and `<textarea>` must render at `16px` (`text-base`) on mobile viewports and step down to `14px` (`sm:text-sm`) on larger screens so iOS Safari never triggers disorienting auto-zoom during form entry.

## Layout

Domus operates as a mobile-first PWA shell (`AppShell`) with a top application bar (`Header`), a flexible content main area, and a persistent bottom clearance (`pb-[calc(5.5rem+env(safe-area-inset-bottom))]` and `scroll-padding-bottom: 5.5rem`) so the floating Gabriel AI dock never obscures page content or form submit buttons.

- **Inductive Hub Grids**: Hub and directory overview pages arrange navigation cards in a responsive 1-to-3 column grid (`grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3` via `InductiveHubGrid`).
- **App Launcher Grid**: The home screen centers a flexible wrap container (`max-w-190 flex-wrap justify-center gap-4`) of `136px`-wide (`w-34`) app tiles.
- **Page Header Rhythm**: Every interior screen opens with `InductivePageHeader`, stacking breadcrumb navigation (`text-xs text-muted`), a `24px` bold title, and a `14px` muted subtitle on the left, with primary page actions full-width on mobile (`w-full sm:w-auto`) and right-aligned on tablet/desktop.
- **Safe-Area Awareness**: Top headers pad by `pt-[env(safe-area-inset-top)]` and bottom fixed docks pad by `pb-[max(0.5rem,env(safe-area-inset-bottom))]` to respect standalone iOS/Android home-bar and notch geometry.

## Elevation & Depth

Domus follows a **Flat-by-Default & Structural Hairline** elevation model. Resting content containers (`Card`, `InductiveStepCard`, `InductiveFormSection`, `InductiveFilterBar`) sit completely flat against the `--canvas` background, separated by a crisp 1px border (`border-line`) and subtle tonal contrast (`--surface` vs. `--canvas`). Shadows are never used to decorate static cards; they are reserved strictly for transient floating layers that overlap page content.

### Shadow Vocabulary
- **Floating Menu & Collapsed Dock** (`shadow-lg` / `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)`): Applied to header dropdown menus (parish switcher and account menu) and the collapsed `AgentBottomDock` pill (paired with `bg-surface/95 backdrop-blur-md`).
- **Modal Dialog** (`shadow-xl` / `0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)`): Applied to `ConfirmDialog` over a dimmed backdrop (`bg-black/50`).
- **Expanded Agent Sheet** (`shadow-2xl` / `0 25px 50px -12px rgb(0 0 0 / 0.25)`): Applied to the expanded `AgentBottomDock` bottom sheet (`max-h-[75dvh] rounded-t-2xl`).

### Named Rules
**The Flat-By-Default Rule.** Static cards and form sections at rest use 1px structural borders (`border-line`) on `--surface` without drop shadows. Interactive step cards signal focus and hover through border and background tint shifts (`hover:border-primary/50 hover:bg-surface-2/40`), never by lifting with a shadow.

## Shapes

Domus uses soft, approachable geometry that balances administrative order with tactile warmth:
- **Interactive Controls & Inputs (`8px` / `rounded-lg`)**: Buttons, text inputs, select menus, dropdown menu items, and alert banners use an 8px corner radius.
- **Content Cards & Wayfinding Wells (`12px` / `rounded-xl`)**: Standard `Card` containers, `InductiveStepCard` tiles, their inner `48×48px` (`size-12`) icon plates, dropdown menus, and dock action buttons use a 12px radius.
- **Floating Dock & Bottom Sheets (`16px` / `rounded-2xl`)**: The floating `AgentBottomDock` bar and the top corners (`rounded-t-2xl`) of its expanded chat sheet use a 16px radius.
- **Launcher Squircle Tiles (`18px` / `20px`)**: `HomePage` app launcher links use `rounded-[18px]` outer hit areas around `72×72px` (`size-18`) icon plates with `rounded-[20px]` corners.
- **Pills & Avatars (`9999px` / `rounded-full`)**: Status `Badge` components, the header parish switcher button, theme toggles, user avatar triggers, and empty-state icon circles use full pill rounding.

## Components

Every interactive component is tactile, restrained, and built around a mandatory 44px (`h-11` / `min-h-11`) minimum hit target.

### Buttons
- **Shape:** Gently rounded rectangle (`8px` radius / `rounded-lg`), fixed `44px` height (`h-11`), inline-flex layout with `8px` icon-to-label gap (`gap-2`).
- **Primary:** Deep Sacristy Pine fill (`bg-primary`) with crisp white text (`text-on-primary`), `20px` horizontal padding (`px-5`), `14px` semibold label (`text-sm font-semibold`).
- **Hover / Focus:** Subtle opacity transition (`hover:opacity-90`) on solid buttons; subtle 10% primary tint (`hover:bg-primary/10`) on outline and ghost variants. Global `:focus-visible` renders a `2px solid var(--primary)` outline with `2px` offset. Disabled states drop to `50%` opacity (`disabled:opacity-50`).
- **Outline / Ghost / Danger:** `outline` pairs a 1px `--primary` border with transparent fill and `--primary` text; `ghost` drops the border for low-emphasis actions; `danger` uses Carmine Seal (`bg-danger text-on-danger`) for destructive confirmations.

### Chips
- **Style:** Status `Badge` pills (`rounded-full`) with `12px` horizontal and `4px` vertical padding (`px-3 py-1`), `13px` semibold text (`text-[13px] font-semibold`), and borderless tonal fills.
- **State:** Four semantic tones—`success` (`bg-success-bg text-success-fg`), `warning` (`bg-warning-bg text-warning-fg`), `danger` (`bg-danger-bg text-danger-fg`), and `neutral` (`bg-neutral-bg text-neutral-fg`).

### Cards / Containers
- **Corner Style:** Soft `12px` radius (`rounded-xl`).
- **Background:** Crisp `--surface` (`#ffffff` in light mode) atop `--canvas`. Destructive zones (`InductiveDangerZone`) tint to `bg-danger-bg/40` with `border-danger/30`.
- **Shadow Strategy:** Flat at rest (`shadow-none`), relying on tonal contrast against `--canvas`.
- **Border:** 1px solid `--line` (`border border-line`).
- **Internal Padding:** Responsive `16px` on mobile stepping up to `20px` or `24px` on desktop (`p-4 sm:p-5` on step cards, `p-4 sm:p-6` on form sections and dialogs).

### Inputs / Fields
- **Style:** `44px` height (`h-11`), `8px` radius (`rounded-lg`), 1px solid `--line` border, recessed `--canvas` background fill (`bg-canvas`) inside `--surface` cards to create natural inset depth, `14px` horizontal padding (`px-3.5`).
- **Focus:** Global 2px solid `--primary` outline with 2px offset (`:focus-visible`).
- **OTP & Specialized Inputs:** 6-digit verification inputs center-align with monospace font, `18px` size (`text-lg`), and wide letter tracking (`tracking-widest`).

### Navigation
- **Top Application Header (`Header`):** `60px` minimum height (`min-h-15`), `--surface` background with bottom 1px `--line` border. Houses the brand mark (`32×32px` logo + bold `18px` "Domus" wordmark) on the left, and right-aligned pill/circle controls: the active Parish Switcher pill (`rounded-full border-line bg-canvas px-3 min-h-11 text-xs font-semibold`), circular `44×44px` theme/mode toggles (`ThemeToggle`), and a `44×44px` circular primary-colored user avatar menu trigger.
- **Segmented Channel Tabs:** 3-column pill container (`rounded-lg bg-canvas p-1 border border-line`) with `44px`-tall tab buttons that fill with `bg-primary text-on-primary` when active.

### Inductive Step Card & Gabriel Bottom Dock
- **Inductive Step Card (`InductiveStepCard`):** The signature wayfinding primitive for multi-step parish administration. Pairs a `48×48px` (`size-12 rounded-xl`) colored icon plate (`plate-1`..`plate-6`) on the left with a semibold title (optionally numbered `1. `, `2. `), optional status badge, and muted 1-2 line description. Hovering shifts the border to `border-primary/50`, tints the card with `bg-surface-2/40`, and colors the title `text-primary`.
- **Gabriel AI Bottom Dock (`AgentBottomDock`):** A fixed bottom companion bar (`sm:max-w-2xl`) that displays the active agent avatar, a monospace current-route pill (`/org`, `/umat`, `/event`), and a `44px`-tall quick-prompt trigger. Clicking expands it into a `75dvh` rounded-top sheet (`rounded-t-2xl shadow-2xl`) with live tool-call indicators, agent transfer badges, and streaming markdown responses.

## Do's and Don'ts

### Do:
- **Do** use semantic theme tokens (`bg-canvas`, `bg-surface`, `bg-surface-2`, `text-fg`, `text-muted`, `border-line`, `bg-primary`) for all surfaces, typography, and borders so every screen works automatically across Green/Terracotta and Light/Dark modes.
- **Do** enforce a minimum `44×44px` (`h-11`, `min-h-11`, `size-11`) hit target on every button, icon trigger, dropdown item, and tab control to support elderly parishioners and mobile thumb use.
- **Do** structure administrative and reference subpages with `InductivePageHeader`, `InductiveHubGrid`, `InductiveStepCard`, and `InductiveFormSection` from `~/shared/ui/iui`.
- **Do** keep inputs at `text-base sm:text-sm` with recessed `bg-canvas` fills inside `bg-surface` cards.
- **Do** preserve bottom safe-area and dock clearance (`pb-[calc(5.5rem+env(safe-area-inset-bottom))]`) on scrollable views so the Gabriel AI dock never blocks actions.

### Don't:
- **Don't** apply drop shadows to static cards, form sections, or list items at rest; reserve `shadow-lg`, `shadow-xl`, and `shadow-2xl` strictly for dropdown menus, modals, and the floating Gabriel dock.
- **Don't** hardcode raw Tailwind palette classes (`bg-white`, `text-gray-500`, `border-slate-200`, `bg-emerald-600`) that break dark mode or clash with the Warm Terracotta theme.
- **Don't** use the six wayfinding plate colors (`plate-1`..`plate-6`) as full card backgrounds or text colors; keep them strictly on `size-12` or `size-18` icon wells with white icons.
- **Don't** introduce decorative AI neon gradients, glowing borders, or multi-font pairings that undermine the calm, grounded character of The Digital Sacristy.
