# Figure 8 Finds — Visual Design System

## Visual direction

**Northern Field Guide** presents Figure 8 Finds as a considered gear-discovery
guide for Canadian anglers. It pairs an editorial serif and warm paper tones
with confident evergreen navigation, copper accents, and existing fishing
photography. Clear search and product comparison remain more important than
decoration.

The design takes principles from Stripe's information hierarchy, Arc’teryx's
image-led outdoor storytelling, and Rab's product discovery. It does not copy
their layouts, identity, or artwork.

Prices, retailers, locations, distance, shipping, availability, and account
access are mock or preview-only. Nothing in this frontend is presented as live
or verified.

## Color palette

| Token | Value | Use |
|---|---|---|
| `paper` | `#f4f0e7` | Warm editorial surfaces |
| `paper-light` | `#fbf9f3` | Main canvas and light cards |
| `paper-deep` | `#e9e3d6` | Closing panels and secondary surfaces |
| `forest` | `#183b2b` | Primary brand, headings, and actions |
| `forest-light` | `#2b5940` | Hover state for primary actions |
| `moss` | `#61745b` | Secondary outdoors accent |
| `copper` | `#a95435` | Editorial emphasis, links, and focus |
| `ochre` | `#d3a34f` | Restrained supporting accent |
| `ink` | `#202821` | Main text |
| `muted` | `#626b61` | Supporting text |
| `line` | `#d8d6c8` | Dividers and control borders |
| `water` | `#dce7e1` | Comparison surface |

These are defined in the shared Tailwind theme in `src/styles/global.css`.
Maintain readable contrast; reserve copper and mono treatments for accents and
short labels rather than long copy.

## Typography

- **Display:** `"Iowan Old Style"`, `"Palatino Linotype"`, `"Book Antiqua"`,
  Georgia, serif. Use for page titles, section headings, and category names.
- **Interface:** `"Avenir Next"`, Avenir, `"Segoe UI"`, sans-serif. Use for body
  copy, forms, navigation, product details, and prices.
- **Utility labels:** `"SFMono-Regular"`, Consolas, `"Liberation Mono"`,
  monospace. Use sparingly for uppercase eyebrows and compact metadata.
- Headings use a fluid scale and tight line height; body copy remains around
  16px, with supporting product copy at 14px or larger. Small uppercase labels
  are secondary metadata, not the only way important information is conveyed.

## Spacing and layout

- Use a consistent quarter-rem rhythm for component spacing: common steps are
  `0.5rem`, `0.75rem`, `1rem`, `1.25rem`, `1.5rem`, and `2rem`.
- Page content uses a maximum width of `1240px` with `1.25rem` minimum side
  gutters. Long-form copy is constrained for comfortable reading.
- Section spacing is fluid, using `clamp()` to reduce vertical padding on small
  screens and preserve editorial breathing room on larger screens.
- Borders are thin and purposeful. Use flat paper surfaces, dividers, and
  image-led composition instead of adding shadows or rounded cards by default.

## Navigation

- Desktop navigation contains Home, Categories, Retailers, About, and a
  prominent **Browse gear** action.
- Mobile navigation uses a native, keyboard-operable disclosure with the same
  routes and clear open/closed state.
- Account-preview pages are reachable from the footer and are not presented as
  real authentication.
- Active navigation, visible keyboard focus, and comfortable touch targets are
  maintained across viewports.

## Buttons and inputs

- Primary actions use forest green with white text; secondary actions use a
  paper surface or a forest outline.
- Standard buttons and form controls have a minimum height of `48px`; compact
  navigation actions remain at least `42px`.
- Inputs use white surfaces, a light border, and clear labels. Focus uses a
  visible `3px` copper outline.
- Hover transitions are subtle and short. Motion is disabled or reduced when
  `prefers-reduced-motion` is enabled.

## Category and product cards

- Category cards pair a wide, cropped photo with a concise title, short
  description, and explicit category link. On mobile, cards use a two-column
  layout for faster discovery.
- Product cards keep name, category, description, mock price, and comparison
  action in a consistent order.
- Exact item photos are distinguished from **Illustrative photo** imagery.
  Existing lifestyle/category photographs are not represented as verified
  product photography.
- Product prices and offer counts are labelled as examples, and the catalogue
  retains a prominent notice that its data is not live or verified.

## Imagery and asset handling

- Retain the existing Figure 8 Finds logo, pike hero, lure photo, and fishing
  category photography. Original assets remain under `public/assets/`.
- The existing photographs have responsive WebP derivatives under
  `public/assets/optimized/`: category imagery at 480px and 960px widths, and
  the pike image at 720px and 1200px widths. `<img srcset>` and `sizes` select
  an appropriate derivative; the original assets are preserved.
- The hero image loads at high priority. Below-the-fold category and product
  images are lazy-loaded and decoded asynchronously.
- Keep original image proportions and crop with `object-fit: cover` only when
  the layout requires it. Do not invent imagery or imply that mock listings are
  verified inventory.

## Responsive behavior

- **Mobile (390px):** stacked editorial hero and search; two-column category
  discovery; compact two-column catalogue filters with full-width search,
  location, and shopping-mode fields; single-column product cards.
- **Tablet (768px):** balanced two-column forms and product cards, with content
  and navigation sized for touch.
- **Desktop (1440px):** two-column home hero, multi-column category and product
  grids, and a four-column catalogue filter arrangement.
- Tables retain their full content and can be scrolled horizontally on narrow
  screens, with an adjacent usage hint.

## Interaction and accessibility

- Keep the site static and independently functional with typed local mock
  data. Search, filters, sorting, and up-to-three-item comparison run in the
  browser; there are no API, backend, or geolocation calls.
- Use semantic landmarks, one page-level heading, labelled form controls,
  descriptive image alternatives, keyboard-operable navigation, and visible
  focus states.
- Respect reduced-motion preferences. Do not use scroll hijacking, forced
  animations, or decorative motion that interferes with browsing.
