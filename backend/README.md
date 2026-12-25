# Figure8Finds Go backend

The backend is a Go command-line scraper. It crawls SAIL fishing rods and Bass Pro fishing rods, using Playwright-rendered pages to extract product names, prices, URLs, and images; SAIL also includes online, pickup, and store availability. SAIL collection categories can also be selected through the scraper package.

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

The SAIL scraper enforces a two-second minimum interval between page navigations and reads at most ten collection pages. The Bass Pro scraper requests up to 108 results from its fishing-rods listing.
