# Landing — mini showcase site

A small multi-section site built with GoVex: sticky header with anchor navigation, hero, filterable project grid, services cards and a contact form.

What it shows:

- Multi-file components: `core/components/Site.gox` (`mod ui`) imported from `core/App.gox` with `from "ui" use { ... }`
- `state` and `@go(for ...)` / `@go(if ...)` for the project filter and the contact form
- Two-way input binding with `bind=`
- `govex/styles`: typed styles with `Sm`, `Hover`, `Focus` and `Dark` variants, `AutoGrid`, `Col` and `Merge`
- Dark mode toggle with `@js(...)`

Run it from the root of the GoVex repository:

```bash
go run ./cmd/govex dev examples/landing --port 6543
```

Build a standalone binary:

```bash
go run ./cmd/govex build examples/landing -o dist/landing
./dist/landing
```
