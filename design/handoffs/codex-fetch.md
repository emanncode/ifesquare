# Codex fetch brief — missing references

Purpose: Codex finds and downloads three missing references. It makes no design decisions, writes no records, and changes no existing file. Verification happens after the files land.

Replace `design/handoffs/codex-reference-pass.md` with this. Paste the block below into Codex, then hand back the files and the table.

---

Fetch three missing design references for IfeSquare and put them in the folder. Do not design anything, do not edit other files, do not write to Notion or git.

**Read first:** `design/references/INDEX.md`, section *Gaps*. It lists what already exists, so you do not re-find it.

## The three files

1. `r3-results-<product>.png` — a CSV or spreadsheet import **result** screen that shows rows which **failed**, each with a stated reason (unknown SKU, bad price, duplicate, missing unit), alongside rows added and rows skipped. Counts alone are not enough.
2. `r2-ledger-<product>.png` — a shipped **iOS app** screen showing one inventory item's movement for a day: opening, received, sold, closing, or the nearest real equivalent.
3. `r11-insight-<product>.png` — a shipped **iOS app** card that states a computed finding **in words**, for example "closing count dropped three days running", with the figure it rests on. A bare number or a chart is not enough.

Replace `<product>` with the product's name in lowercase, hyphens for spaces.

Files 2 and 3 need a visible screen width of **at least 880 px** (a 440 pt device at 2×), so proportions can be measured. If nothing that wide exists, save the widest you find and say so.

## Source rules

- Free sources only. No subscription, no trial that asks for payment details.
- Order: Pixlpin, then SaaSFrame, Pinterest, Dribbble, Mobbin free tier, Refero, Nicelydone, Figma Community, Behance, then public product pages and live apps.
- Never app-store listings, store product pages, or screenshot packs.
- Browse signed in. Note whether a page was gated.
- Save the image at the highest width the source serves. Do not upscale, crop, or edit. Keep the original file type.
- Open the image before saving it and confirm it shows the element. A page's Open Graph card, a gallery thumbnail, or the gallery's own marketing mockup does not count.

## What to report back

A table, one row per saved file:

| File | Source page URL | Product | Platform | Visible size | Access date | Signed in | Shows, in one sentence | Limit |

Then two short lines:

- Which searches you made that returned nothing, with the site, the query, and whether you were signed in.
- Which of the three you could not satisfy, and whether that is "not found" or "found but below 880 px".

Do not describe a screen you did not open. If a source would not load, say so.
