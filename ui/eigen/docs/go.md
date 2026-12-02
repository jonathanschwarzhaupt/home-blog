---
title: "Go"
description: "Eigen UI in a Go app with html/template: plain HTML and CSS, served by net/http. No build step."
group: "Stacks"
order: 1
---

Go's standard library is enough: `net/http` serves the folder, `html/template` fills in your data.

## 1. Get the folder

```text
ui/eigen/ in this repo. Upstream (axadrn/moin, folder ui/) is gone; this copy is the source of truth.
```

## 2. Link it

```go
// Serve the folder at /ui/.
mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServer(http.Dir("ui"))))
```

## 3. Use it

A list of apps, each a row that opens its page:

```html
<!-- In the <head> of your layout template -->
<link rel="stylesheet" href="/ui/eigen.css">
<script src="/ui/eigen.js" defer></script>

<section class="eigen-card">
  <div class="eigen-list">
    {{range .Apps}}
    <a href="/apps/{{.Slug}}" class="eigen-item">
      <div class="eigen-item-text">
        <div class="eigen-item-name">{{.Name}}</div>
        <div class="eigen-item-note">{{.Status}}</div>
      </div>
      <i class="eigen-chevron"></i>
    </a>
    {{end}}
  </div>
</section>
```

Every other component works the same way: copy its HTML from its page and fill in your data.

To ship one binary, put the folder in an `embed.FS` and serve it with `http.FileServerFS`.
