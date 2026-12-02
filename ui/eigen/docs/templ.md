---
title: "templ"
description: "Eigen UI with templ in Go: plain HTML and CSS classes in your components."
group: "Stacks"
order: 2
---

Serve the folder with `net/http`, then use the classes in your components.

## 1. Get the folder

```text
ui/eigen/ in this repo. Upstream (axadrn/moin, folder ui/) is gone; this copy is the source of truth.
```

## 2. Link it

```go
mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.Dir("ui"))))
```

## 3. Use it

A list of apps, each a row that opens its page:

```templ
// In the <head> of your layout:
// <link rel="stylesheet" href="/ui/eigen.css"/>
// <script src="/ui/eigen.js" defer></script>

templ AppList(apps []App) {
  <section class="eigen-card">
    <div class="eigen-list">
      for _, app := range apps {
        <a href={ templ.SafeURL("/apps/" + app.Slug) } class="eigen-item">
          <div class="eigen-item-text">
            <div class="eigen-item-name">{ app.Name }</div>
            <div class="eigen-item-note">{ app.Status }</div>
          </div>
          <i class="eigen-chevron"></i>
        </a>
      }
    </div>
  </section>
}
```

Every other component works the same way: copy its HTML from its page and fill in your data.
