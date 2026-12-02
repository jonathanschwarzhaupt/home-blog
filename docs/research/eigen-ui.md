# Research: Eigen UI (forked moin UI) as the replacement for templui + Tailwind

Scope: what the vendored kit in `ui/eigen/` is, how it is built, and what moving this repo's frontend from templui (shadcn-templ) + Tailwind onto it takes. Source: `axadrn/moin@2338eb36`, folder `ui/`, unpacked from the archive the author kept after upstream removed the folder. The kit is now owned code: the `moin-` prefix became `eigen-` (see `ui/eigen/README.md`).

## What it is

- About 280 files and 1.3 MB, almost all of it reference material. What ships at runtime is `eigen.css` (imports only), `theme.css`, `layout.css`, `icons.css`, `components/*.css` (45 files), `eigen.js` (550 lines, no dependencies) and `icons/*.svg` (42 icons).
- `docs/` holds one page per component, `examples/` one snippet per example, and `blocks/` 35 whole pages (landing, blog, docs, pricing, changelog, empty and not-found states, and more). Blocks open straight from disk.
- No build step and no Tailwind. A page is HTML with `eigen-` classes, and variants are data attributes: `class="eigen-button" data-kind="primary"`, `data-gap="2"`, `data-cols="3"`.

## How it is built

- **Three CSS layers**, `eigen-theme, eigen-layout, eigen-components`, declared once in `theme.css`. A later layer wins without specificity fights, and any unlayered page CSS beats all three.
- **One value, one place.** `theme.css` is the only file with colors, sizes or motion. Components read only custom properties.
- **Three dials.** `--radius` (every corner is a multiple of it; at 0 everything is square), `--density` (press height, row height, padding) and `--scale` (root font size; everything is in rem).
- **Light and dark in one line per color** with `light-dark()`, and `color-scheme` follows the system. `.dark`/`.light` or `data-theme` overrides it, and `window.eigen.setMode()` stores the choice.
- **Status is the only color.** The default look is iOS-neutral: `#f2f2f7` ground, white cards, ink as the primary color. `--live`, `--running`, `--failed` and `--idle` carry all the hue. Charts default to shades of ink.
- **Behavior via delegated listeners** on `document` (dialogs, `data-confirm`, select, copy, `data-tip`, the ⌘K palette, `<eigen-chart>`, sparkline, calendar). HTML swapped in later works with no init call, so there is no `templ.lifecycle` glue.
- **Layout primitives**: `eigen-stack`, `eigen-row` (`data-between`, `data-wrap`, `data-phone="stack"`), `eigen-grid` (`data-cols="2|3|4|2-1|1-2"`, `data-fit`), `eigen-bento`, `eigen-columns`, `eigen-page` (64rem max, safe-area gutters), `eigen-content` and `eigen-centered`.
- `@view-transition { navigation: auto; }` is on, so page-to-page navigation cross-fades for free.

## Map from this repo's templui usage

| templui (files importing it) | Eigen UI | Gap |
| --- | --- | --- |
| button (13) | `eigen-button` + `data-kind`, `data-quiet`, `data-icon` | none |
| alert (8) | `eigen-alert`, `eigen-notice` | none |
| icon (8; 14 lucide icons) | `eigen-icon eigen-icon-*` (42 SVGs, mask-based) | Missing: pencil, eye/eye-off, egg, mail, mail-plus, linkedin, ellipsis, minus, arrow-left. Add them as SVGs to `icons/` plus one line each in `icons.css`. `git-hub`, `trash`, `check` and `chevron-left` exist. |
| input, textarea, label (5/4/5) | `eigen-field` | none |
| badge (3) | `eigen-badge` (tags), `eigen-status` | none |
| card (2) | `eigen-card` | none |
| dropdown (2) | `eigen-menu` (native `popover`) | No floating-ui, so check placement near viewport edges. |
| popover (2) | native `[popover]` or `data-tip` | Stay Connected's hover popover becomes `data-tip`, and floating_ui_*.js goes. |
| checkbox (1) | `eigen-check` | none |
| `prose` (Tailwind typography, post body) | `eigen-prose` | Restyle it for long-form reading. It is the main reading surface. |

Tailwind is the bigger job: `ui/css/input.css`, the `css/build` and `css/watch` targets, the stale-CSS check in `make audit`, and every utility class in `.templ` files. The 13 vendored templui JS files in `ui/static/js/` go too.

## Fit with this site

- **What fits**: Go/templ-first (`docs/templ.md`), no build step (the `make audit` CSS drift check disappears), and owned code. The `docs/go.md` serving pattern matches `ui/embed.go`.
- **What has to change**: the iOS-neutral look is the opposite of ADR-0005's warm paper, ink, PostHog orange and mustard. The theme is values-only, so the Paper design system below rewrites `theme.css` (plus `--font-*`, a serif or display face if chosen, and JetBrains Mono for chrome) rather than the components. ADR-0005 needs a successor ADR once a direction is picked.
- **Light/dark comes for free** with `light-dark()`. ADR-0005 deferred dark mode, so it becomes a design decision, not an engineering cost.
- **Embedding**: `ui/embed.go` embeds `static` only. Either move the runtime subset under `ui/static/eigen/` or add `//go:embed eigen/*.css eigen/eigen.js eigen/components eigen/icons`, so `docs/`, `examples/` and `blocks/` never reach the binary.

## Suggested order of migration

1. Theme first: write the chosen Paper design system into `ui/eigen/theme.css` and add the missing icons.
2. Layout shell (`layout/base.templ`: bar, page, footer with the beaver lodge rule), then the reader pages (home, posts, post view, projects, about, 404).
3. Admin pages, then delete templui components, `ui/static/js/`, Tailwind and the Makefile CSS targets.
4. Successor ADR to 0005, and update `CODING_STANDARDS.md` (component reference: `ui/eigen/docs/` instead of `docs/references/templui/llms.txt`).
