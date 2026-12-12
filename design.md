---
version: current
name: LinkOrDie design system
description: >-
  A dark, focused link-monitoring interface built on a near-black canvas,
  charcoal panels, compact Inter typography, and a restrained blue link and focus
  accent. White pill buttons mark primary actions. Health colors communicate
  link state, while gradients are reserved for feature cards on the public
  landing page.

colors:
  primary: "#ffffff"
  on-primary: "#090909"
  accent: "#0099ff"
  accent-hover: "#38bdf8"
  canvas: "#090909"
  surface-1: "#141414"
  surface-2: "#1c1c1c"
  surface-3: "#242424"
  hairline: "#262626"
  hairline-soft: "#1a1a1a"
  ink: "#ffffff"
  ink-soft: "#cfcfcf"
  ink-muted: "#999999"
  success: "#4ade80"
  warning: "#fbbf24"
  danger: "#fb7185"
  pending: "#a1a1aa"
  uncollected: "#2a2a2a"
  gradient-violet: "#6a4cf5"
  gradient-magenta: "#d44df0"
  gradient-orange: "#ff7a3d"
  gradient-coral: "#ff5577"

typography:
  family: 'Inter, system-ui, -apple-system, "Segoe UI", sans-serif'
  body:
    fontSize: 15px
    fontWeight: 400
    lineHeight: 1.4
    letterSpacing: -0.01em
  display:
    fontFamily: Inter
    fontWeight: 600
    color: "{colors.ink}"
    letterSpacing: -0.04em
  h1:
    fontSize: "clamp(2.2rem, 4.5vw, 3.6rem)"
    lineHeight: 1
    letterSpacing: -0.05em
  h2:
    fontSize: "clamp(1.4rem, 2.4vw, 1.9rem)"
    lineHeight: 1.08
    letterSpacing: -0.045em
  h3:
    fontSize: 1.15rem
    lineHeight: 1.08
    letterSpacing: -0.035em
  subtitle:
    fontSize: 16px
    color: "{colors.ink-muted}"
  label:
    fontSize: 12px
    fontWeight: 500
    color: "{colors.ink-muted}"
  button:
    fontSize: 14px
    fontWeight: 500
    lineHeight: 1
    letterSpacing: -0.01em

rounded:
  xs: 4px
  sm: 6px
  md: 10px
  lg: 15px
  xl: 20px
  xxl: 30px
  pill: 100px

spacing:
  xxs: 4px
  xs: 6px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 20px
  xxl: 24px
  xxxl: 32px
  page-top: 40px
  page-bottom: 96px

components:
  primary-button:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: 10px 15px
  secondary-button:
    backgroundColor: "{colors.surface-1}"
    textColor: "{colors.ink}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: 10px 15px
  ghost-button:
    backgroundColor: transparent
    textColor: "{colors.ink-muted}"
    rounded: "{rounded.pill}"
  destructive-button:
    backgroundColor: transparent
    textColor: "{colors.danger}"
    rounded: "{rounded.pill}"
  text-input:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    height: 42px
    padding: 10px 14px
  panel:
    backgroundColor: "{colors.surface-1}"
    textColor: "{colors.ink}"
    rounded: "{rounded.xl}"
    padding: 20px
    border: "1px solid {colors.hairline}"
  inset-card:
    backgroundColor: "{colors.canvas}"
    rounded: "{rounded.lg}"
    border: "1px solid {colors.hairline-soft}"
  status-badge:
    backgroundColor: "{colors.surface-2}"
    rounded: "{rounded.sm}"
    indicatorSize: 6px
  top-navigation:
    backgroundColor: "rgba(9, 9, 9, 0.78)"
    height: 56px
    rounded: "{rounded.pill}"
  feature-spotlight:
    rounded: "{rounded.xl}"
    padding: 28px
    variants: [violet, magenta, orange, coral]
---

# LinkOrDie design system

## Overview

LinkOrDie is a dark link-monitoring product. Its interface uses a near-black page canvas, charcoal panels, white headings, and muted gray supporting text. Blue is a signal color for links, focus, and selection. Green, amber, pink, and gray identify link health states. Primary actions are white pills, while secondary actions stay charcoal or transparent.

The product views prioritize scanability over decoration. Dashboard summaries, filters, tables, and activity history use compact spacing and restrained borders. The public landing page has more room for expressive type, feature cards, and a small set of gradient spotlights. Those gradients belong to individual feature cards rather than full page sections.

The design tokens and component styles are implemented in `static/css/theme.css`. Page structure and reusable markup live in `internal/components/**/*.templ`.

## Design principles

- Keep the near-black canvas as the continuous background across signed-in, authentication, and public pages.
- Build hierarchy with surface steps, type size, spacing, and borders before adding color.
- Reserve white filled pills for primary actions. Use blue for navigational links and keyboard focus.
- Use semantic state colors only for status and outcome communication.
- Group related controls and content in panels. Use inset cards for individual records within a panel.
- Keep dashboard and data pages dense enough to scan, while giving headings and page transitions clear separation.
- Reuse existing component classes and template components before adding page-specific rules.

## Colors

### Canvas and surfaces

| Token | Value | Role |
|---|---|---|
| `--canvas` | `#090909` | App background, table wells, and inset cards |
| `--surface-1` | `#141414` | Panels, secondary buttons, and standard cards |
| `--surface-2` | `#1c1c1c` | Form controls, active filters, badges, and selected navigation |
| `--surface-3` | `#242424` | Elevated hover state |
| `--hairline` | `#262626` | Panel, input, and table borders |
| `--hairline-soft` | `#1a1a1a` | Quiet separators and card edges |

The surface order is canvas → surface-1 → surface-2 → surface-3. Use one step of contrast to distinguish a control or card from its parent. Avoid unrelated grays that break this order.

### Text and actions

- **Ink** (`--ink`, `#fff`) is for headings, primary values, and main control text.
- **Soft ink** (`--ink-soft`, `#cfcfcf`) is for dense body content such as table cells.
- **Muted ink** (`--ink-muted`, `#999`) is for labels, subtitles, timestamps, and supporting text.
- **Accent blue** (`--accent`, `#0099ff`) is for links, text selection, and focus rings. Hover links use `--accent-bright` (`#38bdf8`).
- **Primary action** is white with canvas-colored text. It does not use the blue accent.

### Semantic states

| Token | Value | Meaning |
|---|---|---|
| `--success` | `#4ade80` | Alive or recovered |
| `--warning` | `#fbbf24` | Flaky |
| `--danger` | `#fb7185` | Dead or destructive action |
| `--pending` | `#a1a1aa` | Pending or unknown |
| `--uncollected` | `#2a2a2a` | Uncollected chart segment |

Status badges keep a neutral surface and show the semantic color in a small dot. Avoid coloring the entire badge or row unless a component explicitly marks a notable event, such as a recovered-link notification.

### Landing-page gradients

The landing page uses violet (`--grad-violet`), magenta (`--grad-magenta`), orange (`--grad-orange`), and coral (`--grad-coral`) spotlight cards. Each card combines a radial white highlight with a darker linear-gradient endpoint. Treat the token colors as gradient anchors, not as flat fills. Do not use these gradients as dashboard or app-section backgrounds.

## Typography

### Font and rendering

Inter is used for both body and display text, with system sans-serif fallbacks. The stylesheet enables `cv01`, `cv05`, `cv09`, `cv11`, `ss03`, and `ss07`, and applies antialiased rendering. The font is loaded from Google Fonts at weights 400, 500, 600, and 700.

### Hierarchy

| Role | Size | Weight | Line height | Tracking | Typical use |
|---|---:|---:|---:|---:|---|
| Hero heading | `clamp(3.2rem, 9vw, 7.5rem)` | 600 | 1.02 | -0.05em | Public landing hero |
| H1 | `clamp(2.2rem, 4.5vw, 3.6rem)` | 600 | 1 | -0.05em | Page title |
| H2 | `clamp(1.4rem, 2.4vw, 1.9rem)` | 600 | 1.08 | -0.045em | Major section title |
| H3 | 1.15rem | 600 | 1.08 | -0.035em | Card or subsection title |
| Body | 15px | 400 | 1.4 | -0.01em | Default copy |
| Subtitle | 16px | 400 | 1.4 | default | Page description |
| Label | 12px | 500 | 1.4 | default | Form label |
| Caption | 11–13px | 400–500 | component-specific | default | Status, timestamps, metadata |
| Button | 14px | 500 | 1 | -0.01em | Actions and navigation |

Headings are deliberately tight and bright. Supporting text uses muted ink and ordinary tracking. Do not apply display tracking to long-form copy, URLs, or dense data.

## Shape and spacing

### Radius scale

| Token | Value | Typical use |
|---|---:|---|
| `--radius-xs` | 4px | Small code and utility labels |
| `--radius-sm` | 6px | Status badges |
| `--radius-md` | 10px | Inputs and compact log rows |
| `--radius-lg` | 15px | Inset cards and table wells |
| `--radius-xl` | 20px | Panels and feature cards |
| `--radius-xxl` | 30px | Large landing-page bands |
| `--radius-pill` | 100px | Buttons, nav links, and filter pills |

Use the existing variable that matches the component scale. Do not add new radii for one-off components.

### Spacing rhythm

The stylesheet uses a compact 4/6/8/12/16/20/24/32px rhythm, with larger 40px page-top and 72–96px public-page section spacing.

- App content width: `min(1200px, calc(100% - 3rem))`.
- App main padding: 40px top and 96px bottom; at 640px and below, top padding is 24px and side gutters shrink to 12px.
- Page heading to following section: 24px.
- Panel padding: 20px desktop, 16px at 640px and below.
- Panel separation and dashboard grid gaps: 20px.
- Panel heading bottom gap: 20px.
- Compact card grids: usually 12px gap.
- Landing sections: 72px vertical padding, reducing to 52px at 640px and below.

These are implementation values, not a second token system. Prefer existing spacing declarations and classes over adding arbitrary values.

## Layout

### App shell

Signed-in pages use a sticky 56px-minimum navigation bar and a centered `.app-main`. The header has a translucent near-black fill, 16px backdrop blur, and a subtle bottom border. At widths up to 760px, the nav links move to a horizontally scrollable second row and the username is hidden. The brand remains left-aligned and logout remains available.

Page content starts with `.page-head`: a title and optional subtitle on the left, with page actions alongside when needed. The header wraps on narrow widths. Panels use `.panel`; use `.panel-head` for section headings and any associated action.

### Dashboard

- Status overview is one panel with two chart summaries and a compact metrics column.
- At 1000px and below, the overview changes to two columns; at 640px it stacks.
- Notifications and collections use a two-column row that becomes one column at 980px.
- Activity panels use two columns and stack at 1080px.
- Use existing link cards, notification rows, and activity logs to preserve their status and hover treatments.

### Collections and links

- Collection cards auto-fit to available width with a 220px minimum and a 12px grid gap.
- Collection detail places collection metadata and rename controls in one panel. “Links in collection” belongs in the header of the links panel with its form and list below it.
- The Links page uses the inline add form, state filters, and horizontally scrollable table inside one panel. Do not add a second header action that duplicates the inline Add link submit action.
- The dedicated Add a link page uses the same `links.Form` and grid rules as the inline Links form. The grid uses two columns without a collection selector or three when the selector is present; it collapses to one column at 760px.
- Link detail uses separate panels for metadata, editing, checks, and transitions.

### Authentication and public landing

- Login and registration use a centered 420px `.auth-shell`, with a bordered `.auth-card` on surface-1.
- The landing page uses a 1120px public shell, a centered hero, and long sections separated by soft top rules. Feature cards use charcoal surfaces with a small number of gradient spotlight variants.
- Use-case and feature grids auto-fit; the statement layout becomes one column at 860px.

### Tables and dense data

Tables live inside `.table-scroll`, use a 680px minimum width, and scroll horizontally instead of squeezing URLs and labels to unreadable sizes. Table headers use muted type; body cells use soft ink; action columns align right. Activity logs disclose details on demand using native `details` and `summary` elements.

## Component patterns

### Buttons

| Class | Treatment | Use |
|---|---|---|
| `.btn-primary` | White pill, dark text | Main action for a section or form |
| `.btn-secondary` | Surface-1 pill, white text | Secondary action |
| `.btn-ghost` | Transparent, muted text | Refresh and low-emphasis actions |
| `.btn-danger` | Transparent, danger text | Delete or irreversible action |
| `.btn-sm` | Reduced padding and 13px type | Compact panel or row action |

Buttons use 10px × 15px padding by default and shrink slightly on press. Hover changes the surface or text; it should not shift layout. Keep one clear primary action per task area.

### Inputs and forms

Inputs, selects, and textareas use a surface-2 fill, hairline border, 10px radius, 10px × 14px padding, and 14px text. Inputs and selects are 42px tall. Focus adds a blue border and a translucent blue halo. Labels use a 6px gap and muted 12px text. Validation errors use the shared pink `.alert` panel.

Reuse `.stack-form` and existing form components. Keep form errors adjacent to the relevant form. Preserve the same control sizing and grid behavior between index and dedicated form pages.

### Panels, cards, and empty states

- `.panel`: surface-1 background, hairline border, 20px radius, 20px padding.
- `.link-card` / `.collection-card`: canvas background, soft border, 15px radius, subtle lift on hover.
- `.feature-card`: surface-1, 20px radius, larger 28px padding; spotlight variants use gradient grounds.
- `.empty`: dashed border and muted centered copy. Keep empty states inside the section they describe.
- `.loading`: muted text with a restrained pulse animation.

### Status and activity

Use the existing state classes and badges rather than inventing new labels or color mappings. Status badges use a neutral surface and a 6px state dot. Notification icons may use a tinted state background. Recovery notifications are the one special highlighted state, using a subtle green tint and border.

## Interaction and accessibility

- Keep visible `:focus-visible` rings on links, buttons, inputs, selects, and textareas.
- Do not rely on state color alone: badges include state text and a status dot.
- Use semantic headings in document order and labels for every form control.
- Preserve the table's horizontal scroll wrapper on small screens.
- Keep external links opened in a new tab paired with `rel="noopener noreferrer"`.
- Respect `prefers-reduced-motion`; CSS animations and transitions are reduced in the existing motion rule.
- Keep hover and active states subtle and avoid motion that obscures data.

## Responsive behavior

| Breakpoint | Current behavior |
|---:|---|
| 1080px | Dashboard activity panels stack |
| 1000px | Status overview becomes two columns |
| 980px | Dashboard notifications/collections row stacks |
| 860px | Landing statement grid stacks; spotlight band becomes vertical |
| 760px | Forms stack to one column; app nav links move to a scrollable row |
| 640px | App gutters and top padding tighten; panels use 16px padding; overview stacks |
| 560px | Link detail definition list stacks |

Auto-fit card grids respond to available width rather than a single fixed breakpoint. Keep table overflow behavior and make long URLs break or clip only where the component already specifies it.

## Do and don't

### Do

- Use CSS variables for all shared colors and radii.
- Reuse the existing panel, page-head, stack-form, badge, table, and card patterns.
- Keep section titles and their content inside the same panel.
- Use blue only for links, selection, and focus; use white for the primary button.
- Preserve consistent form layouts across entry points that share a component.
- Use the semantic state palette for state and recovery feedback.
- Keep data views compact, with muted metadata and clear text contrast.

### Don't

- Add a new accent color or one-off gray when an existing token fits.
- Use a gradient as an app-page or dashboard background.
- Duplicate a primary action for the same task in the same section.
- Create a second form layout for a page that already reuses a shared form component.
- Remove focus indicators, semantic status text, validation feedback, or horizontal table scrolling.
- Add per-component spacing exceptions without a concrete layout need.

## Source of truth and known limits

`static/css/theme.css` is the source of truth for colors, type, spacing, breakpoints, and visual states. `.templ` files define page composition and reusable components; generated `*_templ.go` files should be regenerated from their source templates.

This reference documents the implemented stylesheet and templates. It does not specify a separate light theme, design tokens for spacing that are not represented in CSS variables, or exact browser-rendered measurements from screenshots. Update the guide when the shared CSS system changes; do not treat inferred values as a promise that every page uses them unchanged.
