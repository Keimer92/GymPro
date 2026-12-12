---
name: GymPro
description: Restrained, Spanish-language utility for gym operations on Windows.
colors:
  primary: "#007aff"
  primary-strong: "#0060e5"
  primary-soft: "#1892ff"
  canvas-light: "#f5f5f7"
  canvas-dark: "#1c1c1e"
  sidebar-light: "#eeeef2"
  sidebar-dark: "#232326"
  surface-light: "#ffffff"
  surface-dark: "#2c2c2e"
  border-light: "#d1d1d6"
  border-dark: "#48484a"
  text-light: "#1c1c1e"
  text-dark: "#f5f5f7"
typography:
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: "13px"
    fontWeight: 500
    lineHeight: 1.5
rounded:
  sm: "6px"
  md: "8px"
  lg: "12px"
  xl: "16px"
  pill: "9999px"
spacing:
  unit: "4px"
  compact: "8px"
  content: "16px"
  section: "24px"
  shell-wide: "28px"
components:
  button-primary:
    backgroundColor: "var(--accent-600)"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "8px 16px"
  card:
    backgroundColor: "var(--app-surface)"
    rounded: "{rounded.xl}"
    padding: "24px"
  navigation-sidebar-active:
    backgroundColor: "color-mix(in srgb, var(--accent-500) 12%, var(--app-sidebar))"
    textColor: "var(--accent-600)"
    rounded: "{rounded.md}"
    padding: "8px 12px"
  navigation-tab-active:
    backgroundColor: "var(--accent-600)"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "8px 12px"
---

# Design System: GymPro

## Overview

**Creative North Star: "Utilidad macOS"**

GymPro is a restrained operational utility: system UI typography, neutral surfaces, fine separators, and a default system-blue accent. The web interface runs inside GymPro's Wails v3 Windows desktop shell; the frontend does not draw macOS-style window controls.

The light and dark themes reuse the same surface hierarchy with different neutral values. Navigation can use a compact collapsible sidebar or horizontal tabs, with one active state and Spanish labels. Tailwind indigo, purple, and violet palettes alias to blue; primary action styles resolve to the configurable accent. Amber, rose, and emerald remain local status colors.

**Key Characteristics:**
- Flat, layered surfaces separated by tone and thin borders.
- Compact persistent navigation; generous work area and repeatable grids.
- Default blue accent, with status colors reserved for local state communication.

## Colors

The palette pairs a blue interaction accent with cool, near-neutral light and dark surfaces.

### Primary
- **System Blue**: The default configurable accent for selected navigation, focus, and primary actions.

### Neutral
- **Light Canvas / Dark Canvas**: The main work-area backgrounds; dark mode uses a charcoal rather than pure black.
- **Sidebar Surface**: A subtly distinct shell surface in each theme.
- **Raised Surface**: Cards and content panels; light mode is white, dark mode is charcoal gray.
- **Fine Divider**: Separates adjacent regions without adding elevation.
- **Primary Text**: High-contrast foreground in each theme.

### Status
- Amber, rose, and emerald communicate local statuses and outcomes; they are semantic colors, not additional brand accents.

**The Flat Shell Rule.** The final global styles flatten the sidebar, top bar, and cards; use tonal surfaces and borders for their structure, reserving shadows for transient overlays.

## Typography

**Body Font:** System UI stack (`-apple-system`, `BlinkMacSystemFont`, `Segoe UI`, sans-serif).

**Character:** Compact, familiar interface typography with regular body text and semibold section titles. No distinct display-face token is established.

### Hierarchy
- **Body** (400, 16px, 1.5): Root UI text.
- **Label** (500, 13px, 1.5): Navigation and compact control labels.
- **Page heading** (600, 30px in the dashboard): Observed page-level size and weight; not a separate font token.

## Layout

The shell keeps a 56px top bar and a collapsible sidebar (244px expanded, 64px collapsed); the work area is capped at 1920px. Main content uses 16px inset spacing, increasing to 28px at medium widths. Dashboard content moves from one column to two and then four columns; supporting panels use a two-column layout at wide widths. Below 720px, the sidebar is reduced to icon-only navigation. The navigation also supports a horizontal tab mode.

## Elevation & Depth

The persistent shell and cards are flat: theme-specific surfaces and 1px separators provide depth. Popovers and dialogs use localized shadows or backdrops; they do not define the resting card treatment.

## Shapes

Controls use softly rounded corners (6–12px); cards use a larger 16px radius, while status chips and compact badges use pill shapes. Borders are thin and low-contrast, with no recurring hard offset shadow.

## Components

### Buttons
- **Primary:** Compact (16px horizontal, 8px vertical), rounded, and filled with the dynamic blue accent; hover and focus use the accent scale.
- **Mapping:** Indigo-600 primary-action utilities resolve to `--accent-600`; hover and focus use `--accent-500`.
- **Disabled:** The primary action uses a muted neutral surface and text.

### Cards / Containers
- **Corner style:** Gently rounded (16px).
- **Background and border:** Theme surface with a fine divider; no resting shadow.
- **Internal padding:** 24px in the shared metric card.

### Inputs / Fields
- **Style:** Native text/select controls appear in bordered, softly rounded neutral containers. A member-filter select sits on a secondary surface; field treatments vary by screen.
- **Activation:** The HWID, QR, and license-key input reset on retry; initialization runs again to reacquire the HWID. Copy, key-entry, and activation controls remain disabled while the HWID is unavailable. Verification failures appear inline rather than as duplicate failure toasts.

### Activation Gate
- **Loading:** A single centered blue spinner and neutral status copy sit on the theme canvas.
- **Error and recovery:** Keep the error message inline; the retry action is a neutral bordered control.

### Navigation
- **Sidebar:** Persistent, collapsible, icon-and-label navigation; selected item uses a tinted accent surface and accent text.
- **Tabs:** Horizontal grouped navigation is an alternate mode; the active tab uses a solid accent fill and white text.
- **Keyboard:** Main areas map to F1–F10 shortcuts; controls expose their shortcut in tooltips or labels.
- **Platform chrome:** Keep the host Windows title bar and window controls; do not draw macOS controls in the web view.

## Do's and Don'ts

### Do:
- **Do** use the documented blue as the default shared navigation accent; keep theme neutrals and fine dividers as the structural base.
- **Do** preserve the light, dark, and Windows-following system theme options.
- **Do** keep product-facing interface copy in Spanish.
- **Do** reserve amber, rose, and emerald for labeled or icon-paired status communication.

### Don't:
- **Don't** imply macOS support or replace the Windows-native title bar and controls.
- **Don't** invent product claims, metrics, or states beyond supplied product truth.
- **Don't** treat indigo, purple, or violet utility names as separate accent colors; they resolve to the blue palette.
- **Don't** use status hues as general brand or primary-action colors.
- **Don't** treat transient overlay shadows as the resting surface style.
