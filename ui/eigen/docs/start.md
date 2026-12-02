---
title: "Eigen UI"
description: "Native HTML, CSS and JS for any stack."
group: "Start"
order: 1
---

## Get started

### 1. Get the folder

```text
ui/eigen/ in this repo. Upstream (axadrn/moin, folder ui/) is gone; this copy is the source of truth.
```

### 2. Link it

```html
<link rel="stylesheet" href="ui/eigen.css">
<script src="ui/eigen.js"></script>
```

### 3. Copy a block

Open the [blocks](/ui/blocks), copy a whole page, and change what you need. Use it as plain HTML, or turn it into components of your stack.

## Where everything lives

```text
ui/
├── eigen.css       loads everything
├── eigen.js        small behaviors
├── theme.css      colors, spacing, corners
├── layout.css     stack, row, grid, page
├── components/    one CSS file per component
├── icons.css      icon classes
├── icons/         SVG files
├── docs/          one page per component
├── examples/      one file per example
├── blocks/        whole pages to copy
├── CHANGELOG.md   what changed
├── LICENSE        the license
└── README.md
```

## How it is built

- **[Blocks](/ui/blocks)**: whole pages to start from.
- **[Components](/ui/components)**: buttons, lists, cards.
- **[Layout](/ui/layout)**: where things stand.
- **[Stacks](/ui/stacks)**: Eigen UI in Go, Rails, Laravel, Django, React and more.
- **[Theme](/ui/theme)**: colors, spacing, corners.

## The rules

- **A value exists once**, in `theme.css`.
- **A later layer wins**. CSS does that by itself, with layers.
- **A page is only HTML**: `eigen-` classes, and no CSS of its own.
- **One dial, everything follows**. Turn the radius and every corner moves.
- **It is your code**. Copy the folder into your repo and change what you want.

## In your language

The same two buttons in each one. Every language prints this HTML.

### HTML

```html
<div class="eigen-row" data-gap="2">
  <button type="button" class="eigen-button" data-kind="primary">Deploy</button>
  <button type="button" class="eigen-button">Cancel</button>
</div>
```

### templ

```templ
type Kind string

const Primary Kind = "primary"

type ButtonProps struct {
	Kind  Kind
	Attrs templ.Attributes
}

templ Button(p ButtonProps) {
	<button
		type="button"
		class="eigen-button"
		if p.Kind != "" {
			data-kind={ string(p.Kind) }
		}
		{ p.Attrs... }
	>
		{ children... }
	</button>
}

templ Actions() {
	<div class="eigen-row" data-gap="2">
		@Button(ButtonProps{Kind: Primary}) {
			Deploy
		}
		@Button(ButtonProps{}) {
			Cancel
		}
	</div>
}
```

### Go

```go
const page = `
{{define "button"}}<button type="button" class="eigen-button"{{if .Kind}} data-kind="{{.Kind}}"{{end}}>{{.Label}}</button>{{end}}

<div class="eigen-row" data-gap="2">
  {{template "button" .Deploy}}
  {{template "button" .Cancel}}
</div>`

type Button struct{ Kind, Label string }

func main() {
	template.Must(template.New("page").Parse(page)).Execute(os.Stdout, map[string]Button{
		"Deploy": {Kind: "primary", Label: "Deploy"},
		"Cancel": {Label: "Cancel"},
	})
}
```

### Ruby

```erb
require "erb"
include ERB::Util

def button(label, kind: nil)
  data = kind ? %( data-kind="#{h kind}") : ""
  %(<button type="button" class="eigen-button"#{data}>#{h label}</button>)
end

puts ERB.new(<<~PAGE).result
  <div class="eigen-row" data-gap="2">
    <%= button("Deploy", kind: "primary") %>
    <%= button("Cancel") %>
  </div>
PAGE
```

### Python

```python
{% macro button(label, kind="") -%}
<button type="button" class="eigen-button"{% if kind %} data-kind="{{ kind }}"{% endif %}>{{ label }}</button>
{%- endmacro %}

<div class="eigen-row" data-gap="2">
  {{ button("Deploy", kind="primary") }}
  {{ button("Cancel") }}
</div>
```

### PHP

```php
<?php
function button(string $label, string $kind = ''): string {
    $data = $kind ? ' data-kind="' . htmlspecialchars($kind) . '"' : '';
    return '<button type="button" class="eigen-button"' . $data . '>' . htmlspecialchars($label) . '</button>';
}
?>
<div class="eigen-row" data-gap="2">
  <?= button('Deploy', kind: 'primary') ?>
  <?= button('Cancel') ?>
</div>
```

### Rust

```rust
use maud::{html, Markup};

fn button(label: &str, kind: Option<&str>) -> Markup {
    html! { button.eigen-button type="button" data-kind=[kind] { (label) } }
}

fn actions() -> Markup {
    html! {
        .eigen-row data-gap="2" {
            (button("Deploy", Some("primary")))
            (button("Cancel", None))
        }
    }
}
```
