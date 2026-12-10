# GoVex Official Website

The official showcase website and documentation portal for **GoVex**, built 100% with GoVex itself (pure Go standard library, zero Node.js, zero external runtime dependencies).

## Development

Validate all `.gox` sources:

```bash
go run ./cmd/govex check website
```

Start the hot-reload dev server:

```bash
go run ./cmd/govex dev website --port 6550
```

Build a standalone production binary:

```bash
go run ./cmd/govex build website -o dist/website
./dist/website
```

## Contributing

See Discussion [#74](https://github.com/newoxanamerym/GoVex/discussions/74) and the open Website issues (`#67`–`#73`).
