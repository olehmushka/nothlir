# Tests in a real browser

These tests open the whole application in Chromium, as a user does. Keep them few: each epic adds its main path here,
and details belong in the tests of `web/` and `server/`.

You need Docker with Compose, or Podman with a Compose program, and Node.js 26 or later. Run this from the repository root:

```sh
docker compose up --build --detach --wait
npm --prefix e2e ci
npm --prefix e2e test
docker compose down
```

Two tests follow the main path of an epic: `main-path.spec.ts` for E002 and `link-family.spec.ts` for E003. They restart the
server and read the table of changes with `docker compose`. So they run alone, one after the other, after all other tests
have passed. To run only one of them, run `npm --prefix e2e test -- --project=main-path --no-deps`, or the same with
`--project=link-family`.

The first test run downloads Chromium. If Chromium does not start on a new Linux computer, install the system packages
that it needs with `npm --prefix e2e exec -- playwright install-deps chromium`.

When a test fails, its screenshot and trace are in `e2e/test-results/`. In CI, they are in the `test-results` file of the
workflow run. To open a trace, run `npm --prefix e2e exec -- playwright show-trace <path to trace.zip>`.
