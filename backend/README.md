# Figure8Finds Go backend

The backend is a Go command-line scraper. It currently crawls the SAIL fishing rods collection by default, returning one result per product variant with exact prices and online, pickup, and store availability. SAIL collection categories can also be selected through the scraper package. The generic Playwright fetcher remains separate for retailers that require browser-rendered pages.

## Requirements

- Go 1.26 or newer
- Chromium and Playwright's system dependencies for rendered-page fetching

Run the SAIL crawl from this directory:

```sh
go run ./cmd/figure8finds
```

Run the tests:

```sh
go test ./...
```

Install the Playwright browser used by the generic page fetcher:

```sh
go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 install chromium
```

The scraper enforces a two-second minimum interval between SAIL requests, uses a 60-second HTTP timeout, and reads at most ten pages of 25 products for a collection.
