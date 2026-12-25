package basspro

import (
	"context"
	"fmt"
	"testing"

	rendered "github.com/arryllopez/figure8finds/backend/internal/scraper/playwright"
)

func TestScrapeReturnsProductCards(t *testing.T) {
	session := &fakePageSession{
		renderedProducts: `[{"name":"Bass Pro Shops Fish Eagle Rod","price":"$119.99","url":"/p/fish-eagle-rod","imageURL":"https://cdn.example.test/fish-eagle.jpg"}]`,
	}
	scraper := &Scraper{
		newSession: func() (rendered.PageSession, error) { return session, nil },
	}

	products, err := scraper.Scrape(context.Background())
	if err != nil {
		t.Fatalf("Scrape returned error: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("got %d products, want 1", len(products))
	}
	product := products[0]
	if product.Name != "Bass Pro Shops Fish Eagle Rod" {
		t.Fatalf("product name = %q", product.Name)
	}
	if got := product.Price.RatString(); got != "11999/100" {
		t.Fatalf("product price = %s, want 11999/100", got)
	}
	if product.URL != baseURL+"/p/fish-eagle-rod" {
		t.Fatalf("product URL = %q", product.URL)
	}
	if product.ImageURL != "https://cdn.example.test/fish-eagle.jpg" {
		t.Fatalf("product image URL = %q", product.ImageURL)
	}
	if session.visitedURL != baseURL+fishingRodURL+maxNumResults {
		t.Fatalf("visited URL = %q", session.visitedURL)
	}
	if session.selector != productItemSelector {
		t.Fatalf("waited for selector %q", session.selector)
	}
	if !session.closed {
		t.Fatal("Playwright session was not closed")
	}
}

func TestParseProductsRejectsMissingPrice(t *testing.T) {
	_, err := parseProducts(`[{"name":"Rod","url":"/p/rod"}]`)
	if err == nil {
		t.Fatal("expected invalid displayed price error")
	}
}

type fakePageSession struct {
	renderedProducts string
	visitedURL       string
	selector         string
	closed           bool
}

func (s *fakePageSession) NavigateAndWait(pageURL, selector string) error {
	s.visitedURL = pageURL
	s.selector = selector
	return nil
}

func (s *fakePageSession) Evaluate(expression string) (any, error) {
	if expression != productCardDataJS {
		return nil, fmt.Errorf("unexpected evaluate expression")
	}
	return s.renderedProducts, nil
}

func (s *fakePageSession) FetchRenderedHTML(_, _ string) (string, error) {
	return "", fmt.Errorf("FetchRenderedHTML was not expected")
}

func (s *fakePageSession) WaitForSelector(string) error {
	return nil
}

func (s *fakePageSession) WaitForAttachedSelector(string) error {
	return nil
}

func (s *fakePageSession) PageContent() (string, error) {
	return "", fmt.Errorf("PageContent was not expected")
}

func (s *fakePageSession) Close() error {
	s.closed = true
	return nil
}
