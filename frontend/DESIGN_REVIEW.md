# Figure 8 Finds — Design Review

## Round 1 — Audit and direction

### Scope and browser findings

Reviewed all 12 public routes at 1440×1000, 768×1024, and 390×844 against the
production preview. Captured desktop and mobile route contact sheets plus
full-page home and catalogue screenshots in
[`design-review/screenshots/round-1/`](design-review/screenshots/round-1/).

The site is a Canadian fishing-gear discovery and comparison demo. Its core flow
is a local mock-data search, category browse, retailer discovery, and comparison
of example offers. The existing pike identity, warm paper/evergreen/copper
palette, editorial serif, and fishing photography are distinctive and worth
retaining.

The audit covered all required viewports. No horizontal overflow, broken images,
unlabeled form fields, missing image alt text, console errors, or failed network
requests were found. Search, empty state, clear filters, nearby-radius filtering,
sorting, compare limit/clear, category navigation, skip link, and keyboard
operation of the mobile menu passed. The one expected 404 route also rendered
correctly. Production-preview captures avoid the Astro toolbar shown only by
the development server.

### Ten highest-impact weaknesses, ranked

1. **Mobile category discovery is unnecessarily long.** Five large, full-width
   image cards stack vertically on both home and category pages, turning a
   quick browse into a long scroll.
2. **Catalogue photos can be mistaken for exact product photos.** Several
   example listings use category/lifestyle imagery rather than a photograph of
   the named item. The sample-data labels help, but the distinction should be
   more explicit.
3. **The home hero gives the headline too much space on small screens.** The
   large multi-line display type and search form push the pike image well below
   the first interaction.
4. **Catalogue filters compete for equal attention.** Six controls, helper
   copy, and actions form a dense desktop row and a tall mobile stack.
5. **Secondary pages share an overly uniform centered template.** Retailer,
   contact, account-preview, and informational pages use similar large headings
   and small bordered panels, with weak page-specific hierarchy.
6. **The catalogue grid leaves an awkward partial row.** Five sample products
   produce an unbalanced final row, and narrow search results may leave most of
   the desktop grid empty.
7. **Large source images increase page weight.** The existing pike hero and
   fishing-rods photography are approximately 2.5 MB and 1.9 MB respectively;
   responsive, compressed derivatives would improve loading while retaining
   the original assets.
8. **Supporting product text is too small.** Descriptions, offer counts,
   filter hints, and mock-data details often fall below comfortable reading
   sizes, especially on the catalogue and dark comparison section.
9. **Card framing is repeated across unrelated content.** The same border-and-
   panel treatment appears on category, product, legal, and utility content,
   flattening hierarchy.
10. **Demo status is easiest to miss in dense product views.** The global
    disclaimer is clear, but smaller per-card and comparison notes should stay
    legible and adjacent to illustrative prices and listings.

### Visual direction

Continue the approved **Northern Field Guide** identity rather than introduce a
new brand direction. Apply Stripe-inspired clarity and spacing, Arc’teryx-like
photographic restraint, and Rab-like product discovery as principles—not
templates. Keep the existing pike mark, palette, local mock-data behavior, and
useful assets. Improve browsing density and legibility, distinguish
illustrative photos from verified item photography, and use image-led editorial
moments selectively rather than adding decoration.

### Tool availability

The Playwright MCP, Astro documentation MCP, premium-frontend-ui,
accessibility, and web-performance skills were not available in this session.
Playwright CLI was used for browser inspection and interaction testing; the
available `web-design-reviewer` and `frontend` skills guided the audit.

## Round 2 — Major visual improvements

- Reworked shared page headings and content surfaces for clearer left-aligned
  hierarchy, and improved text sizing across category cards, catalogue filters,
  product details, comparison notes, and footer links.
- Made category discovery a compact two-column layout on mobile and balanced
  catalogue filters for desktop and narrow screens.
- Added an **Illustrative photo** marker to mock products that use category or
  lifestyle imagery; retained the actual lure photo for the featured example.
- Generated responsive WebP derivatives from existing photography and added
  `srcset`/`sizes`; originals remain intact. The 12 derivatives total about
  384 KB, compared with about 5 MB for the six source images.
- Kept filter, search, sort, empty-state, comparison, and local mock-data
  behavior unchanged.

Production build passed with 0 Astro errors, warnings, or hints. Playwright
checked all 12 routes at the three requested viewports (36 route/viewport
checks), including search, empty state, filter clear, nearby radius, sorting,
comparison limit/clear, category navigation, skip link, and keyboard-operated
mobile navigation. No layout overflow, broken images, failed requests, or
unexpected console errors were found.

Screenshots: [desktop routes](design-review/screenshots/round-2/contact-desktop.jpg),
[mobile routes](design-review/screenshots/round-2/contact-mobile.jpg),
[home desktop](design-review/screenshots/round-2/home-full-desktop.jpg),
[home mobile](design-review/screenshots/round-2/home-full-mobile.jpg),
[catalogue desktop](design-review/screenshots/round-2/catalog-full-desktop.jpg),
[catalogue mobile](design-review/screenshots/round-2/catalog-full-mobile.jpg).

## Round 3 — Final polish

- Simplified navigation around **Browse gear**, the primary working flow.
  Account-preview routes remain reachable from the footer and are not presented
  as real authentication.
- Matched the hero image preload to the responsive WebP `srcset`, avoiding
  unnecessary requests for the 2.5 MB source PNG.
- Completed a final screenshot review of the major pages at desktop and mobile
  sizes; no critical layout or interaction regressions remain.
- Rebuilt the production site and repeated the full Playwright check. The
  intended 404 test produces one browser 404 console message; there are no
  unexpected console errors, failed requests, or broken images.

Screenshots: [desktop routes](design-review/screenshots/round-3/contact-desktop.jpg),
[mobile routes](design-review/screenshots/round-3/contact-mobile.jpg),
[home desktop](design-review/screenshots/round-3/home-full-desktop.jpg),
[home mobile](design-review/screenshots/round-3/home-full-mobile.jpg),
[catalogue desktop](design-review/screenshots/round-3/catalog-full-desktop.jpg),
[catalogue mobile](design-review/screenshots/round-3/catalog-full-mobile.jpg).

## Remaining limitations

- Product and retailer examples, prices, locations, distance, shipping, and
  availability remain local mock data. Four product cards use explicitly
  labelled category/lifestyle imagery because verified item photography is
  not part of the existing asset set.
- Account access is preview-only. Legal pages remain draft content and need
  review before they could represent real policies.
- Playwright MCP, Astro documentation MCP, and the premium frontend,
  accessibility, and performance skills were unavailable. Playwright CLI and
  the available frontend/design-review skills were used instead.
