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
- Shipped product UI only. No store product page, no marketing mockup, no concept shot.
  An app-store listing screenshot is allowed only as a last resort and only when it is an
  unframed, un-annotated in-app screen: label it a vendor capture, and say so in the report.
  It cannot be the only reference for a decision or more than half of a set.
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

## Pass 1c — direction 5 only

Directions 1, 2, 3 and 4 are captured and admitted: Stripe, Monzo, Notion, Gumroad. Do not re-fetch any of them. Only direction 5 is open. Paste the block below.

```
Four of the five directions are captured. Fetch only direction 5: shop / ops utility.

The pass is complete only when one qualifying file exists, or direction 5 has a documented
not-found result.

5. shop/ops utility — a real admin or operations screen from a shop, inventory, order or
   point-of-sale product. The direction is "shop/ops utility", not three named apps.

The first attempt stalled on vendor sites that gate or JavaScript-load their help images.
Do not repeat the same three URLs. Try, in order:
   1. Square or Lightspeed help articles rendered in the browser, capturing the embedded
      screenshot itself rather than the article around it.
   2. WooCommerce, Odoo, ERPNext or Medusa admin screens published in their own docs or
      demo pages.
   3. Pixlpin's shop and business category, if it carries one.
   4. Shopify admin screens anywhere the real UI is shown, not a store listing.

A help-doc screenshot is acceptable when it shows the real product UI. An annotated
walkthrough image with arrows and captions drawn over it is not. An app-store listing
screenshot is allowed only as a last resort and only when it is an unframed, un-annotated
in-app screen — label it a vendor capture.

The screen must show a list of items AND at least two controls (button, input, toggle).
Phone screens preferred. Save at the highest width the source serves, and say the width:
880 px or wider is much more useful than 480 px, because it lets type and spacing be
measured. Do not crop, upscale or edit. Open the image before saving and confirm it is the
app screen.

Name the file: f5-<app>.png

Report a table with one row for the file: file, source page URL, app, platform, visible
size, access date, signed in, what is visible, limit.

The source page URL is required. A file without it cannot be admitted.

If no qualifying screen is found, report the exact site, query, access state and date for
every attempt. "Checked and did not save" is not a not-found result. Do not substitute a
second screen from another direction or a second screen from an already-admitted app. Do not
design anything, edit other files, or write to Notion or git.
```

Acceptance test: one new file from a shop/ops product with a list plus at least two controls, or a documented not-found with the site, query, access state and date for each attempt.

---

## Pass 1d — exact source URL for the Notion capture

No new image is needed. The Notion capture already admitted as `f3-notion.png` came from Pixlpin with the page link left out of the earlier report. This pass recovers that one link. Paste the block below.

```
Four of the five foundations captures have their source page or screen ID recorded. One is
missing it: f3-notion.png, the Notion iOS home screen delivered earlier as direction 3
(editorial/typographic). It is 1179 × 2650 and carries a pixlpin.com watermark.

Find the exact Pixlpin page URL for that capture. Do not fetch a different screen or save
any new image. If your earlier session or report already contains the URL, check that
first.

What the capture shows: the Notion iOS home screen with a page list, a Home pill with chat,
calendar and inbox chips, an AI promo card with a close control and a blue primary action,
a floating search control, an Ask AI field and a compose button. A pixlpin.com bar sits at
the bottom of the image.

Use your own browser, signed in. Find the exact Pixlpin screen page, not just the app
category page. Report:
- the screen page URL and, if Pixlpin shows one, the screen ID
- how you matched it to this capture
- access date and signed-in state

If it cannot be found, report the exact Pixlpin site pages, searches, access state and
date you tried. "Checked and did not save" is not a not-found result. Do not invent a URL,
do not save or edit files, do not design anything, do not write to Notion or git.
```

Acceptance test: one exact Pixlpin screen page URL matched to the capture, or a documented not-found that lists site, search, access state and date.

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
- Order by rank: live product; shipped-screen galleries (consumer patterns start with
  Pixlpin, business tooling with SaaSFrame, then Pinterest, Dribbble, Refero, Nicelydone);
  app-store listing screenshots last and only as unframed, un-annotated in-app screens
  labelled vendor captures; concept work (Figma Community, Behance) never as shipped UI.
- Never store product pages or screenshot packs.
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

---

## Pass 3 — loading skeleton, inline error, and phone-native controls / states

```
Work in /home/emanncode/Documents/projects/ifesquare.
Save files in design/references/incoming/ (create if missing). Do not edit other files,
do not design anything, do not write to Notion or git.

Fetch missing design references for the next component decisions. The existing library is
design/ifesquare-reference.pen; its Gaps group and leading-set board name what is missing.
Do not re-find or overwrite anything already in design/references/. These are phone-first
components for a 440 pt iPhone PWA: shipped phone-native screens are the target. If a target
can only be found as a shipped desktop or mobile-web screen, say so in the report; the design
agent decides whether it is usable.

## The files (in priority order)

1. r15-skeleton-<product>.png — a shipped phone screen showing a loading skeleton: placeholder
   blocks or bars in place of the list or cards while content loads. A spinner, blank screen
   or progress bar is not this element.
2. r5-error-<product>.png — a shipped phone form showing one field's inline validation error:
   an error message attached to that field plus a visible error treatment on the field or its
   label. A page-level banner or toast alone is not enough.
3. r6-switch-<product>.png — a shipped phone settings or list screen with at least two labeled
   rows ending in an on/off switch, showing at least one on and one off state. Up to two files
   from different products.
4. r14-empty-<product>.png — a shipped phone empty state inside the content area: a short
   title, a supporting sentence and a call to action (or a clear reason there is none). Up to
   two files from different products.
5. r16-sheet-<product>.png — a shipped phone bottom sheet or dialog with a title, a short body
   and stacked actions (primary plus cancel/close).
6. r9-metric-<product>.png — a shipped phone summary or metric card: a short label, a prominent
   value and a supporting or delta line; a small chart is optional.
7. r7-select-<product>.png — a shipped phone selection list where rows carry a checkbox or
   check control and both selected and unselected rows are visible (multi-select or recipient
   picking).
8. r13-alert-<product>.png — a shipped phone inline alert or banner sitting in the content flow
   with a status icon and short message. An error or offline state is preferred; a toast that
   floats and disappears is not this element.
9. r11-movement-<product>.png — a shipped phone screen showing one inventory item's movement
   for a single day: opening, received/added, sold/removed, closing, or the nearest real
   daily-stock equivalent with at least three of those quantities visible together.
10. r12-product-<product>.png — a shipped phone list row or card for one catalog product:
    product name plus price, stock or SKU, and a trailing state or action.
11. r18-import-<product>.png — a shipped phone or mobile-web import/upload result screen with
    added, skipped or failed counts and, if possible, row-level failure reasons.

Replace <product> with the product's name in lowercase, hyphens for spaces. Run the numbered
targets in order; if time or access runs out after target 6, stop there and report exactly how
far you got. Do not spend a target's effort on a near-miss element.

## Source rules

- Free sources only. No subscription, no trial that asks for payment details. Do not sign up
  for a paid plan.
- Order by rank: live product; shipped-screen galleries (consumer patterns start with Pixlpin,
  business tooling with SaaSFrame, then Pinterest, Dribbble, Refero, Nicelydone, Mobbin's free
  tier); app-store listing screenshots last and only as unframed, un-annotated in-app screens
  labelled vendor captures; concept work (Figma Community, Behance) never as shipped UI.
- Never store product pages or screenshot packs. A gallery's own marketing mockup is not a
  reference.
- Browse signed in when the source requires it, and note whether a page was gated. A logged-out
  "not found" is not "not found".
- Use only your own built-in browser and web tools. Do not launch Chrome or Chromium, do not use
  Playwright or a debugging port, and do not open or copy the owner's browser profile. The user
  does not want local Chrome running; if your own browser tools are unavailable, report that
  and stop rather than falling back to a local browser.
- Save the image at the highest width the source serves. Do not upscale, crop, or edit. Keep
  the original file type; if the source serves JPEG, save the JPEG bytes and the admission
  step will record the PNG conversion.
- Open the image before saving it and confirm it shows the element. A page's Open Graph card,
  a gallery thumbnail, or a gallery's own marketing image does not count.
- Phone captures should be at least 880 px wide where the source serves them, so proportions
  can be measured. If only a narrower capture exists, save the widest available and record its
  width.

## What to report back

A table, one row per saved file:

| File | Source page URL | Product | Platform | Visible size | Access date | Signed in | Shows, in one sentence | Limit |

Then two short lines:

- Which searches you made that returned nothing, with the site, the query, and whether you
  were signed in.
- For each numbered target you did not satisfy, say "not found", "found but gated", or "found
  but wrong element", with the access state and date; a target you did not reach says so.

Do not describe a screen you did not open. If a source would not load, say so. Do not edit the
reference library or any record.
```

Acceptance test: each saved file is the numbered element on a real shipped app screen from a different product, with an exact source page URL and dimensions; missing targets are reported as gated, not found, wrong element, or not reached, with site, query and access date.

Pass 3 attempt — 2026-12-18: the headless `codex exec` run read this brief, found no files in `design/references/incoming/` beyond `README.md`, then reported its built-in computer-use browser host unavailable and stopped before searching or saving, as instructed. No targets were reached, no images were opened and no files were saved; no local Chrome / Chromium / Playwright fallback was attempted. Retry Pass 3 only when the built-in browser tools are available.

Pass 3 attempt — 2026-12-19 (owner-run, target 1 only): reached target 1 (loading skeleton) as a search only. Pixlpin was searched unsigned-in with `site:pixlpin.com/apps loading skeleton mobile screen app`, `Pixlpin app loading skeleton screen iOS`, and `"Skeleton loading placeholders for the home screen under the selected location header"`. The only candidate was `https://pixlpin.com/apps/swiggy?type=feature-info`, a Swiggy iOS page whose listing text describes home-screen skeleton placeholders under a selected-location header. The page could not be opened and its image could not be inspected: the web viewer reported the page inaccessible and the in-app browser timed out twice. SaaSFrame's loading gallery (`https://www.saasframe.io/patterns/loading-screen`) was also checked and advertises Pro access for further examples, so it was not used. Targets 2–11 were not reached. No image was opened, no file was saved, and no record other than this line and the 2026-12-19 tech log was changed. The Pixlpin Swiggy URL is a retry candidate for target 1, not a capture. Coverage stays 7 ready / 7 with named gaps / 4 under-referenced.
