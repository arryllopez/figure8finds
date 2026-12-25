# Figure8Finds Go backend

The backend is a Go command-line scraper. It currently crawls the SAIL fishing rods collection by default, reading product cards from the browser-rendered collection page and returning product prices and online, pickup, and store availability. SAIL collection categories can also be selected through the scraper package. The generic Playwright fetcher remains available to other retailers that require browser-rendered pages.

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

Install the Playwright browser used by the SAIL scraper:

```sh
go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 install chromium
```

The scraper uses Playwright for product-card and availability pages, enforces a two-second minimum interval between SAIL page navigations, and reads at most ten collection pages.
