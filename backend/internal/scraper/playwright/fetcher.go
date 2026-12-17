package playwright

import (
	"errors"
	"fmt"

	playwright "github.com/mxschmitt/playwright-go"
)

const (
	navigationTimeoutMillis = 60_000
	selectorTimeoutMillis   = 10_000
)

type Fetcher struct{}

func (Fetcher) FetchRenderedHTML(url, contentSelector string) (html string, err error) {
	driver, err := playwright.Run()
	if err != nil {
		return "", fmt.Errorf("start Playwright: %w", err)
	}
	defer func() {
		if stopErr := driver.Stop(); stopErr != nil {
			err = errors.Join(err, fmt.Errorf("stop Playwright: %w", stopErr))
		}
	}()

	browser, err := driver.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		return "", fmt.Errorf("launch Chromium: %w", err)
	}
	defer func() {
		if closeErr := browser.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close Chromium: %w", closeErr))
		}
	}()

	page, err := browser.NewPage()
	if err != nil {
		return "", fmt.Errorf("create browser page: %w", err)
	}
	if _, err := page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(navigationTimeoutMillis),
	}); err != nil {
		return "", fmt.Errorf("navigate to %s: %w", url, err)
	}
	if err := page.Locator(contentSelector).First().WaitFor(playwright.LocatorWaitForOptions{
		Timeout: playwright.Float(selectorTimeoutMillis),
	}); err != nil {
		return "", fmt.Errorf("wait for selector %q at %s: %w", contentSelector, url, err)
	}
	html, err = page.Content()
	if err != nil {
		return "", fmt.Errorf("read rendered HTML from %s: %w", url, err)
	}
	return html, nil
}
