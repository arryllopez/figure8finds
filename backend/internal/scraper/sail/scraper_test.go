package sail

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	rendered "github.com/arryllopez/figure8finds/backend/internal/scraper/playwright"
)

func TestScrapeCategoryUsesPlaywrightForAllTenCollectionPages(t *testing.T) {
	session := &fakePageSession{pageData: map[string]string{}}
	scraper := newScraper(0)
	scraper.baseURL = "https://www.sail.ca/en-ca/collections/"
	scraper.baseSiteURL = "https://www.sail.ca"
	scraper.newSession = func() (rendered.PageSession, error) { return session, nil }
	for page := 1; page <= maxCategoryPages; page++ {
		session.pageData[strconv.Itoa(page)] = fmt.Sprintf(
			`[{"name":"Test rod %d","url":"/en-ca/products/test-rod-%d?variant=%d","variantTitle":"7 ft","price":"$12.50"}]`,
			page, page, 100+page,
		)
	}

	products, err := scraper.ScrapeCategory(context.Background(), string(FishingRods))
	if err != nil {
		t.Fatalf("ScrapeCategory returned error: %v", err)
	}
	if len(session.visitedPages) != maxCategoryPages {
		t.Fatalf("visited %d collection pages, want %d", len(session.visitedPages), maxCategoryPages)
	}
	if len(products) != maxCategoryPages {
		t.Fatalf("got %d products, want %d", len(products), maxCategoryPages)
	}
	if len(session.productPages) != maxCategoryPages {
		t.Fatalf("rendered %d product pages, want %d", len(session.productPages), maxCategoryPages)
	}
	if !session.closed {
		t.Fatal("Playwright session was not closed")
	}

	for index, product := range products {
		page := index + 1
		if product.Name != fmt.Sprintf("Test rod %d", page) ||
			product.Prices.VariantID != strconv.Itoa(100+page) {
			t.Fatalf("unexpected product at page %d: %#v", page, product)
		}
		if got := product.Prices.ProductPrice.RatString(); got != "25/2" {
			t.Fatalf("page %d price = %s, want 25/2", page, got)
		}
		if !product.Availability.OnlineDelivery {
			t.Fatalf("page %d online delivery should be available", page)
		}
	}
	for page, pageURL := range session.visitedPages {
		parsed, err := url.Parse(pageURL)
		if err != nil {
			t.Fatalf("parse collection URL %q: %v", pageURL, err)
		}
		if got := parsed.Query().Get("page"); got != strconv.Itoa(page+1) {
			t.Fatalf("collection URL %q has page=%q, want %d", pageURL, got, page+1)
		}
		if parsed.Path == "/collections/fishing-rods/products.json" {
			t.Fatal("collection JSON endpoint must not be used")
		}
	}
}

const availabilityHTML = `<div class="pickup-availability__column-shipping"><span class="pickup-location__text">Available</span></div><div class="pickup-location__wrapper" data-location-name="Winnipeg"><span class="location__availability-wrapper">Pickup today</span><span class="location__availability-wrapper">In stock</span></div>`

type fakePageSession struct {
	pageData     map[string]string
	visitedPages []string
	productPages []string
	currentPage  string
	currentURL   string
	closed       bool
}

func (s *fakePageSession) NavigateAndWait(pageURL, selector string) error {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return err
	}
	s.currentURL = pageURL
	switch selector {
	case productCardSelector:
		s.visitedPages = append(s.visitedPages, pageURL)
		if !strings.HasSuffix(parsed.Path, "/fishing-rods") {
			return fmt.Errorf("unexpected collection URL %q", pageURL)
		}
		s.currentPage = parsed.Query().Get("page")
	case deliverySelector:
		s.productPages = append(s.productPages, pageURL)
	default:
		return fmt.Errorf("unexpected wait selector %q", selector)
	}
	return nil
}

func (s *fakePageSession) Evaluate(expression string) (any, error) {
	if expression != productCardDataJS {
		return nil, fmt.Errorf("unexpected product-card script")
	}
	return s.pageData[s.currentPage], nil
}

func (s *fakePageSession) FetchRenderedHTML(_, _ string) (string, error) {
	return "", fmt.Errorf("FetchRenderedHTML should not be used by SAIL")
}

func (s *fakePageSession) WaitForSelector(selector string) error {
	if selector != deliverySelector {
		return fmt.Errorf("unexpected availability selector %q", selector)
	}
	return nil
}

func (s *fakePageSession) WaitForAttachedSelector(selector string) error {
	if selector != storeSelector {
		return fmt.Errorf("unexpected availability selector %q", selector)
	}
	return nil
}

func (s *fakePageSession) PageContent() (string, error) {
	if !strings.Contains(s.currentURL, "/products/") {
		return "", fmt.Errorf("unexpected page content request at %q", s.currentURL)
	}
	return availabilityHTML, nil
}

func (s *fakePageSession) Close() error {
	s.closed = true
	return nil
}

func TestParseProductCardRejectsMissingPrice(t *testing.T) {
	_, err := parseRenderedProductCards(`[{"name":"Test rod","url":"/en-ca/products/test"}]`, "https://www.sail.ca")
	if err == nil {
		t.Fatal("expected missing price error")
	}
}

func TestParseProductCardExtractsSalePriceAndVariant(t *testing.T) {
	cards, err := parseRenderedProductCards(`[{"name":"Test rod","url":"/en-ca/products/test?variant=123","variantTitle":"7 ft","salePrice":"$12.50","originalPrice":"$15.00"}]`, "https://www.sail.ca")
	if err != nil {
		t.Fatalf("parseRenderedProductCards returned error: %v", err)
	}
	if len(cards) != 1 {
		t.Fatalf("got %d cards, want 1", len(cards))
	}
	card := cards[0]
	if card.Name != "Test rod" || card.VariantID != "123" {
		t.Fatalf("unexpected product identity: %#v", card)
	}
	if card.SalePrice.RatString() != "25/2" || card.OriginalPrice.RatString() != "15" {
		t.Fatalf("unexpected card prices: %#v", card)
	}
}

func TestScrapeCategoryRejectsUnsupportedCategory(t *testing.T) {
	_, err := New().ScrapeCategory(context.Background(), "unknown")
	if err == nil {
		t.Fatal("expected unsupported category error")
	}
}

func TestWaitForRequestIntervalCanBeCancelled(t *testing.T) {
	scraper := newScraper(time.Hour)
	scraper.lastStarted = time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := scraper.waitForRequestInterval(ctx); err == nil {
		t.Fatal("expected context cancellation")
	}
}
