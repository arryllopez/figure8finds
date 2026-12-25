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

type PageSession interface {
	FetchRenderedHTML(url, contentSelector string) (string, error)
	NavigateAndWait(url, contentSelector string) error
	WaitForSelector(selector string) error
	WaitForAttachedSelector(selector string) error
	PageContent() (string, error)
	Evaluate(expression string) (any, error)
	Close() error
}

func (Fetcher) FetchRenderedHTML(url, contentSelector string) (html string, err error) {
	session, err := NewSession()
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, session.Close())
	}()
	return session.FetchRenderedHTML(url, contentSelector)
}

func NewSession() (PageSession, error) {
	driver, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("start Playwright: %w", err)
	}

	browser, err := driver.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("launch Chromium: %w", err), driver.Stop())
	}

	page, err := browser.NewPage()
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("create browser page: %w", err),
			browser.Close(),
			driver.Stop(),
		)
	}
	return &browserSession{driver: driver, browser: browser, page: page}, nil
}

type browserSession struct {
	driver  *playwright.Playwright
	browser playwright.Browser
	page    playwright.Page
}

func (s *browserSession) FetchRenderedHTML(url, contentSelector string) (string, error) {
	if err := s.NavigateAndWait(url, contentSelector); err != nil {
		return "", err
	}
	return s.PageContent()
}

func (s *browserSession) PageContent() (string, error) {
	html, err := s.page.Content()
	if err != nil {
		return "", fmt.Errorf("read rendered HTML: %w", err)
	}
	return html, nil
}

func (s *browserSession) NavigateAndWait(url, contentSelector string) error {
	if _, err := s.page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(navigationTimeoutMillis),
	}); err != nil {
		return fmt.Errorf("navigate to %s: %w", url, err)
	}
	return s.WaitForSelector(contentSelector)
}

func (s *browserSession) WaitForSelector(selector string) error {
	return s.waitForSelector(selector, nil)
}

func (s *browserSession) WaitForAttachedSelector(selector string) error {
	return s.waitForSelector(selector, playwright.WaitForSelectorStateAttached)
}

func (s *browserSession) waitForSelector(selector string, state *playwright.WaitForSelectorState) error {
	options := playwright.LocatorWaitForOptions{
		Timeout: playwright.Float(selectorTimeoutMillis),
		State:   state,
	}
	if err := s.page.Locator(selector).First().WaitFor(options); err != nil {
		return fmt.Errorf("wait for selector %q: %w", selector, err)
	}
	return nil
}

func (s *browserSession) Evaluate(expression string) (any, error) {
	return s.page.Evaluate(expression)
}

func (s *browserSession) Close() error {
	return errors.Join(
		wrapCloseError("close Chromium", s.browser.Close()),
		wrapCloseError("stop Playwright", s.driver.Stop()),
	)
}

func wrapCloseError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}
