# Eigen UI

Native HTML, CSS and JS for the home-blog frontend. No build step, no Tailwind. Own code: *eigen*, as in *Eigentum*.

```html
<link rel="stylesheet" href="eigen.css">
<script src="eigen.js"></script>
```

- `theme.css` holds every value. `layout.css` places things. `components/` has one CSS file per component.
- `docs/` has one page per component. `examples/` has one snippet per example. `blocks/` has whole pages to copy (open them straight from disk).
- Classes, layers and keyframes use the `eigen-` prefix, the event is `eigen:confirmed`, and the global is `window.eigen`.

## Where it came from

This is a fork of moin UI (`axadrn/moin`, folder `ui/`, commit `2338eb36`) by the author of shadcn-templ. Upstream removed the folder, so this copy is the source of truth and there is nothing to upgrade from. On the way in, the `moin-` prefix became `eigen-`, `moin.css`/`moin.js` became `eigen.css`/`eigen.js`, and the guides for non-Go stacks were dropped. Demo text in `blocks/` and `examples/` (such as `moin deploy`) is left as it was.

MIT, see `LICENSE`. Keep the upstream copyright line.
