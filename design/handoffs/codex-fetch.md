# Codex fetch brief

Codex's role on IfeSquare is fetch-only: find real screens, save the files, report provenance. It makes no design decisions, writes no records, and changes no other file. The agent that admits a file opens it and verifies it.

Run one pass at a time. Paste the block for the pass that is open, then hand back the files and the table.

Output folder: `design/references/incoming/` (create if missing).

---

## Pass 1 — foundations evidence (current stage)

```
Work in /home/emanncode/Documents/projects/ifesquare.
Save files in design/references/incoming/ (create if missing). Do not edit other files,
do not design anything, do not write to Notion or git.

Goal: evidence for a visual foundation decision (colour, type, spacing, radius, borders,
icons). I need shipped product screens from FIVE visibly different visual directions.
Not five variations of the same look.

Find one screen per direction, from these apps, any of them, whichever you can actually open:
  direction 1, dense data tool:      Linear, Stripe dashboard, Ramp
  direction 2, calm consumer finance: Monzo, Revolut, Wise
  direction 3, editorial/typographic: Notion, Things, Craft
  direction 4, bold high contrast:    Gumroad, Cash App
  direction 5, shop/ops utility:      Shopify admin mobile, Square Dashboard, Lightspeed

What the screen must show: a list of items AND at least two controls (button, input, toggle),
so type scale, spacing rhythm, corner radius, dividers and icon weight are all visible.

Rules:
- Shipped product UI only. No app-store listing, no store product page, no marketing mockup,
  no Dribbble concept shot.
- Phone screens preferred (this product is a 440 pt iPhone PWA). If you take a desktop screen,
  say so and use it only for colour and type evidence.
- Save the image at the highest width the source serves. Do not crop, upscale or edit.
- Open the image before saving and confirm it is the app screen.

Name files: f1-<app>.png, f2-<app>.png, ... f5-<app>.png

Report back a table:
| File | Source page URL | App | Platform | Visible size (wxh) | Access date | Signed in | What is visible |
Then one line per direction saying why that app represents that direction in your judgement.

If you cannot reach one of the five directions, say which and what you tried. Do not substitute
a second screen from the same app.
```

Acceptance test: five files, five different products, five different visual directions, each showing a list plus at least two controls. A gallery's own marketing image is not the app screen. Pixlpin's 480 px is acceptable for anatomy; record the width, because exact measurement needs 880 px or more.

---

## Pass 1b — the last two directions

Run this only after Pass 1. Directions 1, 2 and 3 are admitted: Stripe (SaaSFrame), Monzo (Pixlpin) and Notion (Pixlpin). Do not re-fetch them.

```
Three of the five directions are already captured. Fetch the last two. Do not stop after one.
The pass is complete only when both files exist, or both directions have a documented
not-found result.

4. bold high contrast — Gumroad, Cash App. Pixlpin first, then the product's public pages.
   Look for saturated colour fields, heavy type, high-contrast surfaces.
5. shop/ops utility — Shopify admin mobile, Square Dashboard, Lightspeed. Try SaaSFrame and
   the product's public admin pages. App-store listings are forbidden.

   The first attempt at direction 5 stalled on vendor sites that gate or JS-load their help
   images. Widen the ladder rather than repeating it. Any real admin or ops screen from a
   shop, inventory, order or point-of-sale product qualifies — the direction is "shop/ops
   utility", not three named apps. Worth trying, in order:
   - Square and Lightspeed help articles rendered in a browser, capturing the embedded
     screenshot itself (not the surrounding article).
   - WooCommerce, Odoo, ERPNext or Medusa admin screens published in their own docs or demo
     pages.
   - Pixlpin's shop and business category, if it carries one.
   A help-doc screenshot is acceptable when it shows the real product UI. An annotated
   walkthrough image with arrows and captions drawn over it is not.

Each screen must show a list of items AND at least two controls (button, input, toggle).
Phone screens preferred. Save at the highest width the source serves; 480 px is acceptable
for anatomy, but say the width. Do not crop, upscale or edit. Open the image before saving
and confirm it is the app screen.

Name files: f4-<app>.png, f5-<app>.png.

Report a table with one row per file: file, source page URL, app, platform, visible size,
access date, signed in, what is visible, limit.

The source page URL is required. A file without it cannot be admitted, because the board has
to record where the evidence came from. If you reached a screen from a gallery, give the exact
gallery page you were on, not the gallery's front page.

For any direction with no qualifying file, report the exact site, query, access state and
date. "Checked and did not save" is not a not-found result. Do not substitute a second
screen from the same app. Do not design anything, edit other files, or write to Notion or git.
```

Acceptance test: two new files from two different products, or two documented not-founds with the site, query, access state and date. A checked gallery that produced no file is not a not-found result.

---

## Pass 2 — three missing component references

```
Work in /home/emanncode/Documents/projects/ifesquare.
Save files in design/references/incoming/ (create if missing). Do not edit other files,
do not design anything, do not write to Notion or git.

Fetch three missing design references. The existing library is design/ifesquare-reference.pen;
its Gaps group names what is missing. Do not re-find what is already there.

## The three files

1. r3-results-<product>.png — a CSV or spreadsheet import result screen that shows rows which
   failed, each with a stated reason (unknown SKU, bad price, duplicate, missing unit), alongside
   rows added and rows skipped. Counts alone are not enough.
2. r2-ledger-<product>.png — a shipped iOS app screen showing one inventory item's movement for a
   day: opening, received, sold, closing, or the nearest real equivalent.
3. r11-insight-<product>.png — a shipped iOS app card that states a computed finding in words,
   for example "closing count dropped three days running", with the figure it rests on. A bare
   number or a chart is not enough.

Replace <product> with the product's name in lowercase, hyphens for spaces.

Files 2 and 3 need a visible screen width of at least 880 px (a 440 pt device at 2x), so
proportions can be measured. If nothing that wide exists, save the widest you find and say so.

## Source rules

- Free sources only. No subscription, no trial that asks for payment details.
- Order: Pixlpin, then SaaSFrame, Pinterest, Dribbble, Mobbin free tier, Refero, Nicelydone,
  Figma Community, Behance, then public product pages and live apps.
- Never app-store listings, store product pages, or screenshot packs.
- Browse signed in. Note whether a page was gated.
- Save the image at the highest width the source serves. Do not upscale, crop, or edit.
  Keep the original file type.
- Open the image before saving it and confirm it shows the element. A page's Open Graph card,
  a gallery thumbnail, or the gallery's own marketing mockup does not count.

## What to report back

A table, one row per saved file:

| File | Source page URL | Product | Platform | Visible size | Access date | Signed in | Shows, in one sentence | Limit |

Then two short lines:

- Which searches you made that returned nothing, with the site, the query, and whether you were
  signed in.
- Which of the three you could not satisfy, and whether that is "not found" or "found but below
  880 px".

Do not describe a screen you did not open. If a source would not load, say so.
```

Acceptance test: each file is the named element, on the stated platform, at the widest size the source serves. A correct product with the wrong screen is a rejection, not a near miss.
