# nxtgo

Run one command, get TypeScript types and Zod schemas from your Go route handlers. Built for Next.js `route.go`.

> Status: early development (M0). Nothing to install yet.

## Idea

```bash
npx nxtgo
```

nxtgo reads the standard `net/http` code in your `route.go` files and generates TypeScript types, and optionally Zod schemas, for everything those routes receive and return. No annotations, no runtime package, no new code in your Go.

When it cannot infer a type with certainty, it emits `unknown` and tells you exactly where and why. It never guesses.

## Documentation

All project documentation lives in [documentation/](./documentation/). Start with [context.md](./documentation/context.md) and [product.md](./documentation/product.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

MIT
