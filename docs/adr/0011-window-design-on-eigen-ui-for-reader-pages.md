# Reader pages move to the "Window" design, built on Eigen UI

Supersedes ADR-0005 for the reader-facing pages. The design lives in Paper ("jonathan.dev · Eigen design system", page "Site · Window"): the clay beaver valley full-bleed behind a floating card about me, a glass nav pill with the beaver as its mark, and one warm palette (sand `#f6f3ee`, cream cards `#fffdf9`, bark ink `#1f1b17`, the beaver `#8c4a1f` as the only accent). Type is Inter, self-hosted next to JetBrains Mono.

The pages are built on Eigen UI (`ui/eigen/`, our fork of moin UI, see `docs/research/eigen-ui.md`) instead of templui + Tailwind:

- `ui/eigen/theme.css` holds the palette, fonts and radius (`--radius: 0.875rem`, so the 7/14/21/28px corners in Paper are its ×0.5/×1/×1.5/×2). It is light only for now (`color-scheme: light`); the dark values stay in the file.
- The runtime part of `ui/eigen` is embedded and served at `/eigen/`; `docs/`, `examples/` and `blocks/` are not.
- `ui/static/css/site.css` holds the page layout. It is unlayered, so it wins over Eigen's layers without specificity fights.
- `layout.Shell`/`layout.Page` (`ui/templ/layout/site.templ`) are the new shell. Admin pages keep `layout.Base` and Tailwind until they move over; then templui, Tailwind and the CSS Makefile targets go.

Copy that changes a few times a year (the me card, Experience, Work with me) lives in `ui/templ/pages/blog/site_copy.go`, not the database. The highlights inside a role are called highlights, not projects, so they don't collide with the domain's Project.

## Consequences

- `eigen.css` @imports one file per component, about 40 requests per first page load. The per-client rate limiter (burst 4) would reject most of them, so `/static/` and `/eigen/` are exempt from it; pages, which hit the database, are still limited. Bundling Eigen's CSS into one file is a later improvement, not a requirement.
- "Notes" is only the label readers see; routes and the domain term stay Post (`/posts`).
- New routes: `/experience` (skills from the database, the rest from code) and `/work-with-me` (static).
