# Testing Thunderdome

In effort to maintain a stable application Thunderdome is supported by automated testing

## End to End Testing

[Playwright](https://playwright.dev/) is used for End to End testing of Thunderdome, keep tests atomic!

```bash
cd e2e
npm ci
npx playwright install --with-deps
npm test
```

The same Playwright setup also captures the product screenshots for the landing pages, see
[e2e/screenshots](../e2e/screenshots/README.md).

## Frontend Unit Testing

Frontend unit tests are run with [Vitest](https://vitest.dev/) and use
[Playwright](https://playwright.dev/) browser automation for Svelte component testing via
[vitest-browser-svelte](https://github.com/sanderdl/vitest-browser-svelte).

If not already installed, install UI deps and Playwright

```bash
cd ui
npm ci
npx playwright install --with-deps
```

Then you can run tests

```bash
task test-ui
```

`npm test` in `ui/` runs the whole suite with coverage. Browser mode runs test files one at a time, so for a quicker
full run use `test:fast`, which splits the suite into parallel shards without coverage. It defaults to one shard per
4 CPUs, between 2 and 8.

```bash
npm run test:fast
npm run test:fast -- --shards=4
```

### Conventions for Frontend Unit Tests

- Refer to [vitest-browser-svelte documentation](https://github.com/sanderdl/vitest-browser-svelte) for Svelte component testing patterns
- Test files are named `{componentName}.test.ts`
- Test files can be placed either:
    - Alongside source files as `{componentName}.test.ts`
    - In `__tests__` folders: `ui/src/pages/__tests__/*.test.ts` corresponds to `ui/src/pages/*.svelte`
- Tests run in a Playwright browser environment (Chromium by default)

## Go Unit Testing

Run `task test-go` to run go tests