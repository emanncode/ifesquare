---
name: ifesquare-design
description: Design system guidelines, Tailwind CSS v4 tokens, typography, shadcn/ui component usage, and responsive styling for Ifesquare.
---

# Ifesquare Design System & UI Guide

## Overview

Ifesquare's frontend uses modern, clean, utility-driven styling built on **React 19**, **Tailwind CSS v4**, and **shadcn/ui** (Radix UI primitives).

The UI is optimized for daily shop operations: fast entry on mobile devices (smartphones, tablets) and detailed analysis on desktop browsers.

> **Status: current code, not approved design.** The values below describe the implemented frontend so code stays internally consistent. They are not an approved visual direction. The 2026-12-09 workflow reset placed the UI under redesign; visual, layout, and component decisions are pending Stage 5 approval. Do not cite this skill as design authority.

## Design work: strict reference standard

Before any visual decision, read the canonical page's **Design reference standard (strict)** and the shared `design-methodology` skill. The operative sequence:

1. Screen contract → 2. wireframe → 3. foundations with their own references → 4. leading set of at least ten components → 5. three to five references per component, one pass → 6. assembly from settled components only → 7. verification → 8. owner-approved promotion.

- No visual decision without a real reference showing that element, or an earlier approved decision.
- Never cite an unopened source; record product, platform, screen, URL, and access date.
- Foundations before components; components before screens. Assembly adds no new decisions.
- Records live in the project's Notion Design Record.
- Mobile OS chrome comes from the shared kit. The current target is the iPhone 18 Pro Max light frame at 440×956 (62/34 insets); Android is deferred and no Android chrome is drawn.
- Plain `.pen` files do not share live components. `components.pen` → `screens.pen` needs a verified `.lib.pen` library or a recorded copy/sync step.

The tokens and component notes in this file are implementation facts, not design approval.

---

## Typography

- **Primary Font**: `Inter Variable` (loaded via `@fontsource-variable/inter`).
- **Hierarchy**:
  - Headings: `font-semibold` or `font-bold` (H1: `text-2xl`, H2: `text-xl`, H3: `text-lg`).
  - Metric Values / Numbers: Tabular figures, bold weights (`font-bold`, `text-3xl`).
  - Body Text: `text-sm` or `text-base` for standard readability.
  - Secondary/Caption Labels: `text-xs font-medium text-muted-foreground`.

---

## Color System & Tokens

Ifesquare uses Tailwind CSS v4 CSS variables configured in `frontend/src/index.css`:

- **Primary Brand**: green `--primary: oklch(0.55 0.15 150)` (light) / `oklch(0.7 0.14 150)` (dark), with `--primary-foreground` near-white in light mode. Earlier notes calling the primary `slate-900` (`#0f172a`) are stale.
- **Accents**: green-tinted sidebar primary matching `--primary`.
- **Semantic Statuses**:
  - **Success / Positive Sales**: Emerald / Green (`emerald-600` / `emerald-500`) for revenue gains, healthy stock, and completed day closes.
  - **Warning / Low Stock**: Amber / Orange (`amber-500` / `orange-500`) for low inventory warnings and pending rollover reminders.
  - **Destructive / Error**: Red (`--destructive: oklch(0.577 0.245 27.325)` light, `oklch(0.7 0.18 22)` dark) for negative variances, stockouts, rate limiting, and deactivations.
- **Surfaces**:
  - Background: Crisp off-white in light mode; deep dark surface in dark mode.
  - Cards & Modals: Elevated surface with subtle borders and soft shadows.
  - Muted Surfaces: muted tokens for table headers and inactive tabs.

---

## Component Library (shadcn/ui)

Reusable primitives live in `frontend/src/components/ui/`:
- `Button` (`button.tsx`): Variants: `default`, `outline`, `secondary`, `ghost`, `destructive`. Sizes: `sm`, `default`, `lg`, `icon`.
- `Input` (`input.tsx`): Focus ring, disabled styles, numeric formatting.
- `Dialog` (`dialog.tsx`): Radix UI accessible modal backdrop and panel.
- `Table` (`table.tsx`): Structured ledger table with sticky headers.
- `Card` (`card.tsx`): Header, title, description, content, and footer.
- `Badge` (`badge.tsx`): Status pills (Active, Closed, Offline, Low Stock).

---

## Responsive & PWA Layout

- **Mobile First**: Single-column layout with quick thumb access for stock counting. Large numeric inputs with `inputmode="numeric"`.
- **Desktop Grid**: Sidebar navigation on the left, top metric summary cards, and multi-column ledger table.
- **Offline Indicator**: A persistent banner or header badge indicates when the PWA is operating in offline mode with unsynced mutations queued in IndexedDB.
- **Reference Designs**: None approved. The former `design/*.pen` files were empty placeholders and the previous dashboard mockup was removed. New screens are designed under the global lifecycle and approved before implementation.
